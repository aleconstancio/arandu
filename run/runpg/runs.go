package runpg

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/aleconstancio/arandu/run"
)

// Create implements run.Store.
func (s *PostgresStore) Create(ctx context.Context, req *run.CreateRequest) (run.CreateResult, error) {
	if req == nil {
		return run.CreateResult{}, fmt.Errorf("%w: request is required", run.ErrInvalidRequest)
	}
	normalized := *req
	if normalized.MaxAttempts < 0 {
		normalized.MaxAttempts = 0
	}
	req = &normalized
	if req.TenantID == "" {
		return run.CreateResult{}, fmt.Errorf("%w: tenant id is required", run.ErrInvalidRequest)
	}
	if err := validateJSON("input", req.Input); err != nil {
		return run.CreateResult{}, err
	}
	if err := validateJSON("state", req.State); err != nil {
		return run.CreateResult{}, err
	}
	fingerprint := createFingerprint(req)
	fingerprintHex := hex.EncodeToString(fingerprint[:])

	var out run.CreateResult
	var idempRace bool
	err := s.withTenantTx(ctx, req.TenantID, func(tx *sql.Tx) error {
		now := s.nowTime()
		if req.IdempotencyKey != "" {
			existingRunID, existingFingerprint, found, err := selectIdempotency(ctx, tx, req.TenantID, req.IdempotencyKey)
			if err != nil {
				return err
			}
			if found {
				if existingFingerprint != fingerprintHex {
					return fmt.Errorf("%w: %q", run.ErrIdempotencyConflict, req.IdempotencyKey)
				}
				stored, err := s.getRun(ctx, tx, req.TenantID, existingRunID)
				if err != nil {
					return err
				}
				out = run.CreateResult{Run: stored, Created: false}
				return nil
			}
		}

		id, err := randomID("run_")
		if err != nil {
			return err
		}
		created := &run.Run{
			ID:          id,
			TenantID:    req.TenantID,
			WorkID:      req.WorkID,
			Kind:        req.Kind,
			Status:      run.StatusQueued,
			Input:       cloneRaw(req.Input),
			State:       cloneRaw(req.State),
			MaxAttempts: req.MaxAttempts,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if _, err = tx.ExecContext(ctx, queryInsertRun,
			created.TenantID,
			created.ID,
			created.WorkID,
			created.Kind,
			string(created.Status),
			jsonValue(created.Input),
			jsonValue(created.State),
			created.CheckpointID,
			created.Attempts,
			created.MaxAttempts,
			created.CostCents,
			created.CreatedAt,
			created.UpdatedAt,
		); err != nil {
			return fmt.Errorf("insert run: %w", err)
		}

		if req.IdempotencyKey != "" {
			result, err := tx.ExecContext(ctx, queryInsertIdempotency,
				req.TenantID, req.IdempotencyKey, created.ID, fingerprintHex, now,
			)
			if err != nil {
				return fmt.Errorf("insert idempotency key: %w", err)
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf("read idempotency insert result: %w", err)
			}
			if affected == 0 {
				idempRace = true
				return errIdempotentRace
			}
		}

		out = run.CreateResult{Run: created, Created: true}
		return nil
	})
	if idempRace {
		return s.resolveIdempotentCreate(ctx, req.TenantID, req.IdempotencyKey, fingerprintHex)
	}
	if err != nil {
		return run.CreateResult{}, err
	}
	return out, nil
}

var errIdempotentRace = errors.New("idempotent create race")

// Get implements run.Store.
func (s *PostgresStore) Get(ctx context.Context, tenantID, runID string) (*run.Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	var curRun *run.Run
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var err error
		curRun, err = s.getRun(ctx, tx, tenantID, runID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return curRun, nil
}

// List implements run.Store.
func (s *PostgresStore) List(ctx context.Context, opts *run.ListOptions) ([]run.Run, error) {
	if opts == nil {
		return nil, fmt.Errorf("%w: options are required", run.ErrInvalidRequest)
	}
	if opts.TenantID == "" {
		return nil, fmt.Errorf("%w: tenant id is required", run.ErrInvalidRequest)
	}
	if opts.Limit < 0 {
		return nil, fmt.Errorf("%w: limit cannot be negative", run.ErrInvalidRequest)
	}
	for _, status := range opts.Statuses {
		if !status.Valid() {
			return nil, fmt.Errorf("%w: %q", run.ErrInvalidStatus, status)
		}
	}

	var query strings.Builder
	query.WriteString(queryListRuns)
	args := []any{opts.TenantID}
	if opts.WorkID != "" {
		args = append(args, opts.WorkID)
		fmt.Fprintf(&query, " AND r.work_id = $%d", len(args))
	}
	if opts.Kind != "" {
		args = append(args, opts.Kind)
		fmt.Fprintf(&query, " AND r.kind = $%d", len(args))
	}
	if len(opts.Statuses) > 0 {
		placeholders := make([]string, len(opts.Statuses))
		for i, status := range opts.Statuses {
			args = append(args, string(status))
			placeholders[i] = fmt.Sprintf("$%d", len(args))
		}
		fmt.Fprintf(&query, " AND r.status IN (%s)", strings.Join(placeholders, ", "))
	}
	query.WriteString(" ORDER BY r.created_at, r.id")
	if opts.Limit > 0 {
		args = append(args, opts.Limit)
		fmt.Fprintf(&query, " LIMIT $%d", len(args))
	}

	runs := make([]run.Run, 0)
	err := s.withTenantTx(ctx, opts.TenantID, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, query.String(), args...)
		if err != nil {
			return fmt.Errorf("list runs: %w", err)
		}
		defer func() { _ = rows.Close() }()

		for rows.Next() {
			item, scanErr := scanRun(rows)
			if scanErr != nil {
				return fmt.Errorf("scan run: %w", scanErr)
			}
			runs = append(runs, *item)
		}
		if err = rows.Err(); err != nil {
			return fmt.Errorf("list runs: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return runs, nil
}

// Transition implements run.Store.
func (s *PostgresStore) Transition(ctx context.Context, tenantID, runID string, to run.Status) (*run.Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if !to.Valid() {
		return nil, fmt.Errorf("%w: %q", run.ErrInvalidStatus, to)
	}

	var curRun *run.Run
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var err error
		curRun, err = s.lockRun(ctx, tx, tenantID, runID)
		if err != nil {
			return err
		}
		if transitionErr := validateTransition(curRun, to); transitionErr != nil {
			return transitionErr
		}
		if curRun.Status == to {
			return nil
		}

		now := s.nowTime()
		curRun.Status = to
		curRun.LeaseOwner = ""
		curRun.LeaseUntil = time.Time{}
		curRun.UpdatedAt = now
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(to), now); err != nil {
			return fmt.Errorf("update run status: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
			return fmt.Errorf("clear run lease: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return curRun, nil
}

// TransitionWithEvent applies a lifecycle transition and appends its event in
// one transaction. A transition to the current status is a no-op and returns a
// nil event, matching run.Store.Transition. This is an additive PostgresStore
// capability; run.Store does not require it.
func (s *PostgresStore) TransitionWithEvent(
	ctx context.Context,
	tenantID, runID string,
	to run.Status,
	ev *run.Event,
) (*run.Run, *run.Event, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, nil, err
	}
	if !to.Valid() {
		return nil, nil, fmt.Errorf("%w: %q", run.ErrInvalidStatus, to)
	}
	if ev == nil {
		return nil, nil, fmt.Errorf("%w: event is required", run.ErrInvalidEvent)
	}
	if ev.Type == "" {
		return nil, nil, fmt.Errorf("%w: type is required", run.ErrInvalidEvent)
	}
	if err := validateJSON("payload", ev.Payload); err != nil {
		return nil, nil, err
	}

	var (
		curRun *run.Run
		outEv  *run.Event
	)
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var err error
		curRun, err = s.lockRun(ctx, tx, tenantID, runID)
		if err != nil {
			return err
		}
		if transitionErr := validateTransition(curRun, to); transitionErr != nil {
			return transitionErr
		}
		if curRun.Status == to {
			return nil
		}

		now := s.nowTime()
		curRun.Status = to
		curRun.LeaseOwner = ""
		curRun.LeaseUntil = time.Time{}
		curRun.UpdatedAt = now
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(to), now); err != nil {
			return fmt.Errorf("update run status: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
			return fmt.Errorf("clear run lease: %w", err)
		}
		event, err := s.insertEvent(ctx, tx, tenantID, runID, ev.Type, ev.Payload, now)
		if err != nil {
			return err
		}
		outEv = &event
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return curRun, outEv, nil
}

// Cancel implements run.Store.
func (s *PostgresStore) Cancel(ctx context.Context, tenantID, runID string) (*run.Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}

	var curRun *run.Run
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var err error
		curRun, err = s.lockRun(ctx, tx, tenantID, runID)
		if err != nil {
			return err
		}
		if curRun.Status == run.StatusCanceled {
			return nil
		}
		if curRun.Status.Terminal() {
			return fmt.Errorf("%w: cannot cancel %s run", run.ErrRunTerminal, curRun.Status)
		}

		now := s.nowTime()
		curRun.Status = run.StatusCanceled
		curRun.LeaseOwner = ""
		curRun.LeaseUntil = time.Time{}
		curRun.UpdatedAt = now
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(run.StatusCanceled), now); err != nil {
			return fmt.Errorf("update run status: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
			return fmt.Errorf("clear run lease: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return curRun, nil
}

// Resume implements run.Store.
func (s *PostgresStore) Resume(ctx context.Context, tenantID, runID string, req run.ResumeRequest) (*run.Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}

	var (
		curRun    *run.Run
		exhausted bool
	)
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var err error
		curRun, err = s.lockRun(ctx, tx, tenantID, runID)
		if err != nil {
			return err
		}
		now := s.nowTime()
		if curRun.Status.Terminal() {
			return fmt.Errorf("%w: cannot resume %s run", run.ErrRunTerminal, curRun.Status)
		}
		if curRun.Status == run.StatusRunning && curRun.LeaseOwner != "" && now.Before(curRun.LeaseUntil) {
			return fmt.Errorf("%w: %s", run.ErrLeaseHeld, curRun.LeaseOwner)
		}
		if snapshotErr := s.validateSnapshot(ctx, tx, tenantID, curRun, req); snapshotErr != nil {
			return snapshotErr
		}
		if curRun.MaxAttempts > 0 && curRun.Attempts >= curRun.MaxAttempts {
			curRun.Status = run.StatusExpired
			curRun.LeaseOwner = ""
			curRun.LeaseUntil = time.Time{}
			curRun.UpdatedAt = now
			if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(run.StatusExpired), now); err != nil {
				return fmt.Errorf("expire run: %w", err)
			}
			if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
				return fmt.Errorf("clear run lease: %w", err)
			}
			exhausted = true
			return nil
		}
		if curRun.Status == run.StatusQueued {
			return nil
		}

		curRun.Status = run.StatusQueued
		curRun.LeaseOwner = ""
		curRun.LeaseUntil = time.Time{}
		curRun.UpdatedAt = now
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(run.StatusQueued), now); err != nil {
			return fmt.Errorf("update run status: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
			return fmt.Errorf("clear run lease: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if exhausted {
		return nil, fmt.Errorf("%w: %d/%d", run.ErrAttemptsExhausted, curRun.Attempts, curRun.MaxAttempts)
	}
	return curRun, nil
}

// Lease implements run.Store.

func (s *PostgresStore) validateSnapshot(
	ctx context.Context,
	tx *sql.Tx,
	tenantID string,
	curRun *run.Run,
	req run.ResumeRequest,
) error {
	if req.Rebase {
		return nil
	}
	if req.CheckpointID != "" && req.CheckpointID != curRun.CheckpointID {
		return fmt.Errorf(
			"%w: run is at checkpoint %q, requested %q",
			run.ErrSnapshotChanged, curRun.CheckpointID, req.CheckpointID,
		)
	}
	if len(req.ArtifactRevisions) == 0 || curRun.CheckpointID == "" {
		return nil
	}

	var raw []byte
	err := tx.QueryRowContext(ctx, queryCheckpointRevisions,
		tenantID, curRun.ID, curRun.CheckpointID,
	).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: checkpoint %q is missing", run.ErrSnapshotChanged, curRun.CheckpointID)
	}
	if err != nil {
		return fmt.Errorf("read checkpoint revisions: %w", err)
	}
	revisions := map[string]string(nil)
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &revisions); err != nil {
			return fmt.Errorf("decode checkpoint revisions: %w", err)
		}
	}
	if !maps.Equal(revisions, req.ArtifactRevisions) {
		return fmt.Errorf("%w: artifact revisions differ", run.ErrSnapshotChanged)
	}
	return nil
}

func (s *PostgresStore) resolveIdempotentCreate(
	ctx context.Context,
	tenantID, key, fingerprint string,
) (run.CreateResult, error) {
	var runID, existingFingerprint string
	var stored *run.Run
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, queryGetIdempotency, tenantID, key).
			Scan(&runID, &existingFingerprint)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: idempotency record is missing", run.ErrRunNotFound)
		}
		if err != nil {
			return fmt.Errorf("read idempotency key: %w", err)
		}
		if existingFingerprint != fingerprint {
			return fmt.Errorf("%w: %q", run.ErrIdempotencyConflict, key)
		}
		stored, err = s.getRun(ctx, tx, tenantID, runID)
		return err
	})
	if err != nil {
		return run.CreateResult{}, err
	}
	return run.CreateResult{Run: stored, Created: false}, nil
}

func selectIdempotency(
	ctx context.Context,
	tx *sql.Tx,
	tenantID, key string,
) (runID, fingerprint string, found bool, err error) {
	err = tx.QueryRowContext(ctx, queryGetIdempotency, tenantID, key).Scan(&runID, &fingerprint)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, fmt.Errorf("read idempotency key: %w", err)
	}
	return runID, fingerprint, true, nil
}

func validateTransition(curRun *run.Run, to run.Status) error {
	if curRun.Status == to {
		return nil
	}
	if curRun.Status.Terminal() {
		return fmt.Errorf("%w: cannot transition from %s to %s", run.ErrRunTerminal, curRun.Status, to)
	}
	if to == run.StatusRunning {
		return fmt.Errorf("%w: use Lease or Resume", run.ErrLeaseRequired)
	}
	if !canTransition(curRun.Status, to) {
		return fmt.Errorf("%w: %s to %s", run.ErrInvalidTransition, curRun.Status, to)
	}
	return nil
}
