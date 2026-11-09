package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/apps/agentd/service"
	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/infra/auth"
	"github.com/urupedev/arandu/v2/infra/middleware/ratelimit"
	"github.com/urupedev/arandu/v2/infra/sse"
)

func newRunTestServer(t *testing.T) http.Handler {
	t.Helper()
	secret := []byte("test-secret-32-chars-long-for-hmac!!")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := run.NewMemoryStore()
	runService := runs.NewService(store, runs.WithLogger(logger))
	t.Cleanup(runService.Close)

	srv := New(Config{
		Port:        "0",
		JWTSecret:   secret,
		Broker:      sse.NewSSEBroker(),
		RateLimiter: ratelimit.New(1000),
		Logger:      logger,
		RunService:  runService,
	}, service.NewAgentService(nil, nil, "", "", logger))
	return srv.Handler
}

func bearerToken(t *testing.T, tenantID string) string {
	t.Helper()
	claims := auth.NewClaims("user-1", tenantID, "admin")
	token, err := auth.GenerateToken(claims, []byte("test-secret-32-chars-long-for-hmac!!"))
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	return token
}

func TestRunRoutesUseJWTTenant(t *testing.T) {
	handler := newRunTestServer(t)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/runs", strings.NewReader(`{"kind":"goal"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated create: status %d body %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/runs", strings.NewReader(`{"kind":"goal"}`))
	req.Header.Set("Authorization", "Bearer "+bearerToken(t, "tenant-a"))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d body %s", rec.Code, rec.Body.String())
	}
	var created run.Run
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode run: %v", err)
	}
	if created.TenantID != "tenant-a" {
		t.Errorf("tenant = %q, want tenant-a", created.TenantID)
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/runs/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer "+bearerToken(t, "tenant-b"))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant get: status %d body %s", rec.Code, rec.Body.String())
	}
	var envelope struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if envelope.Code != "RUN_NOT_FOUND" {
		t.Errorf("cross-tenant code = %q, want RUN_NOT_FOUND", envelope.Code)
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/v1/runs", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer "+bearerToken(t, "tenant-a"))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("unsupported method: status %d body %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("health after run routes: status %d", rec.Code)
	}
}
