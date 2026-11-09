package control_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/engine/core/agent/control"
)

func TestTenantScopingAcrossTools(t *testing.T) {
	h := newHarness(t)

	runA := callOK[*control.StartRunResult](t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{
		Kind:   "agent",
		WorkID: "work-a",
	})
	runB := callOK[*control.StartRunResult](t, h.service, tenantB, control.ToolStartRun, control.StartRunInput{
		Kind:   "agent",
		WorkID: "work-b",
	})

	listA := callOK[control.ListRunsResult](t, h.service, tenantA, control.ToolListRuns, control.ListRunsInput{})
	if len(listA.Runs) != 1 || listA.Runs[0].ID != runA.Run.ID {
		t.Fatalf("tenant A runs = %+v", listA.Runs)
	}
	listB := callOK[control.ListRunsResult](t, h.service, tenantB, control.ToolListRuns, control.ListRunsInput{})
	if len(listB.Runs) != 1 || listB.Runs[0].ID != runB.Run.ID {
		t.Fatalf("tenant B runs = %+v", listB.Runs)
	}

	if err := callErr(t, h.service, tenantB, control.ToolCancelRun, control.CancelRunInput{RunID: runA.Run.ID}); !errors.Is(err, run.ErrRunNotFound) {
		t.Fatalf("cross-tenant cancel error = %v, want ErrRunNotFound", err)
	}
	if err := callErr(t, h.service, tenantB, control.ToolFollowUpRun, control.FollowUpInput{
		RunID:       runA.Run.ID,
		Instruction: "hijack",
	}); !errors.Is(err, run.ErrRunNotFound) {
		t.Fatalf("cross-tenant follow-up error = %v, want ErrRunNotFound", err)
	}

	before := h.usage.callCount()
	if err := callErr(t, h.service, tenantB, control.ToolInspectUsage, control.InspectUsageInput{RunID: runA.Run.ID}); !errors.Is(err, run.ErrRunNotFound) {
		t.Fatalf("cross-tenant usage error = %v, want ErrRunNotFound", err)
	}
	if h.usage.callCount() != before {
		t.Fatal("usage reader was called for a cross-tenant run")
	}

	usageA := callOK[control.Usage](t, h.service, tenantA, control.ToolInspectUsage, control.InspectUsageInput{RunID: runA.Run.ID})
	if usageA.RunID != runA.Run.ID || usageA.TotalTokens != 1200 {
		t.Fatalf("usage = %+v", usageA)
	}
	tool, ok := h.service.Tool(control.ToolInspectUsage)
	if !ok {
		t.Fatal("inspect_usage tool missing")
	}
	encoded, err := tool.Execute(ctxFor(tenantA), jsonInput(t, control.InspectUsageInput{RunID: runA.Run.ID}))
	if err != nil {
		t.Fatalf("execute inspect_usage: %v", err)
	}
	if strings.Contains(string(encoded.Output), tenantA) {
		t.Fatalf("tool output leaked tenant id: %s", encoded.Output)
	}

	routineA := callOK[*control.ScheduleRoutineResult](t, h.service, tenantA, control.ToolScheduleRoutine, control.ScheduleRoutineInput{
		Name: "a-daily",
		Kind: "agent",
		Schedule: control.RoutineSchedule{
			Kind:      control.ScheduleDaily,
			TimeOfDay: "09:00",
		},
	})
	callOK[*control.ScheduleRoutineResult](t, h.service, tenantB, control.ToolScheduleRoutine, control.ScheduleRoutineInput{
		Name: "b-daily",
		Kind: "agent",
		Schedule: control.RoutineSchedule{
			Kind:      control.ScheduleDaily,
			TimeOfDay: "10:00",
		},
	})
	routinesA := callOK[control.ListRoutinesResult](t, h.service, tenantA, control.ToolListRoutines, control.ListRoutinesInput{})
	if len(routinesA.Routines) != 1 || routinesA.Routines[0].ID != routineA.Routine.ID {
		t.Fatalf("tenant A routines = %+v", routinesA.Routines)
	}
	routinesB := callOK[control.ListRoutinesResult](t, h.service, tenantB, control.ToolListRoutines, control.ListRoutinesInput{})
	if len(routinesB.Routines) != 1 || routinesB.Routines[0].Name != "b-daily" {
		t.Fatalf("tenant B routines = %+v", routinesB.Routines)
	}

	knowledgeA := callOK[control.ReadProjectKnowledgeResult](t, h.service, tenantA, control.ToolReadProjectKnowledge, control.ReadProjectKnowledgeInput{
		ProjectID: "project-a",
	})
	if len(knowledgeA.Entries) != 1 || knowledgeA.Entries[0].ID != "kn-a" {
		t.Fatalf("tenant A knowledge = %+v", knowledgeA.Entries)
	}
	knowledgeB := callOK[control.ReadProjectKnowledgeResult](t, h.service, tenantB, control.ToolReadProjectKnowledge, control.ReadProjectKnowledgeInput{
		ProjectID: "project-b",
	})
	if len(knowledgeB.Entries) != 1 || knowledgeB.Entries[0].ID != "kn-b" {
		t.Fatalf("tenant B knowledge = %+v", knowledgeB.Entries)
	}
	lastKnowledge, ok := h.knowledge.lastCall()
	if !ok || lastKnowledge.tenantID != tenantB || lastKnowledge.query.ProjectID != "project-b" {
		t.Fatalf("knowledge reader call = %+v", lastKnowledge)
	}

	// Tenant is context-only. A model-supplied tenant field is rejected rather
	// than silently ignored.
	for name, input := range map[string]any{
		control.ToolListRuns:     map[string]any{"tenant_id": tenantB},
		control.ToolStartRun:     map[string]any{"kind": "agent", "tenant_id": tenantB},
		control.ToolInspectUsage: map[string]any{"tenant_id": tenantB},
		control.ToolScheduleRoutine: map[string]any{
			"name":      "leak",
			"kind":      "agent",
			"tenant_id": tenantB,
			"schedule":  map[string]any{"kind": "daily", "time_of_day": "09:00"},
		},
		control.ToolReadProjectKnowledge: map[string]any{
			"project_id": "project-a",
			"tenant_id":  tenantB,
		},
	} {
		if err := callErr(t, h.service, tenantA, name, input); !errors.Is(err, control.ErrInvalidInput) {
			t.Fatalf("%s tenant field error = %v, want ErrInvalidInput", name, err)
		}
	}

	if err := callErr(t, control.NewService(run.NewMemoryStore()), "", control.ToolListRuns, control.ListRunsInput{}); !errors.Is(err, control.ErrTenantRequired) {
		t.Fatalf("empty tenant error = %v, want ErrTenantRequired", err)
	}
}

