package run_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"sync"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/behavior/run"
)

const tenant = "tenant-1"

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{
		now: time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC),
	}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newTestStore(t *testing.T) (*run.MemoryStore, *fakeClock) {
	t.Helper()
	clock := newFakeClock()
	return run.NewMemoryStore(run.WithClock(clock.Now)), clock
}

func mustCreate(t *testing.T, store *run.MemoryStore, req run.CreateRequest) *run.Run {
	t.Helper()
	if req.TenantID == "" {
		req.TenantID = tenant
	}
	result, err := store.Create(context.Background(), &req)
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	if !result.Created {
		t.Fatal("create run: expected a new run")
	}
	return result.Run
}

func TestCreateIdempotency(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	req := run.CreateRequest{
		IdempotencyKey: "create-1",
		TenantID:       tenant,
		WorkID:         "work-1",
		Kind:           "goal",
		Input:          json.RawMessage(`{"prompt":"hello"}`),
		MaxAttempts:    3,
	}

	first, err := store.Create(ctx, &req)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	if !first.Created {
		t.Fatal("first create: Created = false, want true")
	}
	if first.Run.ID == "" {
		t.Fatal("first create: empty run ID")
	}
	if first.Run.Status != run.StatusQueued {
		t.Errorf("first create: Status = %q, want %q", first.Run.Status, run.StatusQueued)
	}
	if first.Run.Attempts != 0 {
		t.Errorf("first create: Attempts = %d, want 0", first.Run.Attempts)
	}
	if first.Run.MaxAttempts != 3 {
		t.Errorf("first create: MaxAttempts = %d, want 3", first.Run.MaxAttempts)
	}
	if string(first.Run.Input) != string(req.Input) {
		t.Errorf("first create: Input = %s, want %s", first.Run.Input, req.Input)
	}

	second, err := store.Create(ctx, &req)
	if err != nil {
		t.Fatalf("duplicate create: %v", err)
	}
	if second.Created {
		t.Error("duplicate create: Created = true, want false")
	}
	if second.Run.ID != first.Run.ID {
		t.Errorf("duplicate create: ID = %q, want %q", second.Run.ID, first.Run.ID)
	}
	if !second.Run.CreatedAt.Equal(first.Run.CreatedAt) {
		t.Errorf("duplicate create: CreatedAt changed: %v -> %v", first.Run.CreatedAt, second.Run.CreatedAt)
	}

	runs, err := store.List(ctx, &run.ListOptions{TenantID: tenant})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(runs) != 1 {
		t.Errorf("list: got %d runs, want 1", len(runs))
	}

	_, err = store.Get(ctx, "tenant-2", first.Run.ID)
	if !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("get with wrong tenant: err = %v, want ErrRunNotFound", err)
	}

	otherTenant := req
	otherTenant.TenantID = "tenant-2"
	third, err := store.Create(ctx, &otherTenant)
	if err != nil {
		t.Fatalf("create other tenant: %v", err)
	}
	if !third.Created {
		t.Error("create other tenant: Created = false, want true")
	}
	if third.Run.ID == first.Run.ID {
		t.Error("create other tenant returned the first tenant's run")
	}

	conflict := req
	conflict.Input = json.RawMessage(`{"prompt":"different"}`)
	if _, err := store.Create(ctx, &conflict); !errors.Is(err, run.ErrIdempotencyConflict) {
		t.Errorf("conflicting create: err = %v, want ErrIdempotencyConflict", err)
	}

	noKey := run.CreateRequest{TenantID: tenant}
	firstNoKey := mustCreate(t, store, noKey)
	secondNoKey := mustCreate(t, store, noKey)
	if firstNoKey.ID == secondNoKey.ID {
		t.Error("creates without idempotency key must be distinct runs")
	}
}

func TestCreateConcurrentIdempotency(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	const workers = 16

	req := run.CreateRequest{
		IdempotencyKey: "concurrent-1",
		TenantID:       tenant,
		WorkID:         "work-1",
	}
	type outcome struct {
		id      string
		created bool
		err     error
	}
	results := make(chan outcome, workers)
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		go func() {
			<-start
			result, err := store.Create(ctx, &req)
			if err != nil {
				results <- outcome{err: err}
				return
			}
			results <- outcome{id: result.Run.ID, created: result.Created}
		}()
	}
	close(start)

	createdCount := 0
	firstID := ""
	for i := 0; i < workers; i++ {
		result := <-results
		if result.err != nil {
			t.Fatalf("concurrent create: %v", result.err)
		}
		if firstID == "" {
			firstID = result.id
		}
		if result.id != firstID {
			t.Errorf("concurrent create: ID = %q, want %q", result.id, firstID)
		}
		if result.created {
			createdCount++
		}
	}
	if createdCount != 1 {
		t.Errorf("concurrent create: created %d runs, want 1", createdCount)
	}
}

