package runs_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/behavior/goal"
)

func seedGoal(t *testing.T, engine *goal.Engine, tenantID, runID string) *goal.Goal {
	t.Helper()
	item, err := engine.Start(context.Background(), &goal.StartRequest{
		TenantID: tenantID,
		RunID:    runID,
		Objective: goal.Objective{
			Statement:  "ship the runtime wiring",
			Acceptance: []string{"goal endpoints answer"},
		},
		Budget: goal.Budget{MaxTokens: 1000, MaxContinuations: 2},
		Policy: goal.Policy{MaxBlocked: 2},
	})
	if err != nil {
		t.Fatalf("seed goal: %v", err)
	}
	return item
}

func TestGoalLifecycle(t *testing.T) {
	engine := goal.NewEngine()
	e := newTestEnvWithHandler(t, runs.HandlerConfig{Goals: engine})
	seeded := seedGoal(t, engine, tenantA, "run-goal-1")

	rec := e.do(t, tenantA, http.MethodGet, "/v1/goals/run-goal-1", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get goal: status %d body %s", rec.Code, rec.Body.String())
	}
	got := decodeGoal(t, rec)
	if got.ID != seeded.ID || got.RunID != "run-goal-1" || got.TenantID != tenantA {
		t.Errorf("get goal = %+v", got)
	}
	if got.Status != goal.StatusActive {
		t.Errorf("goal status = %q, want active", got.Status)
	}

	rec = e.do(t, tenantA, http.MethodPost, "/v1/goals/run-goal-1/pause", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("pause goal: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeGoal(t, rec); got.Status != goal.StatusPaused {
		t.Errorf("paused status = %q, want paused", got.Status)
	}

	// Pausing again is idempotent.
	rec = e.do(t, tenantA, http.MethodPost, "/v1/goals/run-goal-1/pause", map[string]any{}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("repeat pause: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeGoal(t, rec); got.Status != goal.StatusPaused {
		t.Errorf("repeat pause status = %q, want paused", got.Status)
	}

	rec = e.do(t, tenantA, http.MethodPost, "/v1/goals/run-goal-1/resume", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("resume goal: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeGoal(t, rec); got.Status != goal.StatusActive {
		t.Errorf("resumed status = %q, want active", got.Status)
	}

	// Resuming an active goal is idempotent.
	rec = e.do(t, tenantA, http.MethodPost, "/v1/goals/run-goal-1/resume", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("repeat resume: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeGoal(t, rec); got.Status != goal.StatusActive {
		t.Errorf("repeat resume status = %q, want active", got.Status)
	}
}

func TestGoalTenantIsolationAndNotFound(t *testing.T) {
	engine := goal.NewEngine()
	e := newTestEnvWithHandler(t, runs.HandlerConfig{Goals: engine})
	seedGoal(t, engine, tenantA, "run-private")

	rec := e.do(t, tenantB, http.MethodGet, "/v1/goals/run-private", nil, nil)
	wantError(t, rec, http.StatusNotFound, "GOAL_NOT_FOUND")

	rec = e.do(t, tenantB, http.MethodPost, "/v1/goals/run-private/pause", nil, nil)
	wantError(t, rec, http.StatusNotFound, "GOAL_NOT_FOUND")

	rec = e.do(t, tenantB, http.MethodPost, "/v1/goals/run-private/resume", nil, nil)
	wantError(t, rec, http.StatusNotFound, "GOAL_NOT_FOUND")

	rec = e.do(t, tenantA, http.MethodGet, "/v1/goals/run-missing", nil, nil)
	wantError(t, rec, http.StatusNotFound, "GOAL_NOT_FOUND")

	rec = e.do(t, "-", http.MethodGet, "/v1/goals/run-private", nil, nil)
	wantError(t, rec, http.StatusUnauthorized, "ORGANIZATION_REQUIRED")

	// The owner is unaffected by a rejected cross-tenant read.
	rec = e.do(t, tenantA, http.MethodGet, "/v1/goals/run-private", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner get: status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestGoalTerminalConflict(t *testing.T) {
	engine := goal.NewEngine()
	e := newTestEnvWithHandler(t, runs.HandlerConfig{Goals: engine})
	seedGoal(t, engine, tenantA, "run-terminal")
	if _, err := engine.Stop(context.Background(), tenantA, "run-terminal"); err != nil {
		t.Fatalf("stop goal: %v", err)
	}

	rec := e.do(t, tenantA, http.MethodGet, "/v1/goals/run-terminal", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get terminal goal: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeGoal(t, rec); got.Status != goal.StatusStopped {
		t.Errorf("terminal status = %q, want stopped", got.Status)
	}

	rec = e.do(t, tenantA, http.MethodPost, "/v1/goals/run-terminal/pause", nil, nil)
	wantError(t, rec, http.StatusConflict, "GOAL_TERMINAL")

	rec = e.do(t, tenantA, http.MethodPost, "/v1/goals/run-terminal/resume", nil, nil)
	wantError(t, rec, http.StatusConflict, "GOAL_TERMINAL")
}

func TestGoalDisabledAndErrors(t *testing.T) {
	t.Run("unconfigured", func(t *testing.T) {
		e := newTestEnv(t)
		rec := e.do(t, tenantA, http.MethodGet, "/v1/goals/run-1", nil, nil)
		wantError(t, rec, http.StatusServiceUnavailable, "GOALS_DISABLED")

		rec = e.do(t, tenantA, http.MethodPost, "/v1/goals/run-1/pause", nil, nil)
		wantError(t, rec, http.StatusServiceUnavailable, "GOALS_DISABLED")

		rec = e.do(t, tenantA, http.MethodPost, "/v1/goals/run-1/resume", nil, nil)
		wantError(t, rec, http.StatusServiceUnavailable, "GOALS_DISABLED")
	})

	t.Run("invalid json", func(t *testing.T) {
		engine := goal.NewEngine()
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Goals: engine})
		seedGoal(t, engine, tenantA, "run-json")
		rec := e.do(t, tenantA, http.MethodPost, "/v1/goals/run-json/pause", `{`, nil)
		wantError(t, rec, http.StatusBadRequest, "INVALID_JSON")
	})

	t.Run("unknown path", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Goals: goal.NewEngine()})
		rec := e.do(t, tenantA, http.MethodGet, "/v1/goals/run-1/unknown", nil, nil)
		wantError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("unsupported method", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Goals: goal.NewEngine()})
		rec := e.do(t, tenantA, http.MethodPost, "/v1/goals/run-1", nil, nil)
		wantError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
	})
}
