package run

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

	dbmigrations "github.com/urupedev/arandu/v2/infra/db/migrations"
)

// PostgresStore is a PostgreSQL-backed Store. Every read and write is scoped by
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

// Migrate applies the run store schema. The DDL is idempotent and is embedded
// from the same migration file used by infra/db.
func (s *PostgresStore) Migrate(ctx context.Context) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("%w: database connection is required", ErrInvalidRequest)
	}
	up, err := dbmigrations.FS.ReadFile("000002_runs.up.sql")
	if err != nil {
		return fmt.Errorf("read run migration: %w", err)
	}
	if _, err := s.DB.ExecContext(ctx, string(up)); err != nil {
		return fmt.Errorf("migrate run schema: %w", err)
	}
	return nil
}

// EnsureSchema is an alias for Migrate, matching the naming used by other
// Postgres stores in this module.
func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	return s.Migrate(ctx)
}

// Create implements Store.
func (s *PostgresStore) Create(ctx context.Context, req *CreateRequest) (CreateResult, error) {
	if req == nil {
		return CreateResult{}, fmt.Errorf("%w: request is required", ErrInvalidRequest)
	}
	normalized := *req
	if normalized.MaxAttempts < 0 {
		normalized.MaxAttempts = 0
	}
	req = &normalized
	if req.TenantID == "" {
		return CreateResult{}, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if err := validateJSON("input", req.Input); err != nil {
		return CreateResult{}, err
	}
	if err := validateJSON("state", req.State); err != nil {
		return CreateResult{}, err
	}
	fingerprint := createFingerprint(req)
	fingerprintHex := hex.EncodeToString(fingerprint[:])

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return CreateResult{}, fmt.Errorf("begin create run: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := s.nowTime()
	if req.IdempotencyKey != "" {
		var (
			existingRunID       string
			existingFingerprint string
			found               bool
		)
		existingRunID, existingFingerprint, found, err = selectIdempotency(ctx, tx, req.TenantID, req.IdempotencyKey)
		if err != nil {
			return CreateResult{}, err
		}
		if found {
			if existingFingerprint != fingerprintHex {
				return CreateResult{}, fmt.Errorf("%w: %q", ErrIdempotencyConflict, req.IdempotencyKey)
			}
			var stored *Run
			stored, err = s.getRun(ctx, tx, req.TenantID, existingRunID)
			if err != nil {
				return CreateResult{}, err
			}
			if err = tx.Commit(); err != nil {
				return CreateResult{}, fmt.Errorf("commit create run: %w", err)
			}
			return CreateResult{Run: stored, Created: false}, nil
		}
	}

	id, err := randomID("run_")
	if err != nil {
		return CreateResult{}, err
	}
	created := &Run{
		ID:          id,
		TenantID:    req.TenantID,
		WorkID:      req.WorkID,
		Kind:        req.Kind,
		Status:      StatusQueued,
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
		return CreateResult{}, fmt.Errorf("insert run: %w", err)
	}

	if req.IdempotencyKey != "" {
		var (
			result   sql.Result
			affected int64
		)
		result, err = tx.ExecContext(ctx, queryInsertIdempotency,
			req.TenantID, req.IdempotencyKey, created.ID, fingerprintHex, now,
		)
		if err != nil {
			return CreateResult{}, fmt.Errorf("insert idempotency key: %w", err)
		}
		affected, err = result.RowsAffected()
		if err != nil {
			return CreateResult{}, fmt.Errorf("read idempotency insert result: %w", err)
		}
		if affected == 0 {
			// Another transaction inserted the key while this one was open.
			// Discard the candidate run and return the committed one.
			_ = tx.Rollback()
			return s.resolveIdempotentCreate(ctx, req.TenantID, req.IdempotencyKey, fingerprintHex)
		}
	}

	if err = tx.Commit(); err != nil {
		return CreateResult{}, fmt.Errorf("commit create run: %w", err)
	}
	return CreateResult{Run: created, Created: true}, nil
}

// Get implements Store.
func (s *PostgresStore) Get(ctx context.Context, tenantID, runID string) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	return s.getRun(ctx, s.DB, tenantID, runID)
}

// List implements Store.
func (s *PostgresStore) List(ctx context.Context, opts *ListOptions) ([]Run, error) {
	if opts == nil {
		return nil, fmt.Errorf("%w: options are required", ErrInvalidRequest)
	}
	if opts.TenantID == "" {
		return nil, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if opts.Limit < 0 {
		return nil, fmt.Errorf("%w: limit cannot be negative", ErrInvalidRequest)
	}
	for _, status := range opts.Statuses {
		if !status.Valid() {
			return nil, fmt.Errorf("%w: %q", ErrInvalidStatus, status)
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

	rows, err := s.DB.QueryContext(ctx, query.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	runs := make([]Run, 0)
	for rows.Next() {
		item, scanErr := scanRun(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan run: %w", scanErr)
		}
		runs = append(runs, *item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	return runs, nil
}

// AppendEvent implements Store.
func (s *PostgresStore) AppendEvent(ctx context.Context, tenantID string, ev *RunEvent) (RunEvent, error) {
	if tenantID == "" {
		return RunEvent{}, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if ev == nil {
		return RunEvent{}, fmt.Errorf("%w: event is required", ErrInvalidEvent)
	}
	if ev.RunID == "" {
		return RunEvent{}, fmt.Errorf("%w: run id is required", ErrInvalidEvent)
	}
	if ev.Type == "" {
		return RunEvent{}, fmt.Errorf("%w: type is required", ErrInvalidEvent)
	}
	if err := validateJSON("payload", ev.Payload); err != nil {
		return RunEvent{}, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return RunEvent{}, fmt.Errorf("begin append event: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err = s.lockRun(ctx, tx, tenantID, ev.RunID); err != nil {
		return RunEvent{}, err
	}
	now := s.nowTime()
	event, err := s.insertEvent(ctx, tx, tenantID, ev.RunID, ev.Type, ev.Payload, now)
	if err != nil {
		return RunEvent{}, err
	}
	if _, err = tx.ExecContext(ctx, queryTouchRun, tenantID, ev.RunID, now); err != nil {
		return RunEvent{}, fmt.Errorf("touch run: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return RunEvent{}, fmt.Errorf("commit append event: %w", err)
	}
	return event, nil
}

// Events implements Store.
func (s *PostgresStore) Events(ctx context.Context, tenantID, runID string, afterSequence int64) ([]RunEvent, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if afterSequence < 0 {
		return nil, fmt.Errorf("%w: sequence cannot be negative", ErrInvalidRequest)
	}

	rows, err := s.DB.QueryContext(ctx, queryListEvents, tenantID, runID, afterSequence)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer func() { _ = rows.Close() }()

	events := make([]RunEvent, 0)
	for rows.Next() {
		event, scanErr := scanEvent(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan event: %w", scanErr)
		}
		events = append(events, event)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	if err = rows.Close(); err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	if len(events) == 0 {
		var marker int
		err = s.DB.QueryRowContext(ctx, queryRunExists, tenantID, runID).Scan(&marker)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRunNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("check run: %w", err)
		}
	}
	return events, nil
}

// SaveCheckpoint implements Store.
func (s *PostgresStore) SaveCheckpoint(ctx context.Context, tenantID string, cp *Checkpoint) (Checkpoint, error) {
	if tenantID == "" {
		return Checkpoint{}, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if cp == nil {
		return Checkpoint{}, fmt.Errorf("%w: checkpoint is required", ErrInvalidCheckpoint)
	}
	if cp.RunID == "" {
		return Checkpoint{}, fmt.Errorf("%w: run id is required", ErrInvalidCheckpoint)
	}
	if cp.Sequence < 0 {
		return Checkpoint{}, fmt.Errorf("%w: sequence cannot be negative", ErrInvalidCheckpoint)
	}
	if err := validateJSON("state", cp.State); err != nil {
		return Checkpoint{}, err
	}
	revisions, err := marshalRevisions(cp.ArtifactRevisions)
	if err != nil {
		return Checkpoint{}, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Checkpoint{}, fmt.Errorf("begin save checkpoint: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	run, err := s.lockRun(ctx, tx, tenantID, cp.RunID)
	if err != nil {
		return Checkpoint{}, err
	}
	var latestSequence int64
	if err = tx.QueryRowContext(ctx, queryLatestEventSequence, tenantID, cp.RunID).Scan(&latestSequence); err != nil {
		return Checkpoint{}, fmt.Errorf("read latest event sequence: %w", err)
	}
	if cp.Sequence > latestSequence {
		return Checkpoint{}, fmt.Errorf(
			"%w: sequence %d is ahead of event log %d",
			ErrInvalidCheckpoint, cp.Sequence, latestSequence,
		)
	}

	id, err := randomID("ckpt_")
	if err != nil {
		return Checkpoint{}, err
	}
	now := s.nowTime()
	checkpoint := *cp
	checkpoint.ID = id
	checkpoint.RunID = run.ID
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
		return Checkpoint{}, fmt.Errorf("insert checkpoint: %w", err)
	}
	if _, err = tx.ExecContext(ctx, queryUpdateRunCheckpoint,
		tenantID, checkpoint.RunID, jsonValue(checkpoint.State), checkpoint.ID, now,
	); err != nil {
		return Checkpoint{}, fmt.Errorf("update run checkpoint: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return Checkpoint{}, fmt.Errorf("commit save checkpoint: %w", err)
	}
	return checkpoint, nil
}

// LatestCheckpoint implements Store.
func (s *PostgresStore) LatestCheckpoint(ctx context.Context, tenantID, runID string) (*Checkpoint, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	var marker int
	err := s.DB.QueryRowContext(ctx, queryRunExists, tenantID, runID).Scan(&marker)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("check run: %w", err)
	}
	checkpoint, err := scanCheckpoint(s.DB.QueryRowContext(ctx, queryLatestCheckpoint, tenantID, runID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCheckpointNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get latest checkpoint: %w", err)
	}
	return checkpoint, nil
}

// ListCheckpoints returns every checkpoint for a run in save order.
func (s *PostgresStore) ListCheckpoints(ctx context.Context, tenantID, runID string) ([]Checkpoint, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	var marker int
	err := s.DB.QueryRowContext(ctx, queryRunExists, tenantID, runID).Scan(&marker)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("check run: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx, queryListCheckpoints, tenantID, runID)
	if err != nil {
		return nil, fmt.Errorf("list checkpoints: %w", err)
	}
	defer func() { _ = rows.Close() }()

	checkpoints := make([]Checkpoint, 0)
	for rows.Next() {
		checkpoint, scanErr := scanCheckpoint(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan checkpoint: %w", scanErr)
		}
		checkpoints = append(checkpoints, *checkpoint)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list checkpoints: %w", err)
	}
	return checkpoints, nil
}

// Transition implements Store.
func (s *PostgresStore) Transition(ctx context.Context, tenantID, runID string, to RunStatus) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if !to.Valid() {
		return nil, fmt.Errorf("%w: %q", ErrInvalidStatus, to)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin transition: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	run, err := s.lockRun(ctx, tx, tenantID, runID)
	if err != nil {
		return nil, err
	}
	if transitionErr := validateTransition(run, to); transitionErr != nil {
		return nil, transitionErr
	}
	if run.Status == to {
		if err = tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit transition: %w", err)
		}
		return run, nil
	}

	now := s.nowTime()
	run.Status = to
	run.LeaseOwner = ""
	run.LeaseUntil = time.Time{}
	run.UpdatedAt = now
	if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(to), now); err != nil {
		return nil, fmt.Errorf("update run status: %w", err)
	}
	if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
		return nil, fmt.Errorf("clear run lease: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transition: %w", err)
	}
	return run, nil
}

// TransitionWithEvent applies a lifecycle transition and appends its event in
// one transaction. A transition to the current status is a no-op and returns a
// nil event, matching Store.Transition. This is an additive PostgresStore
// capability; run.Store does not require it.
func (s *PostgresStore) TransitionWithEvent(
	ctx context.Context,
	tenantID, runID string,
	to RunStatus,
	ev *RunEvent,
) (*Run, *RunEvent, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, nil, err
	}
	if !to.Valid() {
		return nil, nil, fmt.Errorf("%w: %q", ErrInvalidStatus, to)
	}
	if ev == nil {
		return nil, nil, fmt.Errorf("%w: event is required", ErrInvalidEvent)
	}
	if ev.Type == "" {
		return nil, nil, fmt.Errorf("%w: type is required", ErrInvalidEvent)
	}
	if err := validateJSON("payload", ev.Payload); err != nil {
		return nil, nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("begin transition: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	run, err := s.lockRun(ctx, tx, tenantID, runID)
	if err != nil {
		return nil, nil, err
	}
	if transitionErr := validateTransition(run, to); transitionErr != nil {
		return nil, nil, transitionErr
	}
	if run.Status == to {
		if err = tx.Commit(); err != nil {
			return nil, nil, fmt.Errorf("commit transition: %w", err)
		}
		return run, nil, nil
	}

	now := s.nowTime()
	run.Status = to
	run.LeaseOwner = ""
	run.LeaseUntil = time.Time{}
	run.UpdatedAt = now
	if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(to), now); err != nil {
		return nil, nil, fmt.Errorf("update run status: %w", err)
	}
	if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
		return nil, nil, fmt.Errorf("clear run lease: %w", err)
	}
	event, err := s.insertEvent(ctx, tx, tenantID, runID, ev.Type, ev.Payload, now)
	if err != nil {
		return nil, nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("commit transition: %w", err)
	}
	return run, &event, nil
}

// Cancel implements Store.
func (s *PostgresStore) Cancel(ctx context.Context, tenantID, runID string) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin cancel: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	run, err := s.lockRun(ctx, tx, tenantID, runID)
	if err != nil {
		return nil, err
	}
	if run.Status == StatusCanceled {
		if err = tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit cancel: %w", err)
		}
		return run, nil
	}
	if run.Status.Terminal() {
		return nil, fmt.Errorf("%w: cannot cancel %s run", ErrRunTerminal, run.Status)
	}

	now := s.nowTime()
	run.Status = StatusCanceled
	run.LeaseOwner = ""
	run.LeaseUntil = time.Time{}
	run.UpdatedAt = now
	if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(StatusCanceled), now); err != nil {
		return nil, fmt.Errorf("update run status: %w", err)
	}
	if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
		return nil, fmt.Errorf("clear run lease: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit cancel: %w", err)
	}
	return run, nil
}

// Resume implements Store.
func (s *PostgresStore) Resume(ctx context.Context, tenantID, runID string, req ResumeRequest) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin resume: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	run, err := s.lockRun(ctx, tx, tenantID, runID)
	if err != nil {
		return nil, err
	}
	now := s.nowTime()
	if run.Status.Terminal() {
		return nil, fmt.Errorf("%w: cannot resume %s run", ErrRunTerminal, run.Status)
	}
	if run.Status == StatusRunning && run.LeaseOwner != "" && now.Before(run.LeaseUntil) {
		return nil, fmt.Errorf("%w: %s", ErrLeaseHeld, run.LeaseOwner)
	}
	if snapshotErr := s.validateSnapshot(ctx, tx, tenantID, run, req); snapshotErr != nil {
		return nil, snapshotErr
	}
	if run.MaxAttempts > 0 && run.Attempts >= run.MaxAttempts {
		run.Status = StatusExpired
		run.LeaseOwner = ""
		run.LeaseUntil = time.Time{}
		run.UpdatedAt = now
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(StatusExpired), now); err != nil {
			return nil, fmt.Errorf("expire run: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
			return nil, fmt.Errorf("clear run lease: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit resume: %w", err)
		}
		return nil, fmt.Errorf("%w: %d/%d", ErrAttemptsExhausted, run.Attempts, run.MaxAttempts)
	}
	if run.Status == StatusQueued {
		if err = tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit resume: %w", err)
		}
		return run, nil
	}

	run.Status = StatusQueued
	run.LeaseOwner = ""
	run.LeaseUntil = time.Time{}
	run.UpdatedAt = now
	if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, runID, string(StatusQueued), now); err != nil {
		return nil, fmt.Errorf("update run status: %w", err)
	}
	if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, runID); err != nil {
		return nil, fmt.Errorf("clear run lease: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit resume: %w", err)
	}
	return run, nil
}

// Lease implements Store.
func (s *PostgresStore) Lease(ctx context.Context, tenantID, runID string, req LeaseRequest) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if req.Owner == "" || req.TTL <= 0 {
		return nil, fmt.Errorf("%w: owner and positive ttl are required", ErrInvalidLease)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin lease: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	run, err := s.lockRun(ctx, tx, tenantID, runID)
	if err != nil {
		return nil, err
	}
	now := s.nowTime()

	switch run.Status {
	case StatusQueued:
		return s.claim(ctx, tx, tenantID, run, req, now)
	case StatusRunning:
		if run.LeaseOwner != "" && now.Before(run.LeaseUntil) {
			if run.LeaseOwner != req.Owner {
				return nil, fmt.Errorf("%w: %s", ErrLeaseHeld, run.LeaseOwner)
			}
			run.LeaseUntil = now.Add(req.TTL)
			run.UpdatedAt = now
			if _, err = tx.ExecContext(ctx, queryTouchRun, tenantID, runID, now); err != nil {
				return nil, fmt.Errorf("renew run lease: %w", err)
			}
			if leaseErr := upsertLease(ctx, tx, tenantID, runID, req.Owner, run.LeaseUntil, now); leaseErr != nil {
				return nil, leaseErr
			}
			if err = tx.Commit(); err != nil {
				return nil, fmt.Errorf("commit lease: %w", err)
			}
			return run, nil
		}
		return s.claim(ctx, tx, tenantID, run, req, now)
	case StatusWaiting, StatusBlocked:
		return nil, fmt.Errorf("%w: %s run requires resume", ErrInvalidTransition, run.Status)
	default:
		return nil, fmt.Errorf("%w: cannot lease %s run", ErrRunTerminal, run.Status)
	}
}

// Reap implements Store. It scans every tenant because it is a background
// safety net; each reaped run is still updated by its own (tenant_id, run_id)
// pair.
func (s *PostgresStore) Reap(ctx context.Context) ([]Run, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin reap: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := s.nowTime()
	rows, err := tx.QueryContext(ctx, queryReapCandidates, now)
	if err != nil {
		return nil, fmt.Errorf("select expired leases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	reaped := make([]Run, 0)
	for rows.Next() {
		run, scanErr := scanRun(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan reap candidate: %w", scanErr)
		}
		if run.MaxAttempts > 0 && run.Attempts >= run.MaxAttempts {
			run.Status = StatusExpired
		} else {
			run.Status = StatusQueued
		}
		run.LeaseOwner = ""
		run.LeaseUntil = time.Time{}
		run.UpdatedAt = now
		reaped = append(reaped, *run)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("select expired leases: %w", err)
	}
	if err = rows.Close(); err != nil {
		return nil, fmt.Errorf("select expired leases: %w", err)
	}

	for i := range reaped {
		run := &reaped[i]
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, run.TenantID, run.ID, string(run.Status), now); err != nil {
			return nil, fmt.Errorf("update reaped run: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, run.TenantID, run.ID); err != nil {
			return nil, fmt.Errorf("clear reaped lease: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit reap: %w", err)
	}
	return reaped, nil
}

func (s *PostgresStore) claim(
	ctx context.Context,
	tx *sql.Tx,
	tenantID string,
	run *Run,
	req LeaseRequest,
	now time.Time,
) (*Run, error) {
	var err error
	if run.MaxAttempts > 0 && run.Attempts >= run.MaxAttempts {
		run.Status = StatusExpired
		run.LeaseOwner = ""
		run.LeaseUntil = time.Time{}
		run.UpdatedAt = now
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, run.ID, string(StatusExpired), now); err != nil {
			return nil, fmt.Errorf("expire run: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, run.ID); err != nil {
			return nil, fmt.Errorf("clear run lease: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit lease: %w", err)
		}
		return nil, fmt.Errorf("%w: %d/%d", ErrAttemptsExhausted, run.Attempts, run.MaxAttempts)
	}

	run.Status = StatusRunning
	run.Attempts++
	run.LeaseOwner = req.Owner
	run.LeaseUntil = now.Add(req.TTL)
	run.UpdatedAt = now
	if _, err = tx.ExecContext(ctx, queryUpdateRunLease,
		tenantID, run.ID, string(StatusRunning), run.Attempts, now,
	); err != nil {
		return nil, fmt.Errorf("claim run lease: %w", err)
	}
	if leaseErr := upsertLease(ctx, tx, tenantID, run.ID, req.Owner, run.LeaseUntil, now); leaseErr != nil {
		return nil, leaseErr
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit lease: %w", err)
	}
	return run, nil
}

func (s *PostgresStore) validateSnapshot(
	ctx context.Context,
	tx *sql.Tx,
	tenantID string,
	run *Run,
	req ResumeRequest,
) error {
	if req.Rebase {
		return nil
	}
	if req.CheckpointID != "" && req.CheckpointID != run.CheckpointID {
		return fmt.Errorf(
			"%w: run is at checkpoint %q, requested %q",
			ErrSnapshotChanged, run.CheckpointID, req.CheckpointID,
		)
	}
	if len(req.ArtifactRevisions) == 0 || run.CheckpointID == "" {
		return nil
	}

	var raw []byte
	err := tx.QueryRowContext(ctx, queryCheckpointRevisions,
		tenantID, run.ID, run.CheckpointID,
	).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: checkpoint %q is missing", ErrSnapshotChanged, run.CheckpointID)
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
		return fmt.Errorf("%w: artifact revisions differ", ErrSnapshotChanged)
	}
	return nil
}

func (s *PostgresStore) resolveIdempotentCreate(
	ctx context.Context,
	tenantID, key, fingerprint string,
) (CreateResult, error) {
	var runID, existingFingerprint string
	err := s.DB.QueryRowContext(ctx, queryGetIdempotency, tenantID, key).
		Scan(&runID, &existingFingerprint)
	if errors.Is(err, sql.ErrNoRows) {
		return CreateResult{}, fmt.Errorf("%w: idempotency record is missing", ErrRunNotFound)
	}
	if err != nil {
		return CreateResult{}, fmt.Errorf("read idempotency key: %w", err)
	}
	if existingFingerprint != fingerprint {
		return CreateResult{}, fmt.Errorf("%w: %q", ErrIdempotencyConflict, key)
	}
	stored, err := s.Get(ctx, tenantID, runID)
	if err != nil {
		return CreateResult{}, err
	}
	return CreateResult{Run: stored, Created: false}, nil
}

func (s *PostgresStore) getRun(ctx context.Context, q queryer, tenantID, runID string) (*Run, error) {
	run, err := scanRun(q.QueryRowContext(ctx, queryGetRun, tenantID, runID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get run: %w", err)
	}
	return run, nil
}

func (s *PostgresStore) lockRun(ctx context.Context, tx *sql.Tx, tenantID, runID string) (*Run, error) {
	run, err := scanRun(tx.QueryRowContext(ctx, queryLockRun, tenantID, runID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock run: %w", err)
	}
	return run, nil
}

func (s *PostgresStore) insertEvent(
	ctx context.Context,
	tx *sql.Tx,
	tenantID, runID, eventType string,
	payload json.RawMessage,
	now time.Time,
) (RunEvent, error) {
	var sequence int64
	if err := tx.QueryRowContext(ctx, queryNextEventSequence, tenantID, runID).Scan(&sequence); err != nil {
		return RunEvent{}, fmt.Errorf("next event sequence: %w", err)
	}
	id, err := randomID("evt_")
	if err != nil {
		return RunEvent{}, err
	}
	event := RunEvent{
		ID:        id,
		RunID:     runID,
		Sequence:  sequence,
		Type:      eventType,
		Payload:   cloneRaw(payload),
		CreatedAt: now,
	}
	if _, err = tx.ExecContext(ctx, queryInsertEvent,
		tenantID, runID, sequence, id, eventType, jsonValue(event.Payload), now,
	); err != nil {
		return RunEvent{}, fmt.Errorf("insert event: %w", err)
	}
	return event, nil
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

func upsertLease(
	ctx context.Context,
	tx *sql.Tx,
	tenantID, runID, owner string,
	expiresAt, now time.Time,
) error {
	if _, err := tx.ExecContext(ctx, queryUpsertRunLease,
		tenantID, runID, owner, expiresAt, now,
	); err != nil {
		return fmt.Errorf("upsert run lease: %w", err)
	}
	return nil
}

func validateTransition(run *Run, to RunStatus) error {
	if run.Status == to {
		return nil
	}
	if run.Status.Terminal() {
		return fmt.Errorf("%w: cannot transition from %s to %s", ErrRunTerminal, run.Status, to)
	}
	if to == StatusRunning {
		return fmt.Errorf("%w: use Lease or Resume", ErrLeaseRequired)
	}
	if !canTransition(run.Status, to) {
		return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, run.Status, to)
	}
	return nil
}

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

func jsonValue(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	return string(raw)
}

func scanRun(row interface{ Scan(dest ...any) error }) (*Run, error) {
	var (
		run        Run
		input      []byte
		state      []byte
		leaseOwner string
		leaseUntil sql.NullTime
	)
	if err := row.Scan(
		&run.ID,
		&run.TenantID,
		&run.WorkID,
		&run.Kind,
		&run.Status,
		&input,
		&state,
		&run.CheckpointID,
		&run.Attempts,
		&run.MaxAttempts,
		&leaseOwner,
		&leaseUntil,
		&run.CostCents,
		&run.CreatedAt,
		&run.UpdatedAt,
	); err != nil {
		return nil, err
	}
	run.Input = cloneRaw(input)
	run.State = cloneRaw(state)
	run.LeaseOwner = leaseOwner
	if leaseUntil.Valid {
		run.LeaseUntil = leaseUntil.Time
	}
	return &run, nil
}

func scanEvent(row interface{ Scan(dest ...any) error }) (RunEvent, error) {
	var (
		event   RunEvent
		payload []byte
	)
	if err := row.Scan(
		&event.ID,
		&event.RunID,
		&event.Sequence,
		&event.Type,
		&payload,
		&event.CreatedAt,
	); err != nil {
		return RunEvent{}, err
	}
	event.Payload = cloneRaw(payload)
	return event, nil
}

func scanCheckpoint(row interface{ Scan(dest ...any) error }) (*Checkpoint, error) {
	var (
		checkpoint Checkpoint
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

const queryRunColumns = `r.id, r.tenant_id, r.work_id, r.kind, r.status, r.input, r.state, r.checkpoint_id, r.attempts, r.max_attempts, COALESCE(l.owner, ''), l.expires_at, r.cost_cents, r.created_at, r.updated_at`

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

var _ Store = (*PostgresStore)(nil)
