package arandu

import (
	"net/http"
	"net/http/httptest"
	"testing"

	minoshttptest "github.com/urupedev/arandu/v2/infra/httptest"
)

func TestHandleHealth(t *testing.T) {
	s := NewServer()

	req := httptest.NewRequest("GET", "/health", nil)

	// Use the checkHealth method directly
	status := s.checkHealth(req.Context(), false)

	if status.Status != "ok" {
		t.Errorf("expected status 'ok', got '%s'", status.Status)
	}
	if status.Service != "talos" {
		t.Errorf("expected service 'talos', got '%s'", status.Service)
	}
}

func TestHandleHealth_Deep(t *testing.T) {
	s := NewServer()

	req := httptest.NewRequest("GET", "/health?deep=true", nil)

	// Use the checkHealth method directly
	status := s.checkHealth(req.Context(), true)

	if status.Checks == nil {
		t.Error("expected checks map to be populated")
	}
}

func TestHealthEndpoint(t *testing.T) {
	s := NewServer()

	// Create a test server with the health handler
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)

	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Test shallow health check
	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	w := httptest.NewRecorder()
	// Copy the response to the recorder for assertion
	w.Body.ReadFrom(resp.Body)
	w.Code = resp.StatusCode

	var status HealthStatus
	minoshttptest.AssertJSON(t, w, http.StatusOK, &status)

	if status.Status != "ok" {
		t.Errorf("expected status 'ok', got '%s'", status.Status)
	}
}