func TestListFilters(t *testing.T) {
	store, clock := newTestStore(t)
	ctx := context.Background()

	first := mustCreate(t, store, run.CreateRequest{WorkID: "work-a", Kind: "goal"})
	clock.Advance(time.Second)
	second := mustCreate(t, store, run.CreateRequest{WorkID: "work-a", Kind: "review"})
	clock.Advance(time.Second)
	third := mustCreate(t, store, run.CreateRequest{WorkID: "work-b", Kind: "goal"})
	mustCreate(t, store, run.CreateRequest{TenantID: "tenant-2", WorkID: "work-a", Kind: "goal"})

	all, err := store.List(ctx, &run.ListOptions{TenantID: tenant})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("list all: got %d runs, want 3", len(all))
	}
	if all[0].ID != first.ID || all[1].ID != second.ID || all[2].ID != third.ID {
		t.Errorf("list all: unexpected order: %q, %q, %q", all[0].ID, all[1].ID, all[2].ID)
	}

	byWork, err := store.List(ctx, &run.ListOptions{TenantID: tenant, WorkID: "work-a"})
	if err != nil {
		t.Fatalf("list by work: %v", err)
	}
	if len(byWork) != 2 {
		t.Errorf("list by work: got %d runs, want 2", len(byWork))
	}

	byKind, err := store.List(ctx, &run.ListOptions{TenantID: tenant, Kind: "goal"})
	if err != nil {
		t.Fatalf("list by kind: %v", err)
	}
	if len(byKind) != 2 {
		t.Errorf("list by kind: got %d runs, want 2", len(byKind))
	}

	_, err = store.Lease(ctx, tenant, first.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if err != nil {
		t.Fatalf("lease: %v", err)
	}
	byStatus, err := store.List(ctx, &run.ListOptions{TenantID: tenant, Statuses: []run.RunStatus{run.StatusRunning}})
	if err != nil {
		t.Fatalf("list by status: %v", err)
	}
	if len(byStatus) != 1 || byStatus[0].ID != first.ID {
		t.Errorf("list by status: got %v, want only %q", byStatus, first.ID)
	}

	limited, err := store.List(ctx, &run.ListOptions{TenantID: tenant, Limit: 2})
	if err != nil {
		t.Fatalf("list limited: %v", err)
	}
	if len(limited) != 2 || limited[0].ID != first.ID || limited[1].ID != second.ID {
		t.Errorf("list limited: unexpected result %v", limited)
	}

	if _, err := store.List(ctx, &run.ListOptions{TenantID: tenant, Statuses: []run.RunStatus{"bogus"}}); !errors.Is(err, run.ErrInvalidStatus) {
		t.Errorf("list invalid status: err = %v, want ErrInvalidStatus", err)
	}
	if _, err := store.List(ctx, &run.ListOptions{TenantID: tenant, Limit: -1}); !errors.Is(err, run.ErrInvalidRequest) {
		t.Errorf("list negative limit: err = %v, want ErrInvalidRequest", err)
	}
	if _, err := store.List(ctx, &run.ListOptions{}); !errors.Is(err, run.ErrInvalidRequest) {
		t.Errorf("list without tenant: err = %v, want ErrInvalidRequest", err)
	}
}

