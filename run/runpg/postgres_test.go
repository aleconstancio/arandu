package runpg

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aleconstancio/probat/run"

	"github.com/DATA-DOG/go-sqlmock"
)

const pgTenant = "tenant-1"

type pgClock struct {
	now time.Time
}

func (c *pgClock) Now() time.Time { return c.now }

func (c *pgClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func newPostgresTestStore(t *testing.T) (*PostgresStore, sqlmock.Sqlmock, *pgClock) {
	t.Helper()
	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	clock := &pgClock{now: time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)}
	return NewPostgresStore(conn, WithPostgresClock(clock.Now)), mock, clock
}

func queuedRun(id, tenantID string) *run.Run {
	now := time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)
	return &run.Run{
		ID:          id,
		TenantID:    tenantID,
		Status:      run.StatusQueued,
		MaxAttempts: 3,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func runRows(runs ...*run.Run) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{
		"id", "tenant_id", "work_id", "kind", "status", "input", "state",
		"state_version", "checkpoint_id", "parent_run_id", "forked_from_checkpoint_id",
		"attempts", "max_attempts", "lease_owner", "lease_until",
		"cost_cents", "cost_micro_cents", "created_at", "updated_at",
	})
	for _, r := range runs {
		var input, state any
		if len(r.Input) > 0 {
			input = []byte(r.Input)
		}
		if len(r.State) > 0 {
			state = []byte(r.State)
		}
		var leaseUntil any
		if !r.LeaseUntil.IsZero() {
			leaseUntil = r.LeaseUntil
		}
		rows.AddRow(
			r.ID, r.TenantID, r.WorkID, r.Kind, string(r.Status), input, state,
			r.StateVersion, r.CheckpointID, r.ParentRunID, r.ForkedFromCheckpointID,
			r.Attempts, r.MaxAttempts, r.LeaseOwner, leaseUntil,
			r.CostCents, r.CostMicroCents, r.CreatedAt, r.UpdatedAt,
		)
	}
	return rows
}

func expectQuery(mock sqlmock.Sqlmock, query string) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(regexp.QuoteMeta(query))
}

func expectExec(mock sqlmock.Sqlmock, query string) *sqlmock.ExpectedExec {
	return mock.ExpectExec(regexp.QuoteMeta(query))
}

func expectTenantBegin(mock sqlmock.Sqlmock, tenantID string) {
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("SELECT set_config('app.current_organization', $1, true)")).
		WithArgs(tenantID).
		WillReturnResult(sqlmock.NewResult(0, 1))
}

