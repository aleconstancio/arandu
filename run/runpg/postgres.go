package runpg

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aleconstancio/arandu/internal/sqlutil"
	"github.com/aleconstancio/arandu/run"
)

// PostgresStore is a PostgreSQL-backed run.Store. Every read and write is scoped by
// tenant; run rows are locked for the duration of a state change so lifecycle
// checks and their writes are one atomic step. Leases live in run_leases so an
// expired lease can be reaped without losing the run's retry budget.
type PostgresStore struct {
	DB  *sql.DB
	now func() time.Time
}

// PostgresOption configures a PostgresStore.
type PostgresOption func(*PostgresStore)

// WithPostgresClock injects the time source used for timestamps and lease
// expiry. A nil clock is ignored.
func WithPostgresClock(now func() time.Time) PostgresOption {
	return func(s *PostgresStore) {
		if now != nil {
			s.now = now
		}
	}
}

// NewPostgresStore wraps an existing database connection. The caller owns the
// connection and is responsible for closing it.
func NewPostgresStore(db *sql.DB, opts ...PostgresOption) *PostgresStore {
	s := &PostgresStore{DB: db, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// EnsureSchema is an alias for Migrate, matching the naming used by other
// Postgres stores in this module.
func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	return s.Migrate(ctx)
}

func (s *PostgresStore) withTenantTx(ctx context.Context, tenantID string, fn func(tx *sql.Tx) error) error {
	return sqlutil.RunInTenantTx(ctx, s.DB, tenantID, fn)
}

// Create implements run.Store.

func (s *PostgresStore) getRun(ctx context.Context, q queryer, tenantID, runID string) (*run.Run, error) {
	curRun, err := scanRun(q.QueryRowContext(ctx, queryGetRun, tenantID, runID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, run.ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get run: %w", err)
	}
	return curRun, nil
}

func (s *PostgresStore) lockRun(ctx context.Context, tx *sql.Tx, tenantID, runID string) (*run.Run, error) {
	curRun, err := scanRun(tx.QueryRowContext(ctx, queryLockRun, tenantID, runID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, run.ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock run: %w", err)
	}
	return curRun, nil
}

func (s *PostgresStore) nowTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func jsonValue(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	return string(raw)
}

func scanRun(row interface{ Scan(dest ...any) error }) (*run.Run, error) {
	var (
		curRun     run.Run
		input      []byte
		state      []byte
		leaseOwner string
		leaseUntil sql.NullTime
	)
	if err := row.Scan(
		&curRun.ID,
		&curRun.TenantID,
		&curRun.WorkID,
		&curRun.Kind,
		&curRun.Status,
		&input,
		&state,
		&curRun.StateVersion,
		&curRun.CheckpointID,
		&curRun.ParentRunID,
		&curRun.ForkedFromCheckpointID,
		&curRun.Attempts,
		&curRun.MaxAttempts,
		&leaseOwner,
		&leaseUntil,
		&curRun.CostCents,
		&curRun.CostMicroCents,
		&curRun.CreatedAt,
		&curRun.UpdatedAt,
	); err != nil {
		return nil, err
	}
	curRun.Input = cloneRaw(input)
	curRun.State = cloneRaw(state)
	curRun.LeaseOwner = leaseOwner
	if leaseUntil.Valid {
		curRun.LeaseUntil = leaseUntil.Time
	}
	return &curRun, nil
}

const queryRunColumns = `r.id, r.tenant_id, r.work_id, r.kind, r.status, r.input, r.state, r.state_version, r.checkpoint_id, r.parent_run_id, r.forked_from_checkpoint_id, r.attempts, r.max_attempts, COALESCE(l.owner, ''), l.expires_at, r.cost_cents, r.cost_micro_cents, r.created_at, r.updated_at`

const queryGetRun = `SELECT ` + queryRunColumns + `
FROM runs r
LEFT JOIN run_leases l ON l.tenant_id = r.tenant_id AND l.run_id = r.id
WHERE r.tenant_id = $1 AND r.id = $2`

const queryLockRun = `SELECT ` + queryRunColumns + `
FROM runs r
LEFT JOIN run_leases l ON l.tenant_id = r.tenant_id AND l.run_id = r.id
WHERE r.tenant_id = $1 AND r.id = $2
FOR UPDATE OF r`

const queryListRuns = `SELECT ` + queryRunColumns + `
FROM runs r
LEFT JOIN run_leases l ON l.tenant_id = r.tenant_id AND l.run_id = r.id
WHERE r.tenant_id = $1`

const queryInsertRun = `INSERT INTO runs
(tenant_id, id, work_id, kind, status, input, state, checkpoint_id, attempts, max_attempts, cost_cents, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6::json, $7::json, $8, $9, $10, $11, $12, $13)`

const queryGetIdempotency = `SELECT run_id, fingerprint FROM run_idempotency
WHERE tenant_id = $1 AND idempotency_key = $2`

const queryInsertIdempotency = `INSERT INTO run_idempotency
(tenant_id, idempotency_key, run_id, fingerprint, created_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (tenant_id, idempotency_key) DO NOTHING`

const queryRunExists = `SELECT 1 FROM runs WHERE tenant_id = $1 AND id = $2`

const queryListEvents = `SELECT id, run_id, sequence, type, payload, created_at
FROM run_events
WHERE tenant_id = $1 AND run_id = $2 AND sequence > $3
ORDER BY sequence`

const queryNextEventSequence = `SELECT COALESCE(MAX(sequence), 0) + 1
FROM run_events WHERE tenant_id = $1 AND run_id = $2`

const queryLatestEventSequence = `SELECT COALESCE(MAX(sequence), 0)
FROM run_events WHERE tenant_id = $1 AND run_id = $2`

const queryInsertEvent = `INSERT INTO run_events
(tenant_id, run_id, sequence, id, type, payload, created_at)
VALUES ($1, $2, $3, $4, $5, $6::json, $7)`

const queryInsertCheckpoint = `INSERT INTO run_checkpoints
(tenant_id, id, run_id, snapshot_id, sequence, state, artifact_revisions, created_at)
VALUES ($1, $2, $3, $4, $5, $6::json, $7::json, $8)`

const queryLatestCheckpoint = `SELECT id, run_id, snapshot_id, sequence, state, artifact_revisions, created_at
FROM run_checkpoints
WHERE tenant_id = $1 AND run_id = $2
ORDER BY saved_seq DESC
LIMIT 1`

const queryListCheckpoints = `SELECT id, run_id, snapshot_id, sequence, state, artifact_revisions, created_at
FROM run_checkpoints
WHERE tenant_id = $1 AND run_id = $2
ORDER BY saved_seq`

const queryCheckpointRevisions = `SELECT artifact_revisions FROM run_checkpoints
WHERE tenant_id = $1 AND run_id = $2 AND id = $3`

const queryUpdateRunStatus = `UPDATE runs SET status = $3, updated_at = $4
WHERE tenant_id = $1 AND id = $2`

const queryUpdateRunLease = `UPDATE runs SET status = $3, attempts = $4, updated_at = $5
WHERE tenant_id = $1 AND id = $2`

const queryUpdateRunCheckpoint = `UPDATE runs SET state = $3::json, checkpoint_id = $4, updated_at = $5
WHERE tenant_id = $1 AND id = $2`

const queryTouchRun = `UPDATE runs SET updated_at = $3 WHERE tenant_id = $1 AND id = $2`

const queryUpsertRunLease = `INSERT INTO run_leases (tenant_id, run_id, owner, expires_at, updated_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (tenant_id, run_id) DO UPDATE
SET owner = EXCLUDED.owner, expires_at = EXCLUDED.expires_at, updated_at = EXCLUDED.updated_at`

const queryClearRunLease = `DELETE FROM run_leases WHERE tenant_id = $1 AND run_id = $2`

const queryReapCandidates = `SELECT ` + queryRunColumns + `
FROM runs r
LEFT JOIN run_leases l ON l.tenant_id = r.tenant_id AND l.run_id = r.id
WHERE r.status = 'running'
  AND (l.expires_at IS NULL OR l.expires_at <= $1)
ORDER BY r.id
FOR UPDATE OF r SKIP LOCKED`

const queryReapTenantCandidates = `SELECT ` + queryRunColumns + `
FROM runs r
LEFT JOIN run_leases l ON l.tenant_id = r.tenant_id AND l.run_id = r.id
WHERE r.tenant_id = $1
  AND r.status = 'running'
  AND (l.expires_at IS NULL OR l.expires_at <= $2)
ORDER BY r.id
FOR UPDATE OF r SKIP LOCKED`

var _ run.Store = (*PostgresStore)(nil)
