package runpg

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"github.com/aleconstancio/probat/run"
)

// SaveCheckpoint implements run.Store.
func (s *PostgresStore) SaveCheckpoint(ctx context.Context, tenantID string, cp *run.Checkpoint) (run.Checkpoint, error) {
	if tenantID == "" {
		return run.Checkpoint{}, fmt.Errorf("%w: tenant id is required", run.ErrInvalidRequest)
	}
	if cp == nil {
		return run.Checkpoint{}, fmt.Errorf("%w: checkpoint is required", run.ErrInvalidCheckpoint)
	}
	if cp.RunID == "" {
		return run.Checkpoint{}, fmt.Errorf("%w: run id is required", run.ErrInvalidCheckpoint)
	}
	if cp.Sequence < 0 {
		return run.Checkpoint{}, fmt.Errorf("%w: sequence cannot be negative", run.ErrInvalidCheckpoint)
	}
	if err := validateJSON("state", cp.State); err != nil {
		return run.Checkpoint{}, err
	}
	revisions, err := marshalRevisions(cp.ArtifactRevisions)
	if err != nil {
		return run.Checkpoint{}, err
	}

	var checkpoint run.Checkpoint
	err = s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		curRun, lockErr := s.lockRun(ctx, tx, tenantID, cp.RunID)
		if lockErr != nil {
			return lockErr
		}
		var latestSequence int64
		if err = tx.QueryRowContext(ctx, queryLatestEventSequence, tenantID, cp.RunID).Scan(&latestSequence); err != nil {
			return fmt.Errorf("read latest event sequence: %w", err)
		}
		if cp.Sequence > latestSequence {
			return fmt.Errorf(
				"%w: sequence %d is ahead of event log %d",
				run.ErrInvalidCheckpoint, cp.Sequence, latestSequence,
			)
		}

		id, idErr := randomID("ckpt_")
		if idErr != nil {
			return idErr
		}
		now := s.nowTime()
		checkpoint = *cp
		checkpoint.ID = id
		checkpoint.RunID = curRun.ID
		if checkpoint.Sequence == 0 {
			checkpoint.Sequence = latestSequence
		}
		checkpoint.CreatedAt = now
		checkpoint.State = cloneRaw(cp.State)
		checkpoint.ArtifactRevisions = maps.Clone(cp.ArtifactRevisions)

		if _, err = tx.ExecContext(ctx, queryInsertCheckpoint,
			tenantID,
			checkpoint.ID,
			checkpoint.RunID,
			checkpoint.SnapshotID,
			checkpoint.Sequence,
			jsonValue(checkpoint.State),
			revisions,
			checkpoint.CreatedAt,
		); err != nil {
			return fmt.Errorf("insert checkpoint: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryUpdateRunCheckpoint,
			tenantID, checkpoint.RunID, jsonValue(checkpoint.State), checkpoint.ID, now,
		); err != nil {
			return fmt.Errorf("update run checkpoint: %w", err)
		}
		return nil
	})
	if err != nil {
		return run.Checkpoint{}, err
	}
	return checkpoint, nil
}

// LatestCheckpoint implements run.Store.
func (s *PostgresStore) LatestCheckpoint(ctx context.Context, tenantID, runID string) (*run.Checkpoint, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	var checkpoint *run.Checkpoint
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var marker int
		err := tx.QueryRowContext(ctx, queryRunExists, tenantID, runID).Scan(&marker)
		if errors.Is(err, sql.ErrNoRows) {
			return run.ErrRunNotFound
		}
		if err != nil {
			return fmt.Errorf("check run: %w", err)
		}
		cp, err := scanCheckpoint(tx.QueryRowContext(ctx, queryLatestCheckpoint, tenantID, runID))
		if errors.Is(err, sql.ErrNoRows) {
			return run.ErrCheckpointNotFound
		}
		if err != nil {
			return fmt.Errorf("get latest checkpoint: %w", err)
		}
		checkpoint = cp
		return nil
	})
	if err != nil {
		return nil, err
	}
	return checkpoint, nil
}

// ListCheckpoints returns every checkpoint for a run in save order.
func (s *PostgresStore) ListCheckpoints(ctx context.Context, tenantID, runID string) ([]run.Checkpoint, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	checkpoints := make([]run.Checkpoint, 0)
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		var marker int
		err := tx.QueryRowContext(ctx, queryRunExists, tenantID, runID).Scan(&marker)
		if errors.Is(err, sql.ErrNoRows) {
			return run.ErrRunNotFound
		}
		if err != nil {
			return fmt.Errorf("check run: %w", err)
		}

		rows, err := tx.QueryContext(ctx, queryListCheckpoints, tenantID, runID)
		if err != nil {
			return fmt.Errorf("list checkpoints: %w", err)
		}
		defer func() { _ = rows.Close() }()

		for rows.Next() {
			checkpoint, scanErr := scanCheckpoint(rows)
			if scanErr != nil {
				return fmt.Errorf("scan checkpoint: %w", scanErr)
			}
			checkpoints = append(checkpoints, *checkpoint)
		}
		if err = rows.Err(); err != nil {
			return fmt.Errorf("list checkpoints: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return checkpoints, nil
}

// Transition implements run.Store.

func marshalRevisions(revisions map[string]string) (sql.NullString, error) {
	var out sql.NullString
	if revisions == nil {
		return out, nil
	}
	raw, err := json.Marshal(revisions)
	if err != nil {
		return out, fmt.Errorf("encode artifact revisions: %w", err)
	}
	out.String = string(raw)
	out.Valid = true
	return out, nil
}

func scanCheckpoint(row interface{ Scan(dest ...any) error }) (*run.Checkpoint, error) {
	var (
		checkpoint run.Checkpoint
		state      []byte
		revisions  []byte
	)
	if err := row.Scan(
		&checkpoint.ID,
		&checkpoint.RunID,
		&checkpoint.SnapshotID,
		&checkpoint.Sequence,
		&state,
		&revisions,
		&checkpoint.CreatedAt,
	); err != nil {
		return nil, err
	}
	checkpoint.State = cloneRaw(state)
	if len(revisions) > 0 {
		if err := json.Unmarshal(revisions, &checkpoint.ArtifactRevisions); err != nil {
			return nil, fmt.Errorf("decode artifact revisions: %w", err)
		}
	}
	return &checkpoint, nil
}
