package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func buildRouter() http.Handler {
	r := chi.NewRouter()

	noop := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r.Get("/health", noop)

	r.Route("/v1/agents/{agent_id}", func(r chi.Router) {
		r.Post("/chat", noop)
		r.Get("/chat/{sessionID}/stream", noop)
		r.Get("/sessions", noop)
		r.Get("/sessions/{sessionID}", noop)
		r.Post("/tools/register", noop)
		r.Get("/tools", noop)
		r.Delete("/tools/{name}", noop)
	})

	r.Route("/api/v1/agent", func(r chi.Router) {
		r.Post("/chat", noop)
		r.Get("/chat/{sessionID}/stream", noop)
		r.Get("/sessions", noop)
		r.Get("/sessions/{sessionID}", noop)
		r.Post("/tools/register", noop)
		r.Get("/tools", noop)
		r.Delete("/tools/{name}", noop)
	})

	return r
}

func TestHealthEndpoint(t *testing.T) {
	r := buildRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /health: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRoutesExist(t *testing.T) {
	r := buildRouter()

	routes := []struct {
		method string
		path   string
	}{
		{"GET", "/health"},
		{"POST", "/v1/agents/test123/chat"},
		{"GET", "/v1/agents/test123/chat/s1/stream"},
		{"GET", "/v1/agents/test123/sessions"},
		{"GET", "/v1/agents/test123/sessions/s1"},
		{"POST", "/v1/agents/test123/tools/register"},
		{"GET", "/v1/agents/test123/tools"},
		{"DELETE", "/v1/agents/test123/tools/mytool"},
		{"POST", "/api/v1/agent/chat"},
		{"GET", "/api/v1/agent/chat/s1/stream"},
		{"GET", "/api/v1/agent/sessions"},
		{"GET", "/api/v1/agent/sessions/s1"},
		{"POST", "/api/v1/agent/tools/register"},
		{"GET", "/api/v1/agent/tools"},
		{"DELETE", "/api/v1/agent/tools/mytool"},
	}

	for _, tt := range routes {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code == http.StatusNotFound {
				t.Errorf("route not found: %s %s", tt.method, tt.path)
			}
			if w.Code == http.StatusMethodNotAllowed {
				t.Errorf("method not allowed: %s %s", tt.method, tt.path)
			}
		})
	}
}

func TestUnknownRouteReturns404(t *testing.T) {
	r := buildRouter()

	req := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("GET /nonexistent: got %d, want %d", w.Code, http.StatusNotFound)
	}
}