func TestEventLogMonotonic(t *testing.T) {
	store, clock := newTestStore(t)
	ctx := context.Background()
	created := mustCreate(t, store, run.CreateRequest{})

	payloads := []string{`{"step":"intent"}`, `{"step":"tool"}`, `{"step":"note"}`}
	for i, payload := range payloads {
		ev, err := store.AppendEvent(ctx, tenant, &run.RunEvent{
			RunID:   created.ID,
			Type:    "step",
			Payload: json.RawMessage(payload),
		})
		if err != nil {
			t.Fatalf("append event %d: %v", i, err)
		}
		if ev.ID == "" {
			t.Errorf("append event %d: empty ID", i)
		}
		if ev.Sequence != int64(i+1) {
			t.Errorf("append event %d: Sequence = %d, want %d", i, ev.Sequence, i+1)
		}
		if !ev.CreatedAt.Equal(clock.Now()) {
			t.Errorf("append event %d: CreatedAt = %v, want %v", i, ev.CreatedAt, clock.Now())
		}
		if string(ev.Payload) != payload {
			t.Errorf("append event %d: Payload = %s, want %s", i, ev.Payload, payload)
		}
		clock.Advance(time.Second)
	}

	all, err := store.Events(ctx, tenant, created.ID, 0)
	if err != nil {
		t.Fatalf("events: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("events: got %d, want 3", len(all))
	}
	tail, err := store.Events(ctx, tenant, created.ID, 1)
	if err != nil {
		t.Fatalf("events after 1: %v", err)
	}
	if len(tail) != 2 || tail[0].Sequence != 2 || tail[1].Sequence != 3 {
		t.Errorf("events after 1: got %v", tail)
	}

	if _, err := store.AppendEvent(ctx, tenant, &run.RunEvent{RunID: created.ID}); !errors.Is(err, run.ErrInvalidEvent) {
		t.Errorf("append event without type: err = %v, want ErrInvalidEvent", err)
	}
	if _, err := store.AppendEvent(ctx, tenant, &run.RunEvent{RunID: "missing", Type: "step"}); !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("append event to missing run: err = %v, want ErrRunNotFound", err)
	}
}

func TestCheckpointRoundTrip(t *testing.T) {
	store, clock := newTestStore(t)
	ctx := context.Background()
	created := mustCreate(t, store, run.CreateRequest{})

	if _, err := store.LatestCheckpoint(ctx, tenant, created.ID); !errors.Is(err, run.ErrCheckpointNotFound) {
		t.Errorf("latest checkpoint before save: err = %v, want ErrCheckpointNotFound", err)
	}
	for i := 0; i < 2; i++ {
		if _, err := store.AppendEvent(ctx, tenant, &run.RunEvent{RunID: created.ID, Type: "step"}); err != nil {
			t.Fatalf("append event: %v", err)
		}
	}

	revisions := map[string]string{"docs/spec.md": "rev-1"}
	saved, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{
		RunID:             created.ID,
		SnapshotID:        "snap-1",
		State:             json.RawMessage(`{"step":3}`),
		ArtifactRevisions: revisions,
	})
	if err != nil {
		t.Fatalf("save checkpoint: %v", err)
	}
	if saved.ID == "" {
		t.Error("save checkpoint: empty ID")
	}
	if saved.Sequence != 2 {
		t.Errorf("save checkpoint: Sequence = %d, want 2", saved.Sequence)
	}
	if !saved.CreatedAt.Equal(clock.Now()) {
		t.Errorf("save checkpoint: CreatedAt = %v, want %v", saved.CreatedAt, clock.Now())
	}

	gotRun, err := store.Get(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("get after checkpoint: %v", err)
	}
	if gotRun.CheckpointID != saved.ID {
		t.Errorf("run CheckpointID = %q, want %q", gotRun.CheckpointID, saved.ID)
	}
	if string(gotRun.State) != `{"step":3}` {
		t.Errorf("run State = %s, want {\"step\":3}", gotRun.State)
	}

	latest, err := store.LatestCheckpoint(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("latest checkpoint: %v", err)
	}
	if latest.ID != saved.ID || latest.SnapshotID != "snap-1" || latest.Sequence != 2 {
		t.Errorf("latest checkpoint = %+v, want saved checkpoint", latest)
	}
	if string(latest.State) != `{"step":3}` {
		t.Errorf("checkpoint State = %s", latest.State)
	}
	if !maps.Equal(latest.ArtifactRevisions, revisions) {
		t.Errorf("checkpoint revisions = %v, want %v", latest.ArtifactRevisions, revisions)
	}

	latest.State[0] = 'X'
	latest.ArtifactRevisions["docs/spec.md"] = "mutated"
	reloaded, err := store.LatestCheckpoint(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("reload checkpoint: %v", err)
	}
	if string(reloaded.State) != `{"step":3}` {
		t.Errorf("checkpoint state aliased: %s", reloaded.State)
	}
	if reloaded.ArtifactRevisions["docs/spec.md"] != "rev-1" {
		t.Error("checkpoint revisions aliased")
	}

	clock.Advance(time.Minute)
	second, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{
		RunID:      created.ID,
		SnapshotID: "snap-2",
		State:      json.RawMessage(`{"step":4}`),
	})
	if err != nil {
		t.Fatalf("save second checkpoint: %v", err)
	}
	latest, err = store.LatestCheckpoint(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("latest second checkpoint: %v", err)
	}
	if latest.ID != second.ID || latest.SnapshotID != "snap-2" {
		t.Errorf("latest checkpoint = %+v, want second checkpoint", latest)
	}

	other := mustCreate(t, store, run.CreateRequest{})
	if _, err := store.LatestCheckpoint(ctx, tenant, other.ID); !errors.Is(err, run.ErrCheckpointNotFound) {
		t.Errorf("latest on empty run: err = %v, want ErrCheckpointNotFound", err)
	}
	if _, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{RunID: "missing"}); !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("save on missing run: err = %v, want ErrRunNotFound", err)
	}
	if _, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{RunID: created.ID, Sequence: 99}); !errors.Is(err, run.ErrInvalidCheckpoint) {
		t.Errorf("checkpoint ahead of log: err = %v, want ErrInvalidCheckpoint", err)
	}
	if _, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{
		RunID: created.ID,
		State: json.RawMessage(`{"broken":`),
	}); !errors.Is(err, run.ErrInvalidRequest) {
		t.Errorf("checkpoint with invalid state: err = %v, want ErrInvalidRequest", err)
	}
}