func TestTenantMismatchResultsRejected(t *testing.T) {
	t.Run("usage", func(t *testing.T) {
		h := newHarness(t)
		h.usage.usage = control.Usage{TenantID: tenantB, TotalTokens: 1}
		if err := callErr(t, h.service, tenantA, control.ToolInspectUsage, control.InspectUsageInput{}); !errors.Is(err, control.ErrTenantMismatch) {
			t.Fatalf("usage tenant mismatch error = %v", err)
		}

		h.usage.usage = control.Usage{TenantID: tenantA, RunID: "run_other", TotalTokens: 1}
		start := callOK[*control.StartRunResult](t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "agent"})
		if err := callErr(t, h.service, tenantA, control.ToolInspectUsage, control.InspectUsageInput{RunID: start.Run.ID}); !errors.Is(err, control.ErrInvalidResult) {
			t.Fatalf("usage run mismatch error = %v", err)
		}
	})

	t.Run("knowledge", func(t *testing.T) {
		h := newHarness(t)
		h.knowledge.entries[tenantA] = []control.KnowledgeEntry{{
			TenantID:  tenantB,
			ID:        "leak",
			ProjectID: "project-a",
		}}
		if err := callErr(t, h.service, tenantA, control.ToolReadProjectKnowledge, control.ReadProjectKnowledgeInput{ProjectID: "project-a"}); !errors.Is(err, control.ErrTenantMismatch) {
			t.Fatalf("knowledge tenant mismatch error = %v", err)
		}

		h.knowledge.entries[tenantA] = []control.KnowledgeEntry{{
			TenantID:  tenantA,
			ID:        "wrong-project",
			ProjectID: "project-other",
		}}
		if err := callErr(t, h.service, tenantA, control.ToolReadProjectKnowledge, control.ReadProjectKnowledgeInput{ProjectID: "project-a"}); !errors.Is(err, control.ErrInvalidResult) {
			t.Fatalf("knowledge project mismatch error = %v", err)
		}
	})

	t.Run("routines", func(t *testing.T) {
		h := newHarness(t, control.WithRoutineScheduler(wrongTenantRoutines{}))
		schedule := control.ScheduleRoutineInput{
			Name: "leak",
			Kind: "agent",
			Schedule: control.RoutineSchedule{
				Kind:      control.ScheduleDaily,
				TimeOfDay: "09:00",
			},
		}
		if err := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, schedule); !errors.Is(err, control.ErrTenantMismatch) {
			t.Fatalf("routine tenant mismatch error = %v", err)
		}
		if err := callErr(t, h.service, tenantA, control.ToolListRoutines, control.ListRoutinesInput{}); !errors.Is(err, control.ErrTenantMismatch) {
			t.Fatalf("routine list tenant mismatch error = %v", err)
		}
	})
}

