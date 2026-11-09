package control_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/agent/control"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
)

func TestToolSurfaceAndRegistryCompatibility(t *testing.T) {
	h := newHarness(t)
	tools := h.service.Tools()

	want := []string{
		control.ToolListRuns,
		control.ToolStartRun,
		control.ToolFollowUpRun,
		control.ToolCancelRun,
		control.ToolScheduleRoutine,
		control.ToolListRoutines,
		control.ToolInspectUsage,
		control.ToolReadProjectKnowledge,
	}
	if len(tools) != len(want) {
		t.Fatalf("tool count = %d, want %d", len(tools), len(want))
	}
	for i, tool := range tools {
		if tool.Name() != want[i] {
			t.Fatalf("tool %d name = %q, want %q", i, tool.Name(), want[i])
		}
		if strings.TrimSpace(tool.Description()) == "" {
			t.Fatalf("tool %q has empty description", tool.Name())
		}
		schema := tool.Schema()
		if schema["type"] != "object" {
			t.Fatalf("tool %q schema type = %v", tool.Name(), schema["type"])
		}
		if schema["additionalProperties"] != false {
			t.Fatalf("tool %q accepts additional properties", tool.Name())
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			t.Fatalf("tool %q has no properties map", tool.Name())
		}
		if _, exposed := properties["tenant_id"]; exposed {
			t.Fatalf("tool %q exposes tenant_id", tool.Name())
		}
	}

	// control.Tool is assignable to gateway.Tool, so it plugs into the existing
	// agent registry without an adapter.
	registry := gateway.NewToolRegistry(slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, tool := range tools {
		registry.Register(tool)
	}
	if len(registry.List()) != len(want) {
		t.Fatalf("registry size = %d, want %d", len(registry.List()), len(want))
	}
	result, err := registry.Execute(ctxFor(tenantA), domain.ToolCall{
		Function: domain.FunctionCall{Name: control.ToolListRuns, Arguments: `{}`},
	})
	if err != nil {
		t.Fatalf("registry execute: %v", err)
	}
	if result.IsError {
		t.Fatalf("registry execute returned tool error: %s", result.Output)
	}

	for _, name := range []string{
		"delete_run", "delete", "approve", "sign", "file", "shell", "exec",
		"fetch_url", "http_request",
	} {
		if _, ok := h.service.Tool(name); ok {
			t.Fatalf("forbidden tool %q is exposed", name)
		}
		if _, err := h.service.Call(context.Background(), name, nil); !errors.Is(err, control.ErrUnknownTool) {
			t.Fatalf("%s: error = %v, want ErrUnknownTool", name, err)
		}
	}
}

func TestStartFollowUpCancelAndList(t *testing.T) {
	h := newHarness(t)

	start := callOK[*control.StartRunResult](t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
		Kind:           "agent",
		WorkID:         "work-1",
		Input:          json.RawMessage(`{"topic":"release"}`),
		IdempotencyKey: "start-1",
		MaxAttempts:    3,
	})
	if !start.Created {
		t.Fatal("first start should create a run")
	}
	if start.Run.Status != run.StatusQueued {
		t.Fatalf("status = %q, want queued", start.Run.Status)
	}
	stored, err := h.store.Get(context.Background(), tenantA, start.Run.ID)
	if err != nil {
		t.Fatalf("get stored run: %v", err)
	}
	if stored.TenantID != tenantA {
		t.Fatalf("stored tenant = %q, want %q", stored.TenantID, tenantA)
	}
	if stored.MaxAttempts != 3 {
		t.Fatalf("max attempts = %d, want 3", stored.MaxAttempts)
	}
	if string(stored.Input) != `{"topic":"release"}` {
		t.Fatalf("input = %s", stored.Input)
	}

	replay := callOK[*control.StartRunResult](t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
		Kind:           "agent",
		WorkID:         "work-1",
		Input:          json.RawMessage(`{"topic":"release"}`),
		IdempotencyKey: "start-1",
		MaxAttempts:    3,
	})
	if replay.Created || replay.Run.ID != start.Run.ID {
		t.Fatalf("idempotent replay = (%v, %q), want (false, %q)", replay.Created, replay.Run.ID, start.Run.ID)
	}

	listed := callOK[control.ListRunsResult](t, h.service, tenantA, control.ToolListRuns, control.ListRunsInput{
		Statuses: []run.RunStatus{run.StatusQueued},
	})
	if len(listed.Runs) != 1 || listed.Runs[0].ID != start.Run.ID {
		t.Fatalf("listed runs = %+v", listed.Runs)
	}

	follow := callOK[*control.FollowUpResult](t, h.service, tenantA, control.ToolFollowUpRun, control.FollowUpInput{
		RunID:       start.Run.ID,
		Instruction: "continue with the review",
		Payload:     json.RawMessage(`{"detail":"check tests"}`),
	})
	if follow.ParentRunID != start.Run.ID {
		t.Fatalf("parent = %q, want %q", follow.ParentRunID, start.Run.ID)
	}
	if follow.Run.ID == start.Run.ID {
		t.Fatal("follow-up reused the parent run")
	}
	if follow.Run.WorkID != "work-1" || follow.Run.Kind != "agent" {
		t.Fatalf("follow-up run = %+v", follow.Run)
	}
	followStored, err := h.store.Get(context.Background(), tenantA, follow.Run.ID)
	if err != nil {
		t.Fatalf("get follow-up: %v", err)
	}
	var envelope struct {
		ParentRunID string          `json:"parent_run_id"`
		Instruction string          `json:"instruction"`
		Payload     json.RawMessage `json:"payload"`
	}
	if unmarshalErr := json.Unmarshal(followStored.Input, &envelope); unmarshalErr != nil {
		t.Fatalf("decode follow-up input: %v", unmarshalErr)
	}
	if envelope.ParentRunID != start.Run.ID || envelope.Instruction != "continue with the review" {
		t.Fatalf("follow-up envelope = %+v", envelope)
	}

	canceled := callOK[*control.CancelRunResult](t, h.service, tenantA, control.ToolCancelRun, control.CancelRunInput{
		RunID:  start.Run.ID,
		Reason: "user asked",
	})
	if canceled.AlreadyCanceled {
		t.Fatal("first cancel should not be an idempotent repeat")
	}
	if canceled.Run.Status != run.StatusCanceled || canceled.Reason != "user asked" {
		t.Fatalf("cancel result = %+v", canceled)
	}
	stillThere, err := h.store.Get(context.Background(), tenantA, start.Run.ID)
	if err != nil {
		t.Fatalf("canceled run was deleted: %v", err)
	}
	if stillThere.Status != run.StatusCanceled {
		t.Fatalf("stored status = %q", stillThere.Status)
	}
	again := callOK[*control.CancelRunResult](t, h.service, tenantA, control.ToolCancelRun, control.CancelRunInput{
		RunID: start.Run.ID,
	})
	if !again.AlreadyCanceled {
		t.Fatal("second cancel should report AlreadyCanceled")
	}

	all := callOK[control.ListRunsResult](t, h.service, tenantA, control.ToolListRuns, control.ListRunsInput{})
	if len(all.Runs) != 2 {
		t.Fatalf("runs after cancel = %d, want 2 (parent preserved, follow-up present)", len(all.Runs))
	}

	startAudits := auditOutcomes(h.audits.snapshot(), control.ActionStartRun)
	if !containsOutcome(startAudits, control.AuditAttempt) || !containsOutcome(startAudits, control.AuditSucceeded) {
		t.Fatalf("start audit outcomes = %v", startAudits)
	}
	var cancelReason string
	for _, event := range h.audits.snapshot() {
		if event.Action == control.ActionCancelRun && event.Outcome == control.AuditSucceeded && event.Reason != "" {
			cancelReason = event.Reason
		}
	}
	if cancelReason != "user asked" {
		t.Fatalf("cancel audit reason = %q", cancelReason)
	}
}

