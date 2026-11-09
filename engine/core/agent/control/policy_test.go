package control_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/engine/core/agent/control"
)

func TestPolicyDenialIsExplicitAndHasNoSideEffects(t *testing.T) {
	var mu sync.Mutex
	var requests []control.AuthorizationRequest
	deny := map[control.Action]bool{
		control.ActionListRuns:        true,
		control.ActionStartRun:        true,
		control.ActionFollowUpRun:     true,
		control.ActionCancelRun:       true,
		control.ActionScheduleRoutine: true,
	}
	h := newHarness(t, control.WithAuthorizer(control.AuthorizerFunc(func(_ context.Context, req *control.AuthorizationRequest) error {
		mu.Lock()
		requests = append(requests, *req)
		mu.Unlock()
		if deny[req.Action] {
			return errors.New("blocked by test policy")
		}
		return nil
	})))

	if err := callErr(t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "agent"}); !errors.Is(err, control.ErrPolicyDenied) {
		t.Fatalf("start error = %v, want ErrPolicyDenied", err)
	}
	if err := callErr(t, h.service, tenantA, control.ToolListRuns, control.ListRunsInput{}); !errors.Is(err, control.ErrPolicyDenied) {
		t.Fatalf("list error = %v, want ErrPolicyDenied", err)
	}

	parent, err := h.store.Create(context.Background(), &run.CreateRequest{
		TenantID: tenantA,
		Kind:     "agent",
		WorkID:   "work-policy",
	})
	if err != nil {
		t.Fatalf("seed parent: %v", err)
	}
	if followErr := callErr(t, h.service, tenantA, control.ToolFollowUpRun, control.FollowUpInput{
		RunID:       parent.Run.ID,
		Instruction: "continue",
	}); !errors.Is(followErr, control.ErrPolicyDenied) {
		t.Fatalf("follow-up error = %v, want ErrPolicyDenied", followErr)
	}
	if cancelErr := callErr(t, h.service, tenantA, control.ToolCancelRun, control.CancelRunInput{RunID: parent.Run.ID}); !errors.Is(cancelErr, control.ErrPolicyDenied) {
		t.Fatalf("cancel error = %v, want ErrPolicyDenied", cancelErr)
	}
	if scheduleErr := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, control.ScheduleRoutineInput{
		Name: "daily",
		Kind: "agent",
		Schedule: control.RoutineSchedule{
			Kind:      control.ScheduleDaily,
			TimeOfDay: "09:00",
		},
	}); !errors.Is(scheduleErr, control.ErrPolicyDenied) {
		t.Fatalf("schedule error = %v, want ErrPolicyDenied", scheduleErr)
	}

	// Only the seeded parent exists; the denied start/follow-up created nothing.
	runs, err := h.store.List(context.Background(), &run.ListOptions{TenantID: tenantA})
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	if len(runs) != 1 {
		t.Fatalf("runs after denials = %d, want 1", len(runs))
	}
	storedParent, err := h.store.Get(context.Background(), tenantA, parent.Run.ID)
	if err != nil {
		t.Fatalf("get parent: %v", err)
	}
	if storedParent.Status != run.StatusQueued {
		t.Fatalf("denied cancel changed status to %q", storedParent.Status)
	}
	routines, err := h.routines.ListRoutines(context.Background(), control.ListRoutinesRequest{TenantID: tenantA})
	if err != nil {
		t.Fatalf("list routines: %v", err)
	}
	if len(routines) != 0 {
		t.Fatalf("denied schedule created %d routines", len(routines))
	}

	mu.Lock()
	captured := append([]control.AuthorizationRequest(nil), requests...)
	mu.Unlock()
	if len(captured) != 5 {
		t.Fatalf("authorizer calls = %d, want 5", len(captured))
	}
	for _, req := range captured {
		if req.TenantID != tenantA {
			t.Fatalf("authorization tenant = %q, want %q", req.TenantID, tenantA)
		}
		switch req.Action {
		case control.ActionStartRun, control.ActionFollowUpRun, control.ActionCancelRun, control.ActionScheduleRoutine:
			if !req.Mutating {
				t.Fatalf("%s should be marked mutating", req.Action)
			}
		}
	}

	deniedCount := 0
	for _, event := range h.audits.snapshot() {
		if event.Outcome == control.AuditDenied {
			deniedCount++
			if event.Action == control.ActionStartRun && event.TenantID != tenantA {
				t.Fatalf("denied audit tenant = %q", event.TenantID)
			}
		}
	}
	if deniedCount != 5 {
		t.Fatalf("denied audit events = %d, want 5", deniedCount)
	}
}