func TestTransitionRules(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	created := mustCreate(t, store, run.CreateRequest{})

	if _, err := store.Transition(ctx, tenant, created.ID, run.StatusDone); !errors.Is(err, run.ErrInvalidTransition) {
		t.Errorf("queued to done: err = %v, want ErrInvalidTransition", err)
	}
	if _, err := store.Transition(ctx, tenant, created.ID, run.StatusRunning); !errors.Is(err, run.ErrLeaseRequired) {
		t.Errorf("transition to running: err = %v, want ErrLeaseRequired", err)
	}
	same, err := store.Transition(ctx, tenant, created.ID, run.StatusQueued)
	if err != nil {
		t.Fatalf("same-status transition: %v", err)
	}
	if same.Status != run.StatusQueued {
		t.Errorf("same-status transition: Status = %q", same.Status)
	}
	_, err = store.Transition(ctx, tenant, created.ID, run.RunStatus("bogus"))
	if !errors.Is(err, run.ErrInvalidStatus) {
		t.Errorf("invalid target status: err = %v, want ErrInvalidStatus", err)
	}

	waiting, err := store.Transition(ctx, tenant, created.ID, run.StatusWaiting)
	if err != nil {
		t.Fatalf("queued to waiting: %v", err)
	}
	if waiting.Status != run.StatusWaiting {
		t.Fatalf("queued to waiting: Status = %q", waiting.Status)
	}
	_, err = store.Transition(ctx, tenant, created.ID, run.StatusQueued)
	if !errors.Is(err, run.ErrInvalidTransition) {
		t.Errorf("waiting to queued: err = %v, want ErrInvalidTransition", err)
	}
	_, err = store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if !errors.Is(err, run.ErrInvalidTransition) {
		t.Errorf("lease waiting run: err = %v, want ErrInvalidTransition", err)
	}

	resumed, err := store.Resume(ctx, tenant, created.ID, run.ResumeRequest{})
	if err != nil {
		t.Fatalf("resume waiting run: %v", err)
	}
	if resumed.Status != run.StatusQueued {
		t.Errorf("resume waiting run: Status = %q, want queued", resumed.Status)
	}

	leased, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if err != nil {
		t.Fatalf("lease queued run: %v", err)
	}
	done, err := store.Transition(ctx, tenant, created.ID, run.StatusDone)
	if err != nil {
		t.Fatalf("running to done: %v", err)
	}
	if done.Status != run.StatusDone {
		t.Errorf("running to done: Status = %q", done.Status)
	}
	if done.LeaseOwner != "" || !done.LeaseUntil.IsZero() {
		t.Errorf("terminal run kept lease: owner=%q until=%v", done.LeaseOwner, done.LeaseUntil)
	}
	if leased.Attempts != 1 {
		t.Errorf("lease: Attempts = %d, want 1", leased.Attempts)
	}
	if _, err := store.Transition(ctx, tenant, created.ID, run.StatusRunning); !errors.Is(err, run.ErrRunTerminal) {
		t.Errorf("terminal transition: err = %v, want ErrRunTerminal", err)
	}
	if _, err := store.Cancel(ctx, tenant, created.ID); !errors.Is(err, run.ErrRunTerminal) {
		t.Errorf("cancel done run: err = %v, want ErrRunTerminal", err)
	}
}

