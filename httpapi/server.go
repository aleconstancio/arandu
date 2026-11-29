package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/memory"
	"github.com/aleconstancio/arandu/run"
)

// ScopeResolver extracts the authenticated arandu.Scope from an HTTP request.
// Requests must fail closed with 401 when ScopeResolver is nil or returns an error.
type ScopeResolver func(r *http.Request) (arandu.Scope, error)

// ServerConfig configures the httpapi Server.
type ServerConfig struct {
	ScopeResolver ScopeResolver
	Runs          run.Store
	Memory        memory.EpistemicStore
	Digest        memory.DigestSink
}

// Server serves Arandu Runtime API endpoints over stdlib net/http.
type Server struct {
	cfg ServerConfig
	mux *http.ServeMux
}

// NewServer creates an http.Handler wired with all /v1 routes and /healthz.
func NewServer(cfg ServerConfig) *Server {
	s := &Server{
		cfg: cfg,
		mux: http.NewServeMux(),
	}
	s.routes()
	return s
}

// ServeHTTP delegates to the configured ServeMux.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	s.mux.HandleFunc("POST /v1/runs", s.withScope(s.handleCreateRun))
	s.mux.HandleFunc("GET /v1/runs/{id}", s.withScope(s.handleGetRun))
	s.mux.HandleFunc("GET /v1/runs/{id}/events", s.withScope(s.handleRunEvents))
	s.mux.HandleFunc("POST /v1/runs/{id}/cancel", s.withScope(s.handleCancelRun))
	s.mux.HandleFunc("POST /v1/runs/{id}/resume", s.withScope(s.handleResumeRun))
	s.mux.HandleFunc("POST /v1/runs/{id}/fork", s.withScope(s.handleForkRun))
	s.mux.HandleFunc("GET /v1/runs/{id}/checkpoints", s.withScope(s.handleListCheckpoints))
	s.mux.HandleFunc("GET /v1/runs/{id}/artifacts", s.withScope(s.handleListArtifacts))
	s.mux.HandleFunc("GET /v1/runs/{id}/artifacts/{artifact_id}", s.withScope(s.handleGetArtifact))
	s.mux.HandleFunc("GET /v1/runs/{id}/audit", s.withScope(s.handleRunAudit))
	s.mux.HandleFunc("POST /v1/runs/{id}/actions", s.withScope(s.handleRunAction))

	s.mux.HandleFunc("GET /v1/memory/digest", s.withScope(s.handleMemoryDigest))
	s.mux.HandleFunc("POST /v1/memory/evidence/{id}/revoke", s.withScope(s.handleRevokeEvidence))
}

func (s *Server) withScope(next func(http.ResponseWriter, *http.Request, arandu.Scope)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.ScopeResolver == nil {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "scope resolver not configured")
			return
		}
		scope, err := s.cfg.ScopeResolver(r)
		if err != nil || scope.TenantID == "" {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "valid tenant scope required")
			return
		}
		next(w, r, scope)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{
		"code":    code,
		"message": msg,
	})
}

func mapRunError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, run.ErrRunNotFound), errors.Is(err, run.ErrCheckpointNotFound), errors.Is(err, arandu.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, run.ErrIdempotencyConflict), errors.Is(err, run.ErrRunTerminal),
		errors.Is(err, run.ErrInvalidTransition), errors.Is(err, run.ErrSnapshotChanged),
		errors.Is(err, run.ErrLeaseHeld), errors.Is(err, run.ErrAttemptsExhausted),
		errors.Is(err, arandu.ErrConflict):
		writeError(w, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, run.ErrInvalidRequest), errors.Is(err, arandu.ErrValidation):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}
