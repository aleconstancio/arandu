package runs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/behavior/usage"
)

type usageTestRow struct {
	TenantID       string       `json:"tenant_id"`
	RunID          string       `json:"run_id"`
	Model          string       `json:"model"`
	Period         usage.Period `json:"period"`
	Records        int64        `json:"records"`
	Tokens         usage.Tokens `json:"tokens"`
	CostMicroCents int64        `json:"cost_micro_cents"`
}

type usageTestResponse struct {
	TenantID string            `json:"tenant_id"`
	Period   runs.UsagePeriod  `json:"period"`
	GroupBy  []usage.Dimension `json:"group_by"`
	Rows     []usageTestRow    `json:"rows"`
}

func seedUsage(t *testing.T) *usage.Aggregator {
	t.Helper()
	store := usage.NewMemoryStore()
	aggregator, err := usage.NewAggregator(store)
	if err != nil {
		t.Fatalf("new aggregator: %v", err)
	}

	records := []*usage.UsageRecord{
		{
			EventID:        "evt-a-1",
			TenantID:       tenantA,
			RunID:          "run-a",
			Attempt:        1,
			Provider:       "openrouter",
			Model:          "model-m1",
			At:             time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC),
			Tokens:         usage.Tokens{InputTokens: 100, OutputTokens: 50, ReasoningTokens: 10, CacheReadTokens: 5, CacheWriteTokens: 2},
			CostMicroCents: 1234,
			CostReported:   true,
		},
		{
			EventID:        "evt-a-2",
			TenantID:       tenantA,
			RunID:          "run-b",
			Attempt:        1,
			Provider:       "gemini",
			Model:          "model-m2",
			At:             time.Date(2026, 11, 9, 11, 0, 0, 0, time.UTC),
			Tokens:         usage.Tokens{InputTokens: 200, OutputTokens: 100},
			CostMicroCents: 2000,
			CostReported:   true,
		},
		{
			EventID:        "evt-a-3",
			TenantID:       tenantA,
			RunID:          "run-a",
			Attempt:        2,
			Provider:       "openrouter",
			Model:          "model-m1",
			At:             time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC),
			Tokens:         usage.Tokens{InputTokens: 10, OutputTokens: 5},
			CostMicroCents: 500,
			CostReported:   true,
		},
		{
			EventID:        "evt-b-1",
			TenantID:       tenantB,
			RunID:          "run-c",
			Attempt:        1,
			Provider:       "openrouter",
			Model:          "model-m1",
			At:             time.Date(2026, 11, 9, 10, 30, 0, 0, time.UTC),
			Tokens:         usage.Tokens{InputTokens: 1, OutputTokens: 1},
			CostMicroCents: 9999,
			CostReported:   true,
		},
	}
	for _, record := range records {
		if _, err := aggregator.Record(context.Background(), record); err != nil {
			t.Fatalf("record usage: %v", err)
		}
	}
	return aggregator
}

func decodeUsage(t *testing.T, rec *httptest.ResponseRecorder) usageTestResponse {
	t.Helper()
	var body usageTestResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode usage: %v (body %s)", err, rec.Body.String())
	}
	return body
}

func TestUsageAggregation(t *testing.T) {
	aggregator := seedUsage(t)
	e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})

	path := "/v1/usage?group_by=model&period=day" +
		"&from=2026-11-09T00:00:00Z&to=2026-11-10T00:00:00Z"
	rec := e.do(t, tenantA, http.MethodGet, path, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("usage: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("content type = %q, want application/json", got)
	}
	body := decodeUsage(t, rec)
	if body.TenantID != tenantA {
		t.Errorf("tenant = %q, want %q", body.TenantID, tenantA)
	}
	if body.Period.Bucket != usage.GranularityDay {
		t.Errorf("bucket = %q, want day", body.Period.Bucket)
	}
	if !body.Period.From.Equal(time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)) ||
		!body.Period.To.Equal(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("period window = %+v", body.Period)
	}
	if len(body.GroupBy) != 2 || body.GroupBy[0] != usage.DimensionModel || body.GroupBy[1] != usage.DimensionPeriod {
		t.Errorf("group_by = %v, want [model period]", body.GroupBy)
	}
	if len(body.Rows) != 2 {
		t.Fatalf("rows = %d, want 2 (body %s)", len(body.Rows), rec.Body.String())
	}

	first := body.Rows[0]
	if first.Model != "model-m1" || first.CostMicroCents != 1234 {
		t.Errorf("first row = %+v", first)
	}
	if first.Tokens.InputTokens != 100 || first.Tokens.OutputTokens != 50 ||
		first.Tokens.ReasoningTokens != 10 || first.Tokens.CacheReadTokens != 5 ||
		first.Tokens.CacheWriteTokens != 2 {
		t.Errorf("first row tokens = %+v", first.Tokens)
	}
	if first.Period.Start != time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC) ||
		first.Period.End != time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC) {
		t.Errorf("first row period = %+v", first.Period)
	}
	if second := body.Rows[1]; second.Model != "model-m2" || second.CostMicroCents != 2000 {
		t.Errorf("second row = %+v", second)
	}

	// Ungrouped query returns exactly one tenant total, still as integers.
	rec = e.do(t, tenantA, http.MethodGet,
		"/v1/usage?from=2026-11-09T00:00:00Z&to=2026-11-10T00:00:00Z", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("usage total: status %d body %s", rec.Code, rec.Body.String())
	}
	total := decodeUsage(t, rec)
	if len(total.Rows) != 1 {
		t.Fatalf("total rows = %d, want 1", len(total.Rows))
	}
	if total.Rows[0].Records != 2 || total.Rows[0].CostMicroCents != 3234 {
		t.Errorf("total = %+v", total.Rows[0])
	}
	if total.Rows[0].Tokens.InputTokens != 300 || total.Rows[0].Tokens.OutputTokens != 150 {
		t.Errorf("total tokens = %+v", total.Rows[0].Tokens)
	}
}