func TestCancelIdempotency(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	created := mustCreate(t, store, run.CreateRequest{})
	if _, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute}); err != nil {
		t.Fatalf("lease: %v", err)
	}

	canceled, err := store.Cancel(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if canceled.Status != run.StatusCanceled {
		t.Errorf("cancel: Status = %q, want canceled", canceled.Status)
	}
	if canceled.LeaseOwner != "" || !canceled.LeaseUntil.IsZero() {
		t.Errorf("cancel kept lease: owner=%q until=%v", canceled.LeaseOwner, canceled.LeaseUntil)
	}

	again, err := store.Cancel(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("second cancel: %v", err)
	}
	if again.Status != run.StatusCanceled {
		t.Errorf("second cancel: Status = %q, want canceled", again.Status)
	}

	if _, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-b", TTL: time.Minute}); !errors.Is(err, run.ErrRunTerminal) {
		t.Errorf("lease canceled run: err = %v, want ErrRunTerminal", err)
	}
	if _, err := store.Resume(ctx, tenant, created.ID, run.ResumeRequest{}); !errors.Is(err, run.ErrRunTerminal) {
		t.Errorf("resume canceled run: err = %v, want ErrRunTerminal", err)
	}
}

func TestLeaseExpiryAndReap(t *testing.T) {
	store, clock := newTestStore(t)
	ctx := context.Background()
	created := mustCreate(t, store, run.CreateRequest{MaxAttempts: 2})
	start := clock.Now()

	leased, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-a", TTL: 10 * time.Second})
	if err != nil {
		t.Fatalf("lease: %v", err)
	}
	if leased.Status != run.StatusRunning {
		t.Errorf("lease: Status = %q, want running", leased.Status)
	}
	if leased.Attempts != 1 {
		t.Errorf("lease: Attempts = %d, want 1", leased.Attempts)
	}
	if !leased.LeaseUntil.Equal(start.Add(10 * time.Second)) {
		t.Errorf("lease: LeaseUntil = %v, want %v", leased.LeaseUntil, start.Add(10*time.Second))
	}

	_, err = store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-b", TTL: time.Minute})
	if !errors.Is(err, run.ErrLeaseHeld) {
		t.Errorf("lease held by other owner: err = %v, want ErrLeaseHeld", err)
	}

	clock.Advance(5 * time.Second)
	renewed, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-a", TTL: 10 * time.Second})
	if err != nil {
		t.Fatalf("renew lease: %v", err)
	}
	if renewed.Attempts != 1 {
		t.Errorf("renew lease: Attempts = %d, want 1", renewed.Attempts)
	}
	if !renewed.LeaseUntil.Equal(start.Add(15 * time.Second)) {
		t.Errorf("renew lease: LeaseUntil = %v, want %v", renewed.LeaseUntil, start.Add(15*time.Second))
	}

	reaped, err := store.Reap(ctx)
	if err != nil {
		t.Fatalf("reap with valid lease: %v", err)
	}
	if len(reaped) != 0 {
		t.Errorf("reap with valid lease: reaped %d runs, want 0", len(reaped))
	}

	clock.Advance(11 * time.Second)
	reaped, err = store.Reap(ctx)
	if err != nil {
		t.Fatalf("reap expired lease: %v", err)
	}
	if len(reaped) != 1 {
		t.Fatalf("reap expired lease: reaped %d runs, want 1", len(reaped))
	}
	reapedRun := reaped[0]
	if reapedRun.Status != run.StatusQueued {
		t.Errorf("reaped run: Status = %q, want queued", reapedRun.Status)
	}
	if reapedRun.Attempts != 1 {
		t.Errorf("reaped run: Attempts = %d, want 1", reapedRun.Attempts)
	}
	if reapedRun.LeaseOwner != "" || !reapedRun.LeaseUntil.IsZero() {
		t.Errorf("reaped run kept lease: owner=%q until=%v", reapedRun.LeaseOwner, reapedRun.LeaseUntil)
	}
	reaped, err = store.Reap(ctx)
	if err != nil {
		t.Fatalf("second reap: %v", err)
	}
	if len(reaped) != 0 {
		t.Errorf("second reap: reaped %d runs, want 0", len(reaped))
	}

	clock.Advance(time.Second)
	claimed, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-b", TTL: 10 * time.Second})
	if err != nil {
		t.Fatalf("lease after reap: %v", err)
	}
	if claimed.Attempts != 2 {
		t.Errorf("lease after reap: Attempts = %d, want 2", claimed.Attempts)
	}

	clock.Advance(10 * time.Second)
	reaped, err = store.Reap(ctx)
	if err != nil {
		t.Fatalf("reap exhausted lease: %v", err)
	}
	if len(reaped) != 1 {
		t.Fatalf("reap exhausted lease: reaped %d runs, want 1", len(reaped))
	}
	if reaped[0].Status != run.StatusExpired {
		t.Errorf("exhausted run: Status = %q, want expired", reaped[0].Status)
	}
	_, err = store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-c", TTL: time.Minute})
	if !errors.Is(err, run.ErrRunTerminal) {
		t.Errorf("lease expired run: err = %v, want ErrRunTerminal", err)
	}

	paused := mustCreate(t, store, run.CreateRequest{})
	_, err = store.Lease(ctx, tenant, paused.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute})
	if err != nil {
		t.Fatalf("lease paused run: %v", err)
	}
	_, err = store.Transition(ctx, tenant, paused.ID, run.StatusWaiting)
	if err != nil {
		t.Fatalf("pause run: %v", err)
	}
	clock.Advance(time.Hour)
	reaped, err = store.Reap(ctx)
	if err != nil {
		t.Fatalf("reap waiting run: %v", err)
	}
	if len(reaped) != 0 {
		t.Errorf("reap waiting run: reaped %d runs, want 0", len(reaped))
	}
	_, err = store.Lease(ctx, tenant, paused.ID, run.LeaseRequest{Owner: "worker-b", TTL: time.Minute})
	if !errors.Is(err, run.ErrInvalidTransition) {
		t.Errorf("lease paused run: err = %v, want ErrInvalidTransition", err)
	}
	_, err = store.Resume(ctx, tenant, paused.ID, run.ResumeRequest{})
	if err != nil {
		t.Fatalf("resume paused run: %v", err)
	}
	reclaimed, err := store.Lease(ctx, tenant, paused.ID, run.LeaseRequest{Owner: "worker-b", TTL: time.Minute})
	if err != nil {
		t.Fatalf("lease resumed run: %v", err)
	}
	if reclaimed.Attempts != 2 {
		t.Errorf("lease resumed run: Attempts = %d, want 2", reclaimed.Attempts)
	}
}

