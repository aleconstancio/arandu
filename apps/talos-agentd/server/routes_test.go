package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// TestRoutes verifies that all registered routes resolve to a handler and
// that legacy routes carry deprecation headers.
func TestRoutes(t *testing.T) {
	// Build a minimal router with the same route tree as New() but without
	// real middleware, so we can assert routing in isolation.
	r := chi.NewRouter()

	// Handlers are no-ops; we only care about route matching.
 noop := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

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
		r.Use(deprecationMiddleware)
		r.Post("/chat", noop)
		r.Get("/chat/{sessionID}/stream", noop)
		r.Get("/sessions", noop)
		r.Get("/sessions/{sessionID}", noop)
		r.Post("/tools/register", noop)
		r.Get("/tools", noop)
		r.Delete("/tools/{name}", noop)
	})

	tests := []struct {
		method string
		path   string
		want   int
	}{
		{"GET", "/health", http.StatusOK},
		// New routes
		{"POST", "/v1/agents/abc123/chat", http.StatusOK},
		{"GET", "/v1/agents/abc123/chat/s1/stream", http.StatusOK},
		{"GET", "/v1/agents/abc123/sessions", http.StatusOK},
		{"GET", "/v1/agents/abc123/sessions/s1", http.StatusOK},
		{"POST", "/v1/agents/abc123/tools/register", http.StatusOK},
		{"GET", "/v1/agents/abc123/tools", http.StatusOK},
		{"DELETE", "/v1/agents/abc123/tools/mytool", http.StatusOK},
		// Legacy routes
		{"POST", "/api/v1/agent/chat", http.StatusOK},
		{"GET", "/api/v1/agent/chat/s1/stream", http.StatusOK},
		{"GET", "/api/v1/agent/sessions", http.StatusOK},
		{"GET", "/api/v1/agent/sessions/s1", http.StatusOK},
		{"POST", "/api/v1/agent/tools/register", http.StatusOK},
		{"GET", "/api/v1/agent/tools", http.StatusOK},
		{"DELETE", "/api/v1/agent/tools/mytool", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.want {
				t.Errorf("status: got %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestLegacyRoutes_DeprecationHeaders(t *testing.T) {
	r := chi.NewRouter()

	noop := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r.Route("/api/v1/agent", func(r chi.Router) {
		r.Use(deprecationMiddleware)
		r.Post("/chat", noop)
		r.Get("/sessions", noop)
	})

	paths := []string{"/api/v1/agent/chat", "/api/v1/agent/sessions"}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest("POST", path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if got := w.Header().Get("Deprecation"); got != "true" {
				t.Errorf("Deprecation header: got %q, want %q", got, "true")
			}
			if got := w.Header().Get("Sunset"); got != "Sat, 01 Jan 2027 00:00:00 GMT" {
				t.Errorf("Sunset header: got %q, want %q", got, "Sat, 01 Jan 2027 00:00:00 GMT")
			}
		})
	}
}