func TestUsageAndKnowledgeInputs(t *testing.T) {
	h := newHarness(t, control.WithMaxKnowledgeLimit(3))

	start := callOK[*control.StartRunResult](t, h.service, tenantA, control.ToolStartRun, control.StartRunInput{Kind: "agent"})
	usage := callOK[control.Usage](t, h.service, tenantA, control.ToolInspectUsage, control.InspectUsageInput{RunID: start.Run.ID})
	if usage.ContextTokens != 900 || usage.ContextLimit != 8000 || len(usage.Layers) != 2 {
		t.Fatalf("usage = %+v", usage)
	}
	if usage.Layers[0].Name != "history" || usage.Layers[1].Tokens != 300 {
		t.Fatalf("usage layers = %+v", usage.Layers)
	}

	knowledge := callOK[control.ReadProjectKnowledgeResult](t, h.service, tenantA, control.ToolReadProjectKnowledge, control.ReadProjectKnowledgeInput{
		ProjectID: "project-a",
		Query:     "alpha",
		Limit:     99,
	})
	if len(knowledge.Entries) != 1 || knowledge.Entries[0].Body != "alpha body" {
		t.Fatalf("knowledge = %+v", knowledge.Entries)
	}
	last, ok := h.knowledge.lastCall()
	if !ok {
		t.Fatal("knowledge reader was not called")
	}
	if last.query.Limit != 3 {
		t.Fatalf("knowledge limit = %d, want 3", last.query.Limit)
	}
	if last.query.Query != "alpha" {
		t.Fatalf("knowledge query = %q", last.query.Query)
	}

	if err := callErr(t, h.service, tenantA, control.ToolReadProjectKnowledge, control.ReadProjectKnowledgeInput{}); !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("missing project error = %v", err)
	}
	if err := callErr(t, h.service, tenantA, control.ToolInspectUsage, control.InspectUsageInput{RunID: "bad id"}); !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("invalid run id error = %v", err)
	}

	noUsage := control.NewService(nil)
	if err := callErr(t, noUsage, tenantA, control.ToolInspectUsage, control.InspectUsageInput{}); !errors.Is(err, control.ErrNotConfigured) {
		t.Fatalf("missing usage reader error = %v", err)
	}
	noKnowledge := control.NewService(nil)
	if err := callErr(t, noKnowledge, tenantA, control.ToolReadProjectKnowledge, control.ReadProjectKnowledgeInput{ProjectID: "project-a"}); !errors.Is(err, control.ErrNotConfigured) {
		t.Fatalf("missing knowledge reader error = %v", err)
	}
}

type wrongTenantRoutines struct{}

func (wrongTenantRoutines) Schedule(context.Context, *control.ScheduleRequest) (control.Routine, error) {
	return control.Routine{ID: "routine_leak", TenantID: tenantB, Name: "leak"}, nil
}

func (wrongTenantRoutines) ListRoutines(context.Context, control.ListRoutinesRequest) ([]control.Routine, error) {
	return []control.Routine{{ID: "routine_leak", TenantID: tenantB, Name: "leak"}}, nil
}