func TestPostgresCreateIdempotency(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()

	req := &run.CreateRequest{
		IdempotencyKey: "create-1",
		TenantID:       pgTenant,
		WorkID:         "work-1",
		Kind:           "goal",
		Input:          json.RawMessage(`{"prompt":"hello"}`),
		MaxAttempts:    3,
	}
	fingerprint := createFingerprint(req)
	fingerprintHex := hex.EncodeToString(fingerprint[:])

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryGetIdempotency).WithArgs(pgTenant, "create-1").WillReturnError(sql.ErrNoRows)
	expectExec(mock, queryInsertRun).WithArgs(
		pgTenant, sqlmock.AnyArg(), "work-1", "goal", string(run.StatusQueued),
		`{"prompt":"hello"}`, nil, "", 0, 3, int64(0), now, now,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	expectExec(mock, queryInsertIdempotency).WithArgs(
		pgTenant, "create-1", sqlmock.AnyArg(), fingerprintHex, now,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	result, err := store.Create(ctx, req)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !result.Created {
		t.Error("create: Created = false, want true")
	}
	if result.Run.ID == "" || result.Run.Status != run.StatusQueued {
		t.Errorf("create: run = %+v", result.Run)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	// Replaying the same key returns the original run without inserting.
	existing := queuedRun("run_existing", pgTenant)
	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryGetIdempotency).
		WithArgs(pgTenant, "create-1").
		WillReturnRows(sqlmock.NewRows([]string{"run_id", "fingerprint"}).AddRow(existing.ID, fingerprintHex))
	expectQuery(mock, queryGetRun).
		WithArgs(pgTenant, existing.ID).
		WillReturnRows(runRows(existing))
	mock.ExpectCommit()

	replay, err := store.Create(ctx, req)
	if err != nil {
		t.Fatalf("replay create: %v", err)
	}
	if replay.Created {
		t.Error("replay create: Created = true, want false")
	}
	if replay.Run.ID != existing.ID {
		t.Errorf("replay create: ID = %q, want %q", replay.Run.ID, existing.ID)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresCreateIdempotencyConflict(t *testing.T) {
	ctx := context.Background()
	store, mock, _ := newPostgresTestStore(t)

	req := &run.CreateRequest{IdempotencyKey: "create-1", TenantID: pgTenant}
	fingerprint := createFingerprint(req)

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryGetIdempotency).
		WithArgs(pgTenant, "create-1").
		WillReturnRows(sqlmock.NewRows([]string{"run_id", "fingerprint"}).AddRow("run_other", "different"))
	mock.ExpectRollback()

	_, err := store.Create(ctx, req)
	if !errors.Is(err, run.ErrIdempotencyConflict) {
		t.Errorf("create conflict: err = %v, want run.ErrIdempotencyConflict", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
	if hex.EncodeToString(fingerprint[:]) == "different" {
		t.Fatal("fingerprint unexpectedly equals sentinel")
	}
}

func TestPostgresCreateIdempotencyRace(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()

	req := &run.CreateRequest{IdempotencyKey: "create-1", TenantID: pgTenant}
	fingerprint := createFingerprint(req)
	fingerprintHex := hex.EncodeToString(fingerprint[:])
	existing := queuedRun("run_winner", pgTenant)

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryGetIdempotency).WithArgs(pgTenant, "create-1").WillReturnError(sql.ErrNoRows)
	expectExec(mock, queryInsertRun).WithArgs(
		pgTenant, sqlmock.AnyArg(), "", "", string(run.StatusQueued),
		nil, nil, "", 0, 0, int64(0), now, now,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	expectExec(mock, queryInsertIdempotency).WithArgs(
		pgTenant, "create-1", sqlmock.AnyArg(), fingerprintHex, now,
	).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryGetIdempotency).
		WithArgs(pgTenant, "create-1").
		WillReturnRows(sqlmock.NewRows([]string{"run_id", "fingerprint"}).AddRow(existing.ID, fingerprintHex))
	expectQuery(mock, queryGetRun).
		WithArgs(pgTenant, existing.ID).
		WillReturnRows(runRows(existing))
	mock.ExpectCommit()

	result, err := store.Create(ctx, req)
	if err != nil {
		t.Fatalf("create race: %v", err)
	}
	if result.Created {
		t.Error("create race: Created = true, want false")
	}
	if result.Run.ID != existing.ID {
		t.Errorf("create race: ID = %q, want %q", result.Run.ID, existing.ID)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresTransitionWithEvent(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(run.StatusWaiting), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	expectQuery(mock, queryNextEventSequence).
		WithArgs(pgTenant, existing.ID).
		WillReturnRows(sqlmock.NewRows([]string{"sequence"}).AddRow(4))
	expectExec(mock, queryInsertEvent).
		WithArgs(pgTenant, existing.ID, int64(4), sqlmock.AnyArg(), "run.waiting", `{"reason":"user"}`, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	got, event, err := store.TransitionWithEvent(ctx, pgTenant, existing.ID, run.StatusWaiting, &run.Event{
		Type:    "run.waiting",
		Payload: json.RawMessage(`{"reason":"user"}`),
	})
	if err != nil {
		t.Fatalf("transition with event: %v", err)
	}
	if got.Status != run.StatusWaiting {
		t.Errorf("status = %q, want %q", got.Status, run.StatusWaiting)
	}
	if !got.LeaseUntil.IsZero() {
		t.Errorf("lease until = %v, want zero", got.LeaseUntil)
	}
	if event == nil {
		t.Fatal("event is nil")
	}
	if event.Sequence != 4 || event.Type != "run.waiting" || string(event.Payload) != `{"reason":"user"}` {
		t.Errorf("event = %+v", event)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresTransitionWithEventRollsBackState(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)
	boom := errors.New("event insert failed")

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(run.StatusWaiting), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	expectQuery(mock, queryNextEventSequence).
		WithArgs(pgTenant, existing.ID).
		WillReturnRows(sqlmock.NewRows([]string{"sequence"}).AddRow(1))
	expectExec(mock, queryInsertEvent).
		WithArgs(pgTenant, existing.ID, int64(1), sqlmock.AnyArg(), "run.waiting", nil, now).
		WillReturnError(boom)
	mock.ExpectRollback()

	got, event, err := store.TransitionWithEvent(ctx, pgTenant, existing.ID, run.StatusWaiting, &run.Event{Type: "run.waiting"})
	if !errors.Is(err, boom) {
		t.Errorf("transition error = %v, want %v", err, boom)
	}
	if got != nil || event != nil {
		t.Errorf("transition returned run=%v event=%v after failure", got, event)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresSaveCheckpoint(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectQuery(mock, queryLatestEventSequence).
		WithArgs(pgTenant, existing.ID).
		WillReturnRows(sqlmock.NewRows([]string{"sequence"}).AddRow(2))
	expectExec(mock, queryInsertCheckpoint).WithArgs(
		pgTenant, sqlmock.AnyArg(), existing.ID, "snap-1", int64(2),
		`{"step":3}`, `{"docs/spec.md":"rev-1"}`, now,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	expectExec(mock, queryUpdateRunCheckpoint).
		WithArgs(pgTenant, existing.ID, `{"step":3}`, sqlmock.AnyArg(), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	saved, err := store.SaveCheckpoint(ctx, pgTenant, &run.Checkpoint{
		RunID:             existing.ID,
		SnapshotID:        "snap-1",
		State:             json.RawMessage(`{"step":3}`),
		ArtifactRevisions: map[string]string{"docs/spec.md": "rev-1"},
	})
	if err != nil {
		t.Fatalf("save checkpoint: %v", err)
	}
	if saved.ID == "" || saved.Sequence != 2 || !saved.CreatedAt.Equal(now) {
		t.Errorf("checkpoint = %+v", saved)
	}
	if saved.ArtifactRevisions["docs/spec.md"] != "rev-1" {
		t.Errorf("revisions = %v", saved.ArtifactRevisions)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresResumeSnapshotValidation(t *testing.T) {
	ctx := context.Background()
	store, mock, _ := newPostgresTestStore(t)
	existing := queuedRun("run_1", pgTenant)
	existing.Status = run.StatusWaiting
	existing.CheckpointID = "ckpt_1"

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	mock.ExpectRollback()

	_, err := store.Resume(ctx, pgTenant, existing.ID, run.ResumeRequest{CheckpointID: "ckpt_other"})
	if !errors.Is(err, run.ErrSnapshotChanged) {
		t.Errorf("resume mismatch: err = %v, want run.ErrSnapshotChanged", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectQuery(mock, queryCheckpointRevisions).
		WithArgs(pgTenant, existing.ID, "ckpt_1").
		WillReturnRows(sqlmock.NewRows([]string{"artifact_revisions"}).AddRow([]byte(`{"docs/spec.md":"rev-2"}`)))
	mock.ExpectRollback()

	_, err = store.Resume(ctx, pgTenant, existing.ID, run.ResumeRequest{
		ArtifactRevisions: map[string]string{"docs/spec.md": "rev-1"},
	})
	if !errors.Is(err, run.ErrSnapshotChanged) {
		t.Errorf("resume revisions: err = %v, want run.ErrSnapshotChanged", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresResumeQueuesRun(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)
	existing.Status = run.StatusWaiting
	existing.CheckpointID = "ckpt_1"

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectQuery(mock, queryCheckpointRevisions).
		WithArgs(pgTenant, existing.ID, "ckpt_1").
		WillReturnRows(sqlmock.NewRows([]string{"artifact_revisions"}).AddRow([]byte(`{"docs/spec.md":"rev-1"}`)))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(run.StatusQueued), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	got, err := store.Resume(ctx, pgTenant, existing.ID, run.ResumeRequest{
		CheckpointID:      "ckpt_1",
		ArtifactRevisions: map[string]string{"docs/spec.md": "rev-1"},
	})
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if got.Status != run.StatusQueued {
		t.Errorf("status = %q, want %q", got.Status, run.StatusQueued)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresResumeExhaustedExpires(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)
	existing.Attempts = 3

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(run.StatusExpired), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	_, err := store.Resume(ctx, pgTenant, existing.ID, run.ResumeRequest{})
	if !errors.Is(err, run.ErrAttemptsExhausted) {
		t.Errorf("resume exhausted: err = %v, want run.ErrAttemptsExhausted", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresCancel(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)
	existing.Status = run.StatusRunning
	existing.LeaseOwner = "worker-a"
	existing.LeaseUntil = now.Add(time.Minute)

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(run.StatusCanceled), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	canceled, err := store.Cancel(ctx, pgTenant, existing.ID)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if canceled.Status != run.StatusCanceled {
		t.Errorf("status = %q, want %q", canceled.Status, run.StatusCanceled)
	}
	if canceled.LeaseOwner != "" || !canceled.LeaseUntil.IsZero() {
		t.Errorf("cancel kept lease: owner=%q until=%v", canceled.LeaseOwner, canceled.LeaseUntil)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	already := queuedRun("run_2", pgTenant)
	already.Status = run.StatusCanceled
	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, already.ID).WillReturnRows(runRows(already))
	mock.ExpectCommit()

	again, err := store.Cancel(ctx, pgTenant, already.ID)
	if err != nil {
		t.Fatalf("cancel already canceled: %v", err)
	}
	if again.Status != run.StatusCanceled {
		t.Errorf("status = %q, want %q", again.Status, run.StatusCanceled)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	done := queuedRun("run_3", pgTenant)
	done.Status = run.StatusDone
	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, done.ID).WillReturnRows(runRows(done))
	mock.ExpectRollback()

	if _, err = store.Cancel(ctx, pgTenant, done.ID); !errors.Is(err, run.ErrRunTerminal) {
		t.Errorf("cancel done: err = %v, want run.ErrRunTerminal", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresLease(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunLease).
		WithArgs(pgTenant, existing.ID, string(run.StatusRunning), 1, now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryUpsertRunLease).
		WithArgs(pgTenant, existing.ID, "worker-a", now.Add(time.Minute), now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	leased, err := store.Lease(ctx, pgTenant, existing.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if err != nil {
		t.Fatalf("lease: %v", err)
	}
	if leased.Status != run.StatusRunning || leased.Attempts != 1 || leased.LeaseOwner != "worker-a" {
		t.Errorf("leased run = %+v", leased)
	}
	if !leased.LeaseUntil.Equal(now.Add(time.Minute)) {
		t.Errorf("lease until = %v", leased.LeaseUntil)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	running := queuedRun("run_2", pgTenant)
	running.Status = run.StatusRunning
	running.Attempts = 1
	running.LeaseOwner = "worker-a"
	running.LeaseUntil = now.Add(30 * time.Second)
	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, running.ID).WillReturnRows(runRows(running))
	expectExec(mock, queryTouchRun).
		WithArgs(pgTenant, running.ID, now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryUpsertRunLease).
		WithArgs(pgTenant, running.ID, "worker-a", now.Add(time.Minute), now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	renewed, err := store.Lease(ctx, pgTenant, running.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if err != nil {
		t.Fatalf("renew lease: %v", err)
	}
	if !renewed.LeaseUntil.Equal(now.Add(time.Minute)) {
		t.Errorf("renewed until = %v", renewed.LeaseUntil)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	held := queuedRun("run_3", pgTenant)
	held.Status = run.StatusRunning
	held.LeaseOwner = "worker-a"
	held.LeaseUntil = now.Add(time.Minute)
	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, held.ID).WillReturnRows(runRows(held))
	mock.ExpectRollback()

	if _, err = store.Lease(ctx, pgTenant, held.ID, run.LeaseRequest{Owner: "worker-b", TTL: time.Minute}); !errors.Is(err, run.ErrLeaseHeld) {
		t.Errorf("held lease: err = %v, want run.ErrLeaseHeld", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresLeaseExhausted(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)
	existing.Attempts = 3

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(run.StatusExpired), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	_, err := store.Lease(ctx, pgTenant, existing.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if !errors.Is(err, run.ErrAttemptsExhausted) {
		t.Errorf("lease exhausted: err = %v, want run.ErrAttemptsExhausted", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresReap(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()

	requeue := queuedRun("run_1", pgTenant)
	requeue.Status = run.StatusRunning
	requeue.Attempts = 1
	requeue.LeaseOwner = "worker-a"
	requeue.LeaseUntil = now.Add(-time.Second)
	expire := queuedRun("run_2", pgTenant)
	expire.Status = run.StatusRunning
	expire.Attempts = 3
	expire.LeaseOwner = "worker-b"
	expire.LeaseUntil = now.Add(-time.Second)

	mock.ExpectBegin()
	expectQuery(mock, queryReapCandidates).
		WithArgs(now).
		WillReturnRows(runRows(requeue, expire))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, requeue.ID, string(run.StatusQueued), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, requeue.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, expire.ID, string(run.StatusExpired), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, expire.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	reaped, err := store.Reap(ctx)
	if err != nil {
		t.Fatalf("reap: %v", err)
	}
	if len(reaped) != 2 {
		t.Fatalf("reaped %d runs, want 2", len(reaped))
	}
	if reaped[0].ID != requeue.ID || reaped[0].Status != run.StatusQueued {
		t.Errorf("first reaped = %+v", reaped[0])
	}
	if reaped[1].ID != expire.ID || reaped[1].Status != run.StatusExpired {
		t.Errorf("second reaped = %+v", reaped[1])
	}
	for _, item := range reaped {
		if item.LeaseOwner != "" || !item.LeaseUntil.IsZero() {
			t.Errorf("reaped run kept lease: %+v", item)
		}
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresLatestCheckpoint(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()

	expectTenantBegin(mock, pgTenant)
	mock.ExpectQuery(regexp.QuoteMeta(queryRunExists)).
		WithArgs(pgTenant, "run_missing").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	if _, err := store.LatestCheckpoint(ctx, pgTenant, "run_missing"); !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("latest checkpoint on missing run: err = %v, want run.ErrRunNotFound", err)
	}

	expectTenantBegin(mock, pgTenant)
	mock.ExpectQuery(regexp.QuoteMeta(queryRunExists)).
		WithArgs(pgTenant, "run_1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta(queryLatestCheckpoint)).
		WithArgs(pgTenant, "run_1").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	if _, err := store.LatestCheckpoint(ctx, pgTenant, "run_1"); !errors.Is(err, run.ErrCheckpointNotFound) {
		t.Errorf("latest checkpoint on empty run: err = %v, want run.ErrCheckpointNotFound", err)
	}

	expectTenantBegin(mock, pgTenant)
	mock.ExpectQuery(regexp.QuoteMeta(queryRunExists)).
		WithArgs(pgTenant, "run_1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta(queryLatestCheckpoint)).
		WithArgs(pgTenant, "run_1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "run_id", "snapshot_id", "sequence", "state", "artifact_revisions", "created_at",
		}).AddRow("ckpt_1", "run_1", "snap-1", 2, []byte(`{"step":3}`), []byte(`{"docs/spec.md":"rev-1"}`), now))
	mock.ExpectCommit()

	checkpoint, err := store.LatestCheckpoint(ctx, pgTenant, "run_1")
	if err != nil {
		t.Fatalf("latest checkpoint: %v", err)
	}
	if checkpoint.ID != "ckpt_1" || checkpoint.Sequence != 2 || string(checkpoint.State) != `{"step":3}` {
		t.Errorf("checkpoint = %+v", checkpoint)
	}
	if checkpoint.ArtifactRevisions["docs/spec.md"] != "rev-1" {
		t.Errorf("revisions = %v", checkpoint.ArtifactRevisions)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresTenantIsolation(t *testing.T) {
	ctx := context.Background()
	store, mock, _ := newPostgresTestStore(t)

	expectTenantBegin(mock, "tenant-2")
	mock.ExpectQuery(regexp.QuoteMeta(queryGetRun)).
		WithArgs("tenant-2", "run_1").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	if _, err := store.Get(ctx, "tenant-2", "run_1"); !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("cross-tenant get: err = %v, want run.ErrRunNotFound", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPostgresListCheckpoints(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()
	existing := queuedRun("run_1", pgTenant)

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryRunExists).
		WithArgs(pgTenant, existing.ID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
	expectQuery(mock, queryListCheckpoints).
		WithArgs(pgTenant, existing.ID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "run_id", "snapshot_id", "sequence", "state", "artifact_revisions", "created_at",
		}).
			AddRow("ckpt_1", existing.ID, "snap-1", int64(1), []byte(`{"step":1}`), []byte(`{"docs/a.md":"rev-1"}`), now).
			AddRow("ckpt_2", existing.ID, "snap-2", int64(2), []byte(`{"step":2}`), nil, now.Add(time.Second)))
	mock.ExpectCommit()

	checkpoints, err := store.ListCheckpoints(ctx, pgTenant, existing.ID)
	if err != nil {
		t.Fatalf("list checkpoints: %v", err)
	}
	if len(checkpoints) != 2 {
		t.Fatalf("checkpoints = %d, want 2", len(checkpoints))
	}
	if checkpoints[0].ID != "ckpt_1" || checkpoints[1].ID != "ckpt_2" {
		t.Errorf("checkpoint order = [%q %q]", checkpoints[0].ID, checkpoints[1].ID)
	}
	if checkpoints[0].ArtifactRevisions["docs/a.md"] != "rev-1" {
		t.Errorf("revisions = %v", checkpoints[0].ArtifactRevisions)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	expectTenantBegin(mock, pgTenant)
	expectQuery(mock, queryRunExists).
		WithArgs(pgTenant, "run_missing").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	if _, err = store.ListCheckpoints(ctx, pgTenant, "run_missing"); !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("missing run list: err = %v, want run.ErrRunNotFound", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSchemaSQL_And_StandaloneMigrate(t *testing.T) {
	ddl := SchemaSQL()
	for _, table := range []string{"runs", "run_events", "run_checkpoints", "run_idempotency", "run_leases"} {
		if !strings.Contains(ddl, "CREATE TABLE IF NOT EXISTS "+table) {
			t.Fatalf("SchemaSQL missing table %s", table)
		}
	}
	if strings.Contains(ddl, "schema_migrations") {
		t.Fatal("SchemaSQL must not touch host schema_migrations")
	}

	store, mock, _ := newPostgresTestStore(t)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS runs").WillReturnResult(sqlmock.NewResult(0, 0))
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
