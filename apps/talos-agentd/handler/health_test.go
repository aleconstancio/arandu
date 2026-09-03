package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aleconstancio/arandu/v2/apps/talos-agentd/api"
	"github.com/aleconstancio/arandu/v2/apps/talos-agentd/service"
	"github.com/aleconstancio/arandu/v2/domain"
)

type mockHealthChecker struct {
	err error
}

func (m *mockHealthChecker) Ping(_ context.Context) error {
	return m.err
}

func TestHealth_Shallow(t *testing.T) {
	svc := service.NewAgentService(nil, map[string]domain.LLMClient{"test": nil}, "", "", nil)
	h := New(Config{AgentService: svc})

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	h.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusOK)
	}

	var status api.HealthStatus
	json.NewDecoder(w.Body).Decode(&status)
	if status.Status != "ok" {
		t.Errorf("status: got %q, want ok", status.Status)
	}
}

func TestHealth_Deep_Degraded(t *testing.T) {
	svc := service.NewAgentService(nil, map[string]domain.LLMClient{}, "", "", nil)
	h := New(Config{
		AgentService: svc,
		Health:       &mockHealthChecker{err: nil},
	})

	req := httptest.NewRequest("GET", "/health?deep=true", nil)
	w := httptest.NewRecorder()

	h.Health(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
}

func TestHealth_Deep_WithProviders(t *testing.T) {
	svc := service.NewAgentService(nil, map[string]domain.LLMClient{"test": nil}, "", "", nil)
	h := New(Config{
		AgentService: svc,
		Health:       &mockHealthChecker{err: nil},
	})

	req := httptest.NewRequest("GET", "/health?deep=true", nil)
	w := httptest.NewRecorder()

	h.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusOK)
	}

	var status api.HealthStatus
	json.NewDecoder(w.Body).Decode(&status)
	if status.Checks["database"] != "ok" {
		t.Errorf("database check: got %q, want ok", status.Checks["database"])
	}
	if status.Checks["providers"] != "ok" {
		t.Errorf("providers check: got %q, want ok", status.Checks["providers"])
	}
}