func TestRestartResume(t *testing.T) {
	store, clock := newTestStore(t)
	ctx := context.Background()
	created := mustCreate(t, store, run.CreateRequest{MaxAttempts: 3})

	if _, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-a", TTL: 10 * time.Second}); err != nil {
		t.Fatalf("lease before restart: %v", err)
	}
	if _, err := store.AppendEvent(ctx, tenant, &run.RunEvent{
		RunID:   created.ID,
		Type:    "step",
		Payload: json.RawMessage(`{"step":"before-restart"}`),
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}
	revisions := map[string]string{"docs/spec.md": "rev-1"}
	checkpoint, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{
		RunID:             created.ID,
		SnapshotID:        "snap-1",
		State:             json.RawMessage(`{"step":1}`),
		ArtifactRevisions: revisions,
	})
	if err != nil {
		t.Fatalf("save checkpoint: %v", err)
	}

	// Worker death is represented by an expired lease; real process restart
	// recovery belongs to the durable store implemented in AR-02.
	clock.Advance(11 * time.Second)
	reaped, err := store.Reap(ctx)
	if err != nil {
		t.Fatalf("reap after worker death: %v", err)
	}
	if len(reaped) != 1 || reaped[0].Status != run.StatusQueued {
		t.Fatalf("reap after worker death: %v", reaped)
	}

	_, err = store.Resume(ctx, tenant, created.ID, run.ResumeRequest{CheckpointID: "ckpt_missing"})
	if !errors.Is(err, run.ErrSnapshotChanged) {
		t.Errorf("resume with wrong checkpoint: err = %v, want ErrSnapshotChanged", err)
	}
	afterFailure, err := store.Get(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("get after failed resume: %v", err)
	}
	if afterFailure.Attempts != 1 {
		t.Errorf("failed resume changed Attempts to %d, want 1", afterFailure.Attempts)
	}
	if afterFailure.CheckpointID != checkpoint.ID {
		t.Errorf("failed resume changed CheckpointID to %q, want %q", afterFailure.CheckpointID, checkpoint.ID)
	}

	_, err = store.Resume(ctx, tenant, created.ID, run.ResumeRequest{
		CheckpointID:      checkpoint.ID,
		ArtifactRevisions: map[string]string{"docs/spec.md": "rev-2"},
	})
	if !errors.Is(err, run.ErrSnapshotChanged) {
		t.Errorf("resume with changed work: err = %v, want ErrSnapshotChanged", err)
	}

	resumed, err := store.Resume(ctx, tenant, created.ID, run.ResumeRequest{
		CheckpointID:      checkpoint.ID,
		ArtifactRevisions: revisions,
	})
	if err != nil {
		t.Fatalf("resume unchanged work: %v", err)
	}
	if resumed.Status != run.StatusQueued {
		t.Errorf("resume: Status = %q, want queued", resumed.Status)
	}

	reclaimed, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-b", TTL: 10 * time.Second})
	if err != nil {
		t.Fatalf("lease after restart: %v", err)
	}
	if reclaimed.Attempts != 2 {
		t.Errorf("lease after restart: Attempts = %d, want 2", reclaimed.Attempts)
	}
	if reclaimed.CreatedAt != created.CreatedAt {
		t.Errorf("lease after restart: CreatedAt changed to %v", reclaimed.CreatedAt)
	}
	_, err = store.Resume(ctx, tenant, created.ID, run.ResumeRequest{CheckpointID: checkpoint.ID})
	if !errors.Is(err, run.ErrLeaseHeld) {
		t.Errorf("resume while leased: err = %v, want ErrLeaseHeld", err)
	}

	clock.Advance(11 * time.Second)
	reaped, err = store.Reap(ctx)
	if err != nil {
		t.Fatalf("reap second worker: %v", err)
	}
	if len(reaped) != 1 || reaped[0].Status != run.StatusQueued {
		t.Fatalf("reap second worker: %v", reaped)
	}

	rebased, err := store.Resume(ctx, tenant, created.ID, run.ResumeRequest{
		CheckpointID:      "ckpt_missing",
		ArtifactRevisions: map[string]string{"docs/spec.md": "rev-9"},
		Rebase:            true,
	})
	if err != nil {
		t.Fatalf("resume with rebase: %v", err)
	}
	if rebased.Status != run.StatusQueued {
		t.Errorf("resume with rebase: Status = %q, want queued", rebased.Status)
	}

	latest, err := store.LatestCheckpoint(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("latest checkpoint after resume: %v", err)
	}
	if latest.ID != checkpoint.ID {
		t.Errorf("latest checkpoint = %q, want %q", latest.ID, checkpoint.ID)
	}
	if !maps.Equal(latest.ArtifactRevisions, revisions) {
		t.Errorf("latest checkpoint revisions = %v, want %v", latest.ArtifactRevisions, revisions)
	}
	events, err := store.Events(ctx, tenant, created.ID, 0)
	if err != nil {
		t.Fatalf("events after resume: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("events after resume: got %d, want 1", len(events))
	}

	_, err = store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-c", TTL: 10 * time.Second})
	if err != nil {
		t.Fatalf("lease third attempt: %v", err)
	}
	clock.Advance(11 * time.Second)
	reaped, err = store.Reap(ctx)
	if err != nil {
		t.Fatalf("reap third attempt: %v", err)
	}
	if len(reaped) != 1 || reaped[0].Status != run.StatusExpired {
		t.Fatalf("reap third attempt: %v", reaped)
	}
	if _, err := store.Resume(ctx, tenant, created.ID, run.ResumeRequest{}); !errors.Is(err, run.ErrRunTerminal) {
		t.Errorf("resume expired run: err = %v, want ErrRunTerminal", err)
	}
}

