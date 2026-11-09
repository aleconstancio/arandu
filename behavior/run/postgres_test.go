package run

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"testing"
	"time"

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

func queuedRun(id, tenantID string) *Run {
	now := time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)
	return &Run{
		ID:          id,
		TenantID:    tenantID,
		Status:      StatusQueued,
		MaxAttempts: 3,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func runRows(runs ...*Run) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{
		"id", "tenant_id", "work_id", "kind", "status", "input", "state",
		"checkpoint_id", "attempts", "max_attempts", "lease_owner", "lease_until",
		"cost_cents", "created_at", "updated_at",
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
			r.CheckpointID, r.Attempts, r.MaxAttempts, r.LeaseOwner, leaseUntil,
			r.CostCents, r.CreatedAt, r.UpdatedAt,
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

func TestPostgresCreateIdempotency(t *testing.T) {
	ctx := context.Background()
	store, mock, clock := newPostgresTestStore(t)
	now := clock.Now()

	req := &CreateRequest{
		IdempotencyKey: "create-1",
		TenantID:       pgTenant,
		WorkID:         "work-1",
		Kind:           "goal",
		Input:          json.RawMessage(`{"prompt":"hello"}`),
		MaxAttempts:    3,
	}
	fingerprint := createFingerprint(req)
	fingerprintHex := hex.EncodeToString(fingerprint[:])

	mock.ExpectBegin()
	expectQuery(mock, queryGetIdempotency).WithArgs(pgTenant, "create-1").WillReturnError(sql.ErrNoRows)
	expectExec(mock, queryInsertRun).WithArgs(
		pgTenant, sqlmock.AnyArg(), "work-1", "goal", string(StatusQueued),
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
	if result.Run.ID == "" || result.Run.Status != StatusQueued {
		t.Errorf("create: run = %+v", result.Run)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	// Replaying the same key returns the original run without inserting.
	existing := queuedRun("run_existing", pgTenant)
	mock.ExpectBegin()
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

	req := &CreateRequest{IdempotencyKey: "create-1", TenantID: pgTenant}
	fingerprint := createFingerprint(req)

	mock.ExpectBegin()
	expectQuery(mock, queryGetIdempotency).
		WithArgs(pgTenant, "create-1").
		WillReturnRows(sqlmock.NewRows([]string{"run_id", "fingerprint"}).AddRow("run_other", "different"))
	mock.ExpectRollback()

	_, err := store.Create(ctx, req)
	if !errors.Is(err, ErrIdempotencyConflict) {
		t.Errorf("create conflict: err = %v, want ErrIdempotencyConflict", err)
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

	req := &CreateRequest{IdempotencyKey: "create-1", TenantID: pgTenant}
	fingerprint := createFingerprint(req)
	fingerprintHex := hex.EncodeToString(fingerprint[:])
	existing := queuedRun("run_winner", pgTenant)

	mock.ExpectBegin()
	expectQuery(mock, queryGetIdempotency).WithArgs(pgTenant, "create-1").WillReturnError(sql.ErrNoRows)
	expectExec(mock, queryInsertRun).WithArgs(
		pgTenant, sqlmock.AnyArg(), "", "", string(StatusQueued),
		nil, nil, "", 0, 0, int64(0), now, now,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	expectExec(mock, queryInsertIdempotency).WithArgs(
		pgTenant, "create-1", sqlmock.AnyArg(), fingerprintHex, now,
	).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	expectQuery(mock, queryGetIdempotency).
		WithArgs(pgTenant, "create-1").
		WillReturnRows(sqlmock.NewRows([]string{"run_id", "fingerprint"}).AddRow(existing.ID, fingerprintHex))
	expectQuery(mock, queryGetRun).
		WithArgs(pgTenant, existing.ID).
		WillReturnRows(runRows(existing))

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

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(StatusWaiting), now).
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

	got, event, err := store.TransitionWithEvent(ctx, pgTenant, existing.ID, StatusWaiting, &RunEvent{
		Type:    "run.waiting",
		Payload: json.RawMessage(`{"reason":"user"}`),
	})
	if err != nil {
		t.Fatalf("transition with event: %v", err)
	}
	if got.Status != StatusWaiting {
		t.Errorf("status = %q, want %q", got.Status, StatusWaiting)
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

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(StatusWaiting), now).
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

	got, event, err := store.TransitionWithEvent(ctx, pgTenant, existing.ID, StatusWaiting, &RunEvent{Type: "run.waiting"})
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

	mock.ExpectBegin()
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

	saved, err := store.SaveCheckpoint(ctx, pgTenant, &Checkpoint{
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
	existing.Status = StatusWaiting
	existing.CheckpointID = "ckpt_1"

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	mock.ExpectRollback()

	_, err := store.Resume(ctx, pgTenant, existing.ID, ResumeRequest{CheckpointID: "ckpt_other"})
	if !errors.Is(err, ErrSnapshotChanged) {
		t.Errorf("resume mismatch: err = %v, want ErrSnapshotChanged", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectQuery(mock, queryCheckpointRevisions).
		WithArgs(pgTenant, existing.ID, "ckpt_1").
		WillReturnRows(sqlmock.NewRows([]string{"artifact_revisions"}).AddRow([]byte(`{"docs/spec.md":"rev-2"}`)))
	mock.ExpectRollback()

	_, err = store.Resume(ctx, pgTenant, existing.ID, ResumeRequest{
		ArtifactRevisions: map[string]string{"docs/spec.md": "rev-1"},
	})
	if !errors.Is(err, ErrSnapshotChanged) {
		t.Errorf("resume revisions: err = %v, want ErrSnapshotChanged", err)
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
	existing.Status = StatusWaiting
	existing.CheckpointID = "ckpt_1"

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectQuery(mock, queryCheckpointRevisions).
		WithArgs(pgTenant, existing.ID, "ckpt_1").
		WillReturnRows(sqlmock.NewRows([]string{"artifact_revisions"}).AddRow([]byte(`{"docs/spec.md":"rev-1"}`)))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(StatusQueued), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	got, err := store.Resume(ctx, pgTenant, existing.ID, ResumeRequest{
		CheckpointID:      "ckpt_1",
		ArtifactRevisions: map[string]string{"docs/spec.md": "rev-1"},
	})
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if got.Status != StatusQueued {
		t.Errorf("status = %q, want %q", got.Status, StatusQueued)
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

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(StatusExpired), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	_, err := store.Resume(ctx, pgTenant, existing.ID, ResumeRequest{})
	if !errors.Is(err, ErrAttemptsExhausted) {
		t.Errorf("resume exhausted: err = %v, want ErrAttemptsExhausted", err)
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
	existing.Status = StatusRunning
	existing.LeaseOwner = "worker-a"
	existing.LeaseUntil = now.Add(time.Minute)

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(StatusCanceled), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	canceled, err := store.Cancel(ctx, pgTenant, existing.ID)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if canceled.Status != StatusCanceled {
		t.Errorf("status = %q, want %q", canceled.Status, StatusCanceled)
	}
	if canceled.LeaseOwner != "" || !canceled.LeaseUntil.IsZero() {
		t.Errorf("cancel kept lease: owner=%q until=%v", canceled.LeaseOwner, canceled.LeaseUntil)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	already := queuedRun("run_2", pgTenant)
	already.Status = StatusCanceled
	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, already.ID).WillReturnRows(runRows(already))
	mock.ExpectCommit()

	again, err := store.Cancel(ctx, pgTenant, already.ID)
	if err != nil {
		t.Fatalf("cancel already canceled: %v", err)
	}
	if again.Status != StatusCanceled {
		t.Errorf("status = %q, want %q", again.Status, StatusCanceled)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	done := queuedRun("run_3", pgTenant)
	done.Status = StatusDone
	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, done.ID).WillReturnRows(runRows(done))
	mock.ExpectRollback()

	if _, err = store.Cancel(ctx, pgTenant, done.ID); !errors.Is(err, ErrRunTerminal) {
		t.Errorf("cancel done: err = %v, want ErrRunTerminal", err)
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

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunLease).
		WithArgs(pgTenant, existing.ID, string(StatusRunning), 1, now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryUpsertRunLease).
		WithArgs(pgTenant, existing.ID, "worker-a", now.Add(time.Minute), now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	leased, err := store.Lease(ctx, pgTenant, existing.ID, LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if err != nil {
		t.Fatalf("lease: %v", err)
	}
	if leased.Status != StatusRunning || leased.Attempts != 1 || leased.LeaseOwner != "worker-a" {
		t.Errorf("leased run = %+v", leased)
	}
	if !leased.LeaseUntil.Equal(now.Add(time.Minute)) {
		t.Errorf("lease until = %v", leased.LeaseUntil)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	running := queuedRun("run_2", pgTenant)
	running.Status = StatusRunning
	running.Attempts = 1
	running.LeaseOwner = "worker-a"
	running.LeaseUntil = now.Add(30 * time.Second)
	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, running.ID).WillReturnRows(runRows(running))
	expectExec(mock, queryTouchRun).
		WithArgs(pgTenant, running.ID, now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryUpsertRunLease).
		WithArgs(pgTenant, running.ID, "worker-a", now.Add(time.Minute), now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	renewed, err := store.Lease(ctx, pgTenant, running.ID, LeaseRequest{Owner: "worker-a", TTL: time.Minute})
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
	held.Status = StatusRunning
	held.LeaseOwner = "worker-a"
	held.LeaseUntil = now.Add(time.Minute)
	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, held.ID).WillReturnRows(runRows(held))
	mock.ExpectRollback()

	if _, err = store.Lease(ctx, pgTenant, held.ID, LeaseRequest{Owner: "worker-b", TTL: time.Minute}); !errors.Is(err, ErrLeaseHeld) {
		t.Errorf("held lease: err = %v, want ErrLeaseHeld", err)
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

	mock.ExpectBegin()
	expectQuery(mock, queryLockRun).WithArgs(pgTenant, existing.ID).WillReturnRows(runRows(existing))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, existing.ID, string(StatusExpired), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, existing.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	_, err := store.Lease(ctx, pgTenant, existing.ID, LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if !errors.Is(err, ErrAttemptsExhausted) {
		t.Errorf("lease exhausted: err = %v, want ErrAttemptsExhausted", err)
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
	requeue.Status = StatusRunning
	requeue.Attempts = 1
	requeue.LeaseOwner = "worker-a"
	requeue.LeaseUntil = now.Add(-time.Second)
	expire := queuedRun("run_2", pgTenant)
	expire.Status = StatusRunning
	expire.Attempts = 3
	expire.LeaseOwner = "worker-b"
	expire.LeaseUntil = now.Add(-time.Second)

	mock.ExpectBegin()
	expectQuery(mock, queryReapCandidates).
		WithArgs(now).
		WillReturnRows(runRows(requeue, expire))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, requeue.ID, string(StatusQueued), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryClearRunLease).
		WithArgs(pgTenant, requeue.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectExec(mock, queryUpdateRunStatus).
		WithArgs(pgTenant, expire.ID, string(StatusExpired), now).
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
	if reaped[0].ID != requeue.ID || reaped[0].Status != StatusQueued {
		t.Errorf("first reaped = %+v", reaped[0])
	}
	if reaped[1].ID != expire.ID || reaped[1].Status != StatusExpired {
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

	mock.ExpectQuery(regexp.QuoteMeta(queryRunExists)).
		WithArgs(pgTenant, "run_missing").
		WillReturnError(sql.ErrNoRows)
	if _, err := store.LatestCheckpoint(ctx, pgTenant, "run_missing"); !errors.Is(err, ErrRunNotFound) {
		t.Errorf("latest checkpoint on missing run: err = %v, want ErrRunNotFound", err)
	}

	mock.ExpectQuery(regexp.QuoteMeta(queryRunExists)).
		WithArgs(pgTenant, "run_1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta(queryLatestCheckpoint)).
		WithArgs(pgTenant, "run_1").
		WillReturnError(sql.ErrNoRows)
	if _, err := store.LatestCheckpoint(ctx, pgTenant, "run_1"); !errors.Is(err, ErrCheckpointNotFound) {
		t.Errorf("latest checkpoint on empty run: err = %v, want ErrCheckpointNotFound", err)
	}

	mock.ExpectQuery(regexp.QuoteMeta(queryRunExists)).
		WithArgs(pgTenant, "run_1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta(queryLatestCheckpoint)).
		WithArgs(pgTenant, "run_1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "run_id", "snapshot_id", "sequence", "state", "artifact_revisions", "created_at",
		}).AddRow("ckpt_1", "run_1", "snap-1", 2, []byte(`{"step":3}`), []byte(`{"docs/spec.md":"rev-1"}`), now))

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

	mock.ExpectQuery(regexp.QuoteMeta(queryGetRun)).
		WithArgs("tenant-2", "run_1").
		WillReturnError(sql.ErrNoRows)

	if _, err := store.Get(ctx, "tenant-2", "run_1"); !errors.Is(err, ErrRunNotFound) {
		t.Errorf("cross-tenant get: err = %v, want ErrRunNotFound", err)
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

	expectQuery(mock, queryRunExists).
		WithArgs(pgTenant, "run_missing").
		WillReturnError(sql.ErrNoRows)
	if _, err = store.ListCheckpoints(ctx, pgTenant, "run_missing"); !errors.Is(err, ErrRunNotFound) {
		t.Errorf("missing run list: err = %v, want ErrRunNotFound", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
