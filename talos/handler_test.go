package talos

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleHealth(t *testing.T) {
	s := NewServer(WithDefaults())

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
	s := NewServer(WithDefaults())

	req := httptest.NewRequest("GET", "/health?deep=true", nil)

	// Use the checkHealth method directly
	status := s.checkHealth(req.Context(), true)

	if status.Checks == nil {
		t.Error("expected checks map to be populated")
	}
}

func TestHealthEndpoint(t *testing.T) {
	s := NewServer(WithDefaults())

	// Create a test server with the health handler
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		deep := r.URL.Query().Get("deep") == "true"
		status := s.checkHealth(r.Context(), deep)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Test shallow health check
	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var status HealthStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if status.Status != "ok" {
		t.Errorf("expected status 'ok', got '%s'", status.Status)
	}
}
