package runpg

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/run"
)

func newPGID(prefix string) (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b[:]), nil
}

// Fork creates a branched queued Run initialized from checkpointID of parentRunID.
func (s *PostgresStore) Fork(ctx context.Context, tenantID, parentRunID, checkpointID string, req run.ForkRequest) (*run.Run, error) {
	if s == nil || s.DB == nil {
		return nil, fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	var out *run.Run
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var parentWorkID, parentKind string
		var parentInput []byte
		var parentMaxAttempts int
		err := tx.QueryRowContext(ctx,
			`SELECT work_id, kind, input, max_attempts FROM runs WHERE tenant_id = $1 AND id = $2`,
			tenantID, parentRunID,
		).Scan(&parentWorkID, &parentKind, &parentInput, &parentMaxAttempts)
		if errors.Is(err, sql.ErrNoRows) {
			return run.ErrRunNotFound
		}
		if err != nil {
			return fmt.Errorf("load parent run: %w", err)
		}

		var cpState []byte
		err = tx.QueryRowContext(ctx,
			`SELECT state FROM run_checkpoints WHERE tenant_id = $1 AND run_id = $2 AND id = $3`,
			tenantID, parentRunID, checkpointID,
		).Scan(&cpState)
		if errors.Is(err, sql.ErrNoRows) {
			return run.ErrCheckpointNotFound
		}
		if err != nil {
			return fmt.Errorf("load checkpoint: %w", err)
		}

		id, err := newPGID("run_")
		if err != nil {
			return err
		}
		now := s.now().UTC()
		state := cpState
		if len(req.State) > 0 {
			state = req.State
		}
		kind := parentKind
		if req.Kind != "" {
			kind = req.Kind
		}
		workID := parentWorkID
		if req.WorkID != "" {
			workID = req.WorkID
		}
		maxAttempts := parentMaxAttempts
		if req.MaxAttempts > 0 {
			maxAttempts = req.MaxAttempts
		}

		cpID, err := newPGID("cp_")
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO runs (
				tenant_id, id, work_id, kind, status, input, state, state_version,
				checkpoint_id, parent_run_id, forked_from_checkpoint_id,
				attempts, max_attempts, cost_cents, cost_micro_cents, created_at, updated_at
			) VALUES ($1,$2,$3,$4,$5,$6,$7,0,$8,$9,$10,0,$11,0,0,$12,$12)`,
			tenantID, id, workID, kind, string(run.StatusQueued), parentInput, state,
			cpID, parentRunID, checkpointID, maxAttempts, now,
		); err != nil {
			return fmt.Errorf("insert forked run: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO run_checkpoints (
				tenant_id, id, run_id, snapshot_id, sequence, state, created_at
			) VALUES ($1,$2,$3,'',0,$4,$5)`,
			tenantID, cpID, id, state, now,
		); err != nil {
			return fmt.Errorf("insert forked initial checkpoint: %w", err)
		}

		out = &run.Run{
			ID:                     id,
			TenantID:               tenantID,
			WorkID:                 workID,
			Kind:                   kind,
			Status:                 run.StatusQueued,
			Input:                  parentInput,
			State:                  state,
			MaxAttempts:            maxAttempts,
			ParentRunID:            parentRunID,
			ForkedFromCheckpointID: checkpointID,
			CreatedAt:              now,
			UpdatedAt:              now,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RequestApproval records a pending HITL approval and transitions the run to StatusBlocked.
func (s *PostgresStore) RequestApproval(ctx context.Context, tenantID, runID string, ap run.Approval) (run.Approval, error) {
	if s == nil || s.DB == nil {
		return run.Approval{}, fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	if ap.ID == "" {
		id, idErr := newPGID("apr_")
		if idErr != nil {
			return run.Approval{}, idErr
		}
		ap.ID = id
	}
	now := s.now().UTC()
	ap.RunID = runID
	ap.TenantID = tenantID
	ap.Status = run.ApprovalPending
	ap.CreatedAt = now

	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		if _, execErr := tx.ExecContext(ctx,
			`INSERT INTO run_approvals (tenant_id, id, run_id, call_id, tool_name, arguments, reason, status, created_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			tenantID, ap.ID, runID, ap.CallID, ap.ToolName, []byte(ap.Arguments), ap.Reason, string(ap.Status), now,
		); execErr != nil {
			return fmt.Errorf("insert approval: %w", execErr)
		}

		res, err := tx.ExecContext(ctx,
			`UPDATE runs SET status = $1, updated_at = $2 WHERE tenant_id = $3 AND id = $4`,
			string(run.StatusBlocked), now, tenantID, runID,
		)
		if err != nil {
			return fmt.Errorf("block run: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return run.ErrRunNotFound
		}
		_, _ = tx.ExecContext(ctx, `DELETE FROM run_leases WHERE tenant_id = $1 AND run_id = $2`, tenantID, runID)
		return nil
	})
	if err != nil {
		return run.Approval{}, err
	}
	return ap, nil
}

// SubmitApproval records a human decision and transitions a blocked run to queued or canceled.
// SubmitApproval records a human decision and transitions a blocked run back to queued.
func (s *PostgresStore) SubmitApproval(ctx context.Context, tenantID, runID string, dec run.ApprovalDecision) (*run.Run, error) {
	if s == nil || s.DB == nil {
		return nil, fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	now := s.now().UTC()
	apStatus := run.ApprovalRejected
	if dec.Approved {
		apStatus = run.ApprovalApproved
	}
	nextRunStatus := run.StatusQueued

	var updated *run.Run
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var curStatus string
		err := tx.QueryRowContext(ctx,
			`SELECT status FROM run_approvals WHERE tenant_id = $1 AND run_id = $2 AND id = $3 FOR UPDATE`,
			tenantID, runID, dec.ApprovalID,
		).Scan(&curStatus)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("runpg: approval %s: %w", dec.ApprovalID, probat.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("lock approval: %w", err)
		}
		if curStatus != string(run.ApprovalPending) {
			return fmt.Errorf("runpg: approval %s already decided: %w", dec.ApprovalID, probat.ErrConflict)
		}

		if _, execErr := tx.ExecContext(ctx,
			`UPDATE run_approvals SET status = $1, decided_by = $2, note = $3, decided_at = $4
			 WHERE tenant_id = $5 AND run_id = $6 AND id = $7`,
			string(apStatus), dec.DecidedBy, dec.Note, now, tenantID, runID, dec.ApprovalID,
		); execErr != nil {
			return fmt.Errorf("update approval: %w", execErr)
		}

		if _, execErr := tx.ExecContext(ctx,
			`UPDATE runs SET status = $1, updated_at = $2 WHERE tenant_id = $3 AND id = $4`,
			string(nextRunStatus), now, tenantID, runID,
		); execErr != nil {
			return fmt.Errorf("update run status: %w", execErr)
		}
		updated, err = s.getRun(ctx, tx, tenantID, runID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// ListApprovals returns all HITL approvals recorded for runID in creation order.
func (s *PostgresStore) ListApprovals(ctx context.Context, tenantID, runID string) ([]run.Approval, error) {
	if s == nil || s.DB == nil {
		return nil, fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	var out []run.Approval
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx,
			`SELECT id, run_id, tenant_id, call_id, tool_name, arguments, reason, status, decided_by, note, created_at, decided_at
			 FROM run_approvals WHERE tenant_id = $1 AND run_id = $2 ORDER BY created_at ASC, id ASC`,
			tenantID, runID,
		)
		if err != nil {
			return fmt.Errorf("list approvals: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var ap run.Approval
			var status string
			var decidedAt sql.NullTime
			if err := rows.Scan(
				&ap.ID, &ap.RunID, &ap.TenantID, &ap.CallID, &ap.ToolName,
				&ap.Arguments, &ap.Reason, &status, &ap.DecidedBy, &ap.Note, &ap.CreatedAt, &decidedAt,
			); err != nil {
				return fmt.Errorf("scan approval: %w", err)
			}
			ap.Status = run.ApprovalStatus(status)
			if decidedAt.Valid {
				t := decidedAt.Time
				ap.DecidedAt = &t
			}
			out = append(out, ap)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// PatchState applies an RFC 6902 patch with optimistic concurrency on state_version.
func (s *PostgresStore) PatchState(ctx context.Context, tenantID, runID string, patch probat.StatePatch) (uint64, json.RawMessage, error) {
	if s == nil || s.DB == nil {
		return 0, nil, fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	var nextVersion uint64
	var next json.RawMessage
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var curVersion uint64
		var curState []byte
		err := tx.QueryRowContext(ctx,
			`SELECT state_version, state FROM runs WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenantID, runID,
		).Scan(&curVersion, &curState)
		if errors.Is(err, sql.ErrNoRows) {
			return run.ErrRunNotFound
		}
		if err != nil {
			return fmt.Errorf("load run state: %w", err)
		}
		if curVersion != patch.BaseVersion {
			return fmt.Errorf("runpg: state version %d != %d: %w", patch.BaseVersion, curVersion, probat.ErrConflict)
		}

		next, err = probat.ApplyPatch(curState, patch.Ops)
		if err != nil {
			return fmt.Errorf("%w: %w", probat.ErrValidation, err)
		}
		nextVersion = curVersion + 1
		now := s.now().UTC()
		if _, err := tx.ExecContext(ctx,
			`UPDATE runs SET state = $1, state_version = $2, updated_at = $3 WHERE tenant_id = $4 AND id = $5`,
			[]byte(next), nextVersion, now, tenantID, runID,
		); err != nil {
			return fmt.Errorf("update run state: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	return nextVersion, next, nil
}