func TestResumeAttemptsExhausted(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	created := mustCreate(t, store, run.CreateRequest{MaxAttempts: 1})

	if _, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute}); err != nil {
		t.Fatalf("lease: %v", err)
	}
	if _, err := store.Transition(ctx, tenant, created.ID, run.StatusWaiting); err != nil {
		t.Fatalf("pause: %v", err)
	}

	if _, err := store.Resume(ctx, tenant, created.ID, run.ResumeRequest{}); !errors.Is(err, run.ErrAttemptsExhausted) {
		t.Errorf("resume exhausted run: err = %v, want ErrAttemptsExhausted", err)
	}
	got, err := store.Get(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("get after exhausted resume: %v", err)
	}
	if got.Status != run.StatusExpired {
		t.Errorf("resume exhausted run: Status = %q, want expired", got.Status)
	}
	if got.LeaseOwner != "" || !got.LeaseUntil.IsZero() {
		t.Errorf("resume exhausted run kept lease: owner=%q until=%v", got.LeaseOwner, got.LeaseUntil)
	}
	if _, err := store.Resume(ctx, tenant, created.ID, run.ResumeRequest{}); !errors.Is(err, run.ErrRunTerminal) {
		t.Errorf("second resume exhausted run: err = %v, want ErrRunTerminal", err)
	}
}