func TestUsagePeriodDefaultAndGroupByRun(t *testing.T) {
	aggregator := seedUsage(t)
	e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})

	rec := e.do(t, tenantA, http.MethodGet, "/v1/usage?group_by=run", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("group by run: status %d body %s", rec.Code, rec.Body.String())
	}
	body := decodeUsage(t, rec)
	if len(body.Rows) != 2 {
		t.Fatalf("run rows = %d, want 2", len(body.Rows))
	}
	if body.Rows[0].RunID != "run-a" || body.Rows[1].RunID != "run-b" {
		t.Errorf("run rows = %+v", body.Rows)
	}

	// A bare period implies period grouping and defaults the bucket to day.
	rec = e.do(t, tenantA, http.MethodGet, "/v1/usage?period=day", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("period only: status %d body %s", rec.Code, rec.Body.String())
	}
	body = decodeUsage(t, rec)
	if len(body.Rows) != 2 {
		t.Fatalf("period rows = %d, want 2", len(body.Rows))
	}
	if body.Rows[0].Period.Start != time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC) {
		t.Errorf("first period = %+v", body.Rows[0].Period)
	}
	if body.Rows[1].Period.Start != time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC) {
		t.Errorf("second period = %+v", body.Rows[1].Period)
	}
}

func TestUsageTenantIsolation(t *testing.T) {
	aggregator := seedUsage(t)
	e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})

	rec := e.do(t, tenantA, http.MethodGet, "/v1/usage", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant a usage: status %d body %s", rec.Code, rec.Body.String())
	}
	a := decodeUsage(t, rec)
	if len(a.Rows) != 1 || a.Rows[0].CostMicroCents != 3734 {
		t.Errorf("tenant a total = %+v", a.Rows)
	}

	rec = e.do(t, tenantB, http.MethodGet, "/v1/usage", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant b usage: status %d body %s", rec.Code, rec.Body.String())
	}
	b := decodeUsage(t, rec)
	if len(b.Rows) != 1 || b.Rows[0].CostMicroCents != 9999 {
		t.Errorf("tenant b total = %+v", b.Rows)
	}
	if b.TenantID != tenantB || b.Rows[0].TenantID != tenantB {
		t.Errorf("tenant b response leaked another tenant: %+v", b)
	}

	// A tenant query parameter never overrides the JWT claim.
	rec = e.do(t, tenantA, http.MethodGet, "/v1/usage?tenant_id="+tenantB, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant override attempt: status %d body %s", rec.Code, rec.Body.String())
	}
	override := decodeUsage(t, rec)
	if override.TenantID != tenantA || override.Rows[0].CostMicroCents != 3734 {
		t.Errorf("tenant query parameter changed scope: %+v", override)
	}
}

func TestUsageValidationAndDisabled(t *testing.T) {
	aggregator := seedUsage(t)

	t.Run("invalid dimension", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})
		rec := e.do(t, tenantA, http.MethodGet, "/v1/usage?group_by=workspace", nil, nil)
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("duplicate dimension", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})
		rec := e.do(t, tenantA, http.MethodGet, "/v1/usage?group_by=run,run", nil, nil)
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("invalid bucket", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})
		rec := e.do(t, tenantA, http.MethodGet, "/v1/usage?period=quarter", nil, nil)
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("invalid from", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})
		rec := e.do(t, tenantA, http.MethodGet, "/v1/usage?from=yesterday", nil, nil)
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("inverted window", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})
		rec := e.do(t, tenantA, http.MethodGet,
			"/v1/usage?from=2026-11-10&to=2026-11-09", nil, nil)
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("unconfigured", func(t *testing.T) {
		e := newTestEnv(t)
		rec := e.do(t, tenantA, http.MethodGet, "/v1/usage", nil, nil)
		wantError(t, rec, http.StatusServiceUnavailable, "USAGE_DISABLED")
	})

	t.Run("unauthenticated", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})
		rec := e.do(t, "-", http.MethodGet, "/v1/usage", nil, nil)
		wantError(t, rec, http.StatusUnauthorized, "ORGANIZATION_REQUIRED")
	})

	t.Run("unsupported method", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Usage: aggregator})
		rec := e.do(t, tenantA, http.MethodPost, "/v1/usage", map[string]any{}, nil)
		wantError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
	})
}