func TestMutatingToolsFailClosedWithoutHooks(t *testing.T) {
	store := run.NewMemoryStore()
	allow := control.AuthorizerFunc(func(context.Context, *control.AuthorizationRequest) error { return nil })
	audit := control.AuditorFunc(func(context.Context, *control.AuditEvent) error { return nil })

	t.Run("no policy", func(t *testing.T) {
		svc := control.NewService(store, control.WithAuditor(audit))
		if err := callErr(t, svc, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "agent"}); !errors.Is(err, control.ErrPolicyRequired) {
			t.Fatalf("error = %v, want ErrPolicyRequired", err)
		}
		assertRunCount(t, store, 0)
	})

	t.Run("no audit", func(t *testing.T) {
		svc := control.NewService(store, control.WithAuthorizer(allow))
		if err := callErr(t, svc, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "agent"}); !errors.Is(err, control.ErrAuditRequired) {
			t.Fatalf("error = %v, want ErrAuditRequired", err)
		}
		assertRunCount(t, store, 0)
	})

	t.Run("read-only still works without hooks", func(t *testing.T) {
		svc := control.NewService(store)
		result := callOK[control.ListRunsResult](t, svc, tenantA, control.ToolListRuns, control.ListRunsInput{})
		if len(result.Runs) != 0 {
			t.Fatalf("runs = %d, want 0", len(result.Runs))
		}
	})
}

func TestAuditRecordsLifecycleWithoutPayloads(t *testing.T) {
	now := time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)
	h := newHarness(t, control.WithClock(fixedClock(now)))

	start := callOK[*control.StartRunResult](t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
		Kind:  "agent",
		Input: json.RawMessage(`{"secret":"do-not-leak"}`),
	})
	events := h.audits.snapshot()
	if len(events) != 2 {
		t.Fatalf("audit events = %d, want attempt + succeeded", len(events))
	}
	if events[0].Outcome != control.AuditAttempt || events[0].Action != control.ActionStartRun {
		t.Fatalf("first event = %+v", events[0])
	}
	if events[1].Outcome != control.AuditSucceeded {
		t.Fatalf("second event = %+v", events[1])
	}
	if events[1].RunID != start.Run.ID {
		t.Fatalf("succeeded run id = %q, want %q", events[1].RunID, start.Run.ID)
	}
	for _, event := range events {
		if !event.At.Equal(now) {
			t.Fatalf("event time = %s, want %s", event.At, now)
		}
		if event.TenantID != tenantA || !event.Mutating || event.Resource != "agent" {
			t.Fatalf("event = %+v", event)
		}
	}
	rendered := fmt.Sprintf("%+v", events)
	if strings.Contains(rendered, "do-not-leak") {
		t.Fatalf("audit event leaked payload: %s", rendered)
	}
}

func TestAuditFailureAbortsMutation(t *testing.T) {
	h := newHarness(t)
	h.audits.setError(errors.New("audit store unavailable"))

	err := callErr(t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "agent"})
	if !errors.Is(err, control.ErrAuditFailed) {
		t.Fatalf("error = %v, want ErrAuditFailed", err)
	}
	assertRunCount(t, h.store, 0)

	if err := callErr(t, h.service, tenantA, control.ToolListRuns, control.ListRunsInput{}); !errors.Is(err, control.ErrAuditFailed) {
		t.Fatalf("read audit error = %v, want ErrAuditFailed", err)
	}
}

func assertRunCount(t *testing.T, store *run.MemoryStore, want int) {
	t.Helper()
	runs, err := store.List(context.Background(), &run.ListOptions{TenantID: tenantA})
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	if len(runs) != want {
		t.Fatalf("run count = %d, want %d", len(runs), want)
	}
}
