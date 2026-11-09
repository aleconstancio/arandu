package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/apps/agentd/service"
	"github.com/urupedev/arandu/v2/behavior/goal"
	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/behavior/usage"
	"github.com/urupedev/arandu/v2/engine/core/agent/control"
	"github.com/urupedev/arandu/v2/infra/auth"
	"github.com/urupedev/arandu/v2/infra/middleware/ratelimit"
	"github.com/urupedev/arandu/v2/infra/sse"
)

const testJWTSecret = "test-secret-32-chars-long-for-hmac!!"

func newRuntimeServer(t *testing.T, cfg Config) http.Handler {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if cfg.Port == "" {
		cfg.Port = "0"
	}
	if cfg.JWTSecret == nil {
		cfg.JWTSecret = []byte(testJWTSecret)
	}
	if cfg.Broker == nil {
		cfg.Broker = sse.NewSSEBroker()
	}
	if cfg.RateLimiter == nil {
		cfg.RateLimiter = ratelimit.New(1000)
	}
	if cfg.Logger == nil {
		cfg.Logger = logger
	}
	if cfg.RunService == nil {
		cfg.RunService = runs.NewService(run.NewMemoryStore(), runs.WithLogger(logger))
		t.Cleanup(cfg.RunService.Close)
	}
	srv := New(cfg, service.NewAgentService(nil, nil, "", "", logger))
	return srv.Handler
}

func runtimeRequest(t *testing.T, handler http.Handler, tenantID, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	if tenantID != "" {
		claims := auth.NewClaims("user-1", tenantID, "admin")
		token, err := auth.GenerateToken(claims, []byte(testJWTSecret))
		if err != nil {
			t.Fatalf("generate token: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestRuntimeRoutesUseJWTTenant(t *testing.T) {
	engine := goal.NewEngine()
	if _, err := engine.Start(context.Background(), &goal.StartRequest{
		TenantID: "tenant-a",
		RunID:    "run-goal-a",
		Objective: goal.Objective{
			Statement: "tenant a only",
		},
	}); err != nil {
		t.Fatalf("seed goal: %v", err)
	}

	aggregator, err := usage.NewAggregator(usage.NewMemoryStore())
	if err != nil {
		t.Fatalf("new aggregator: %v", err)
	}
	if _, err := aggregator.Record(context.Background(), &usage.UsageRecord{
		EventID:        "evt-a",
		TenantID:       "tenant-a",
		RunID:          "run-goal-a",
		Model:          "model-a",
		At:             time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC),
		Tokens:         usage.Tokens{InputTokens: 10, OutputTokens: 5},
		CostMicroCents: 42,
		CostReported:   true,
	}); err != nil {
		t.Fatalf("record usage: %v", err)
	}

	handler := newRuntimeServer(t, Config{GoalStore: engine, Usage: aggregator})

	for _, path := range []string{
		"/v1/goals/run-goal-a",
		"/v1/usage",
		"/v1/providers",
	} {
		rec := runtimeRequest(t, handler, "", http.MethodGet, path)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s unauthenticated: status %d body %s", path, rec.Code, rec.Body.String())
		}
	}

	rec := runtimeRequest(t, handler, "tenant-a", http.MethodGet, "/v1/goals/run-goal-a")
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant a goal: status %d body %s", rec.Code, rec.Body.String())
	}
	var item goal.Goal
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Fatalf("decode goal: %v", err)
	}
	if item.TenantID != "tenant-a" {
		t.Errorf("goal tenant = %q, want tenant-a", item.TenantID)
	}

	rec = runtimeRequest(t, handler, "tenant-b", http.MethodGet, "/v1/goals/run-goal-a")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant goal: status %d body %s", rec.Code, rec.Body.String())
	}

	rec = runtimeRequest(t, handler, "tenant-a", http.MethodGet, "/v1/usage")
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant a usage: status %d body %s", rec.Code, rec.Body.String())
	}
	var report runs.UsageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode usage: %v", err)
	}
	if report.TenantID != "tenant-a" || len(report.Rows) != 1 || report.Rows[0].CostMicroCents != 42 {
		t.Errorf("usage report = %+v", report)
	}

	rec = runtimeRequest(t, handler, "tenant-b", http.MethodGet, "/v1/usage")
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant b usage: status %d body %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode tenant b usage: %v", err)
	}
	if report.Rows[0].CostMicroCents != 0 {
		t.Errorf("tenant b saw tenant a usage: %+v", report.Rows)
	}

	rec = runtimeRequest(t, handler, "tenant-a", http.MethodGet, "/v1/providers")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured providers: status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestControlServiceIsNotHTTPExposed(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	runService := runs.NewService(run.NewMemoryStore(), runs.WithLogger(logger))
	t.Cleanup(runService.Close)
	controlService := control.NewService(runService, control.WithRunKinds("goal"))

	agentSvc := service.NewAgentService(nil, nil, "", "", logger)

	// Control tools have no HTTP route.
	srv := New(Config{
		Port:        "0",
		JWTSecret:   []byte(testJWTSecret),
		Broker:      sse.NewSSEBroker(),
		RateLimiter: ratelimit.New(1000),
		Logger:      logger,
		RunService:  runService,
		Control:     controlService,
	}, agentSvc)
	for _, path := range []string{"/v1/control", "/v1/control/tools", "/v1/tools"} {
		rec := runtimeRequest(t, srv.Handler, "tenant-a", http.MethodGet, path)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", path, rec.Code)
		}
	}

	definitions := agentSvc.ListTools("tenant-a")
	names := make(map[string]bool, len(definitions))
	for _, definition := range definitions {
		names[definition.Function.Name] = true
	}
	for _, want := range []string{control.ToolListRuns, control.ToolInspectUsage} {
		if !names[want] {
			t.Errorf("control tool %q not injected (tools %v)", want, names)
		}
	}
}
