package arandu

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/aleconstancio/jatai/httperror"
	"github.com/aleconstancio/arandu/v2/behavior/session"
)

// HealthStatus represents the aggregated health of the Talos server.
type HealthStatus struct {
	Status  string            `json:"status"`
	Service string            `json:"service"`
	Checks  map[string]Check  `json:"checks,omitempty"`
}

// Check represents an individual health check result.
type Check struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// handleHealth is an HTTP handler that checks health status.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	deep := r.URL.Query().Get("deep") == "true"
	status := s.checkHealth(r.Context(), deep)

	if status.Status != "ok" {
		httperror.WriteJSON(w, http.StatusServiceUnavailable, status)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, status)
}

// checkHealth performs an aggregated health check of all subsystems.
// If deep is false, returns a lightweight ok/degraded status.
// If deep is true, checks each subsystem individually.
func (s *Server) checkHealth(ctx context.Context, deep bool) *HealthStatus {
	status := &HealthStatus{
		Status:  "ok",
		Service: "talos",
	}

	if !deep {
		return status
	}

	status.Checks = make(map[string]Check)
	anyDegraded := false

	// Check providers
	if len(s.config.Providers) == 0 {
		status.Checks["providers"] = Check{Status: "degraded", Message: "no providers configured"}
		anyDegraded = true
	} else {
		status.Checks["providers"] = Check{Status: "ok"}
	}

	// Check session store
	if s.sessionStore != nil {
		checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		_, err := s.sessionStore.List(checkCtx, "health-check")
		if err != nil {
			// Check if it's a "not found" error (empty store is fine) or a real error
			if errors.Is(err, session.ErrSessionNotFound) {
				status.Checks["session_store"] = Check{Status: "ok"}
			} else {
				status.Checks["session_store"] = Check{Status: "degraded", Message: err.Error()}
				anyDegraded = true
			}
		} else {
			status.Checks["session_store"] = Check{Status: "ok"}
		}
	} else {
		status.Checks["session_store"] = Check{Status: "degraded", Message: "not initialized"}
		anyDegraded = true
	}

	// Check memory store
	if s.config.memoryProvider != nil {
		checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		_, err := s.config.memoryProvider.Count(checkCtx)
		if err != nil {
			status.Checks["memory_store"] = Check{Status: "degraded", Message: err.Error()}
			anyDegraded = true
		} else {
			status.Checks["memory_store"] = Check{Status: "ok"}
		}
	} else {
		status.Checks["memory_store"] = Check{Status: "ok", Message: "not configured"}
	}

	// Check agent
	if s.agent != nil {
		status.Checks["agent"] = Check{Status: "ok"}
	} else {
		status.Checks["agent"] = Check{Status: "degraded", Message: "not initialized"}
		anyDegraded = true
	}

	if anyDegraded {
		status.Status = "degraded"
	}

	return status
}