func TestValidation(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	if _, err := store.Create(ctx, &run.CreateRequest{}); !errors.Is(err, run.ErrInvalidRequest) {
		t.Errorf("create without tenant: err = %v, want ErrInvalidRequest", err)
	}
	if _, err := store.Create(ctx, &run.CreateRequest{
		TenantID: tenant,
		Input:    json.RawMessage(`{"broken":`),
	}); !errors.Is(err, run.ErrInvalidRequest) {
		t.Errorf("create with invalid input: err = %v, want ErrInvalidRequest", err)
	}

	created := mustCreate(t, store, run.CreateRequest{})
	if _, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{}); !errors.Is(err, run.ErrInvalidLease) {
		t.Errorf("lease without owner: err = %v, want ErrInvalidLease", err)
	}
	if _, err := store.Lease(ctx, tenant, created.ID, run.LeaseRequest{Owner: "worker-a"}); !errors.Is(err, run.ErrInvalidLease) {
		t.Errorf("lease without ttl: err = %v, want ErrInvalidLease", err)
	}
	if _, err := store.Events(ctx, tenant, created.ID, -1); !errors.Is(err, run.ErrInvalidRequest) {
		t.Errorf("events with negative cursor: err = %v, want ErrInvalidRequest", err)
	}
	if _, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{RunID: created.ID, Sequence: -1}); !errors.Is(err, run.ErrInvalidCheckpoint) {
		t.Errorf("checkpoint with negative sequence: err = %v, want ErrInvalidCheckpoint", err)
	}
}

func TestListCheckpoints(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	created := mustCreate(t, store, run.CreateRequest{MaxAttempts: 1})

	checkpoints, err := store.ListCheckpoints(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("list empty checkpoints: %v", err)
	}
	if len(checkpoints) != 0 {
		t.Fatalf("empty checkpoints = %d, want 0", len(checkpoints))
	}

	first, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{
		RunID:      created.ID,
		SnapshotID: "snap-1",
		State:      json.RawMessage(`{"step":1}`),
	})
	if err != nil {
		t.Fatalf("save first checkpoint: %v", err)
	}
	second, err := store.SaveCheckpoint(ctx, tenant, &run.Checkpoint{
		RunID:      created.ID,
		SnapshotID: "snap-2",
		State:      json.RawMessage(`{"step":2}`),
	})
	if err != nil {
		t.Fatalf("save second checkpoint: %v", err)
	}

	checkpoints, err = store.ListCheckpoints(ctx, tenant, created.ID)
	if err != nil {
		t.Fatalf("list checkpoints: %v", err)
	}
	if len(checkpoints) != 2 {
		t.Fatalf("checkpoints = %d, want 2", len(checkpoints))
	}
	if checkpoints[0].ID != first.ID || checkpoints[1].ID != second.ID {
		t.Errorf("checkpoint order = [%q %q], want [%q %q]",
			checkpoints[0].ID, checkpoints[1].ID, first.ID, second.ID)
	}

	if _, err := store.ListCheckpoints(ctx, "other-tenant", created.ID); !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("cross-tenant list: err = %v, want ErrRunNotFound", err)
	}
	if _, err := store.ListCheckpoints(ctx, tenant, "missing"); !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("missing run list: err = %v, want ErrRunNotFound", err)
	}
}
