package runs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/behavior/run"
)

func TestRunnerLifecycleCreatesCheckpoint(t *testing.T) {
	runner := newFakeRunner(true)
	runner.result = runs.Result{
		State:      json.RawMessage(`{"step":1}`),
		SnapshotID: "snap-1",
		CostCents:  7,
	}
	e := newTestEnv(t, runs.WithRunner(runner), runs.WithLeaseTTL(time.Minute))

	created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})

	var claimed run.Run
	select {
	case claimed = <-runner.started:
	case <-time.After(2 * time.Second):
		t.Fatal("runner did not start")
	}
	if claimed.ID != created.ID {
		t.Errorf("runner claimed %q, want %q", claimed.ID, created.ID)
	}
	if claimed.Status != run.StatusRunning {
		t.Errorf("runner status = %q, want running", claimed.Status)
	}
	waitForStatus(t, e, tenantA, created.ID, run.StatusRunning)

	close(runner.release)
	waitForStatus(t, e, tenantA, created.ID, run.StatusDone)
	waitFor(t, 2*time.Second, func() bool {
		return hasEventType(eventTypes(t, e, tenantA, created.ID), "run.completed")
	})

	events := eventTypes(t, e, tenantA, created.ID)
	for _, want := range []string{"run.created", "run.started", "run.delta", "run.checkpoint", "run.completed"} {
		if !hasEventType(events, want) {
			t.Errorf("missing event %q in %v", want, events)
		}
	}

	rec := e.do(t, tenantA, http.MethodGet, "/v1/runs/"+created.ID+"/checkpoints", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("checkpoints: status %d body %s", rec.Code, rec.Body.String())
	}
	var checkpoints []run.Checkpoint
	if err := json.Unmarshal(rec.Body.Bytes(), &checkpoints); err != nil {
		t.Fatalf("decode checkpoints: %v", err)
	}
	if len(checkpoints) != 1 {
		t.Fatalf("checkpoints = %d, want 1", len(checkpoints))
	}
	if checkpoints[0].SnapshotID != "snap-1" {
		t.Errorf("snapshot id = %q, want snap-1", checkpoints[0].SnapshotID)
	}
	if string(checkpoints[0].State) != `{"step":1}` {
		t.Errorf("checkpoint state = %s", checkpoints[0].State)
	}
}

func TestCancelStopsInFlightRunner(t *testing.T) {
	runner := newFakeRunner(true)
	e := newTestEnv(t, runs.WithRunner(runner), runs.WithLeaseTTL(time.Minute))

	created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})
	select {
	case <-runner.started:
	case <-time.After(2 * time.Second):
		t.Fatal("runner did not start")
	}

	rec := e.do(t, tenantA, http.MethodPost, "/v1/runs/"+created.ID+"/cancel", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeRun(t, rec); got.Status != run.StatusCanceled {
		t.Errorf("cancel status = %q, want canceled", got.Status)
	}

	select {
	case <-runner.done:
	case <-time.After(2 * time.Second):
		t.Fatal("runner did not observe cancellation")
	}

	item := waitForStatus(t, e, tenantA, created.ID, run.StatusCanceled)
	if item.Status != run.StatusCanceled {
		t.Errorf("run status = %q, want canceled", item.Status)
	}
	events := eventTypes(t, e, tenantA, created.ID)
	if hasEventType(events, "run.completed") {
		t.Errorf("canceled run emitted run.completed: %v", events)
	}
	if !hasEventType(events, "run.canceled") {
		t.Errorf("canceled run missing run.canceled: %v", events)
	}
}

func TestCreateWithoutRunnerStaysQueued(t *testing.T) {
	e := newTestEnv(t)
	created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})

	item, err := e.store.Get(context.Background(), tenantA, created.ID)
	if err != nil {
		t.Fatalf("get run: %v", err)
	}
	if item.Status != run.StatusQueued {
		t.Errorf("status = %q, want queued", item.Status)
	}
	if events := eventTypes(t, e, tenantA, created.ID); len(events) != 1 || events[0] != "run.created" {
		t.Errorf("events = %v, want [run.created]", events)
	}
}