func TestForbiddenOperations(t *testing.T) {
	h := newHarness(t, control.WithRunKinds(
		"agent", "approve", "sign", "file", "delete", "shell", "exec", "url",
	))

	reserved := []string{"approve", "sign", "file", "delete", "shell", "exec", "url"}
	for _, kind := range reserved {
		err := callErr(t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{Kind: kind})
		if !errors.Is(err, control.ErrReservedKind) {
			t.Fatalf("kind %q error = %v, want ErrReservedKind", kind, err)
		}
	}

	for name, payload := range map[string]string{
		"nested command": `{"tool":{"command":"rm -rf /"}}`,
		"url":            `{"target_url":"https://example.com"}`,
		"shell camel":    `{"shellCommand":"whoami"}`,
		"approval":       `{"action":"approve"}`,
		"signature":      `{"document":{"signature":"abc"}}`,
		"delete":         `{"delete_id":"run_1"}`,
	} {
		err := callErr(t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
			Kind:  "agent",
			Input: json.RawMessage(payload),
		})
		if !errors.Is(err, control.ErrForbiddenPayload) {
			t.Fatalf("%s: error = %v, want ErrForbiddenPayload", name, err)
		}
	}

	if err := callErr(t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "unknown"}); !errors.Is(err, control.ErrKindNotAllowed) {
		t.Fatalf("unknown kind error = %v, want ErrKindNotAllowed", err)
	}

	start := callOK[*control.StartRunResult](t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "agent"})
	if err := callErr(t, h.service, tenantA, control.ToolFollowUpRun, control.FollowUpInput{
		RunID:       start.Run.ID,
		Instruction: "continue",
		Payload:     json.RawMessage(`{"url":"https://example.com"}`),
	}); !errors.Is(err, control.ErrForbiddenPayload) {
		t.Fatalf("follow-up forbidden payload error = %v", err)
	}

	schedule := control.ScheduleRoutineInput{
		Name: "daily",
		Kind: "agent",
		Schedule: control.RoutineSchedule{
			Kind:      control.ScheduleDaily,
			TimeOfDay: "09:00",
		},
	}
	schedule.Input = json.RawMessage(`{"shell":"whoami"}`)
	if err := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, schedule); !errors.Is(err, control.ErrForbiddenPayload) {
		t.Fatalf("routine forbidden payload error = %v", err)
	}
	schedule.Input = nil
	schedule.Kind = "approve"
	if err := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, schedule); !errors.Is(err, control.ErrReservedKind) {
		t.Fatalf("routine reserved kind error = %v", err)
	}

	// Reserved kinds are not added to the advertised allow-list.
	noKinds := control.NewService(
		run.NewMemoryStore(),
		control.WithAuthorizer(control.AuthorizerFunc(func(context.Context, *control.AuthorizationRequest) error {
			return nil
		})),
		control.WithAuditor(control.AuditorFunc(func(context.Context, *control.AuditEvent) error {
			return nil
		})),
	)
	if err := callErr(t, noKinds, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "agent"}); !errors.Is(err, control.ErrKindNotAllowed) {
		t.Fatalf("no allow-list error = %v, want ErrKindNotAllowed", err)
	}
}

func TestInputLimitsAndStrictDecoding(t *testing.T) {
	h := newHarness(t, control.WithMaxInputBytes(128), control.WithMaxListLimit(2))

	unknown := callErr(t, h.service, tenantA, control.ToolStartRun, map[string]any{
		"kind":      "agent",
		"tenant_id": tenantB,
	})
	if !errors.Is(unknown, control.ErrInvalidInput) {
		t.Fatalf("unknown field error = %v, want ErrInvalidInput", unknown)
	}

	_, err := h.service.Call(ctxFor(tenantA), control.ToolStartRun, json.RawMessage(`{"kind":"agent"}{}`))
	if !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("trailing JSON error = %v, want ErrInvalidInput", err)
	}

	if err := callErr(t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
		Kind:  "agent",
		Input: json.RawMessage(`["not","an","object"]`),
	}); !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("array payload error = %v, want ErrInvalidInput", err)
	}

	large := control.StartRunInput{
		Kind:  "agent",
		Input: json.RawMessage(`{"blob":"` + strings.Repeat("x", 200) + `"}`),
	}
	if err := callErr(t, h.service, tenantA, control.ToolStartRun, large); !errors.Is(err, control.ErrLimitExceeded) {
		t.Fatalf("large payload error = %v, want ErrLimitExceeded", err)
	}

	if err := callErr(t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
		Kind:        "agent",
		MaxAttempts: 11,
	}); !errors.Is(err, control.ErrLimitExceeded) {
		t.Fatalf("max attempts error = %v, want ErrLimitExceeded", err)
	}
	if err := callErr(t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
		Kind:        "agent",
		MaxAttempts: -1,
	}); !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("negative max attempts error = %v, want ErrInvalidInput", err)
	}

	for i := 0; i < 3; i++ {
		callOK[*control.StartRunResult](t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
			Kind:   "agent",
			WorkID: "work-many",
		})
	}
	listed := callOK[control.ListRunsResult](t, h.service, tenantA, control.ToolListRuns, control.ListRunsInput{Limit: 99})
	if len(listed.Runs) != 2 {
		t.Fatalf("clamped list = %d, want 2", len(listed.Runs))
	}
	if err := callErr(t, h.service, tenantA, control.ToolListRuns, control.ListRunsInput{Limit: -1}); !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("negative limit error = %v, want ErrInvalidInput", err)
	}
}

func containsOutcome(outcomes []control.AuditOutcome, want control.AuditOutcome) bool {
	for _, outcome := range outcomes {
		if outcome == want {
			return true
		}
	}
	return false
}
