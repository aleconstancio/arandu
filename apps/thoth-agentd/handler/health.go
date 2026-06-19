package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type HealthStatus struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	deep := r.URL.Query().Get("deep") == "true"

	status := HealthStatus{Status: "ok"}

	if deep {
		status.Checks = make(map[string]string)
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		// Check database if health checker is available
		if h.health != nil {
			if err := h.health.Ping(ctx); err != nil {
				status.Status = "degraded"
				status.Checks["database"] = err.Error()
			} else {
				status.Checks["database"] = "ok"
			}
		}

		// Check providers
		if h.agent != nil {
			providers := h.agent.ListProviders()
			if len(providers) == 0 {
				status.Status = "degraded"
				status.Checks["providers"] = "no providers configured"
			} else {
				status.Checks["providers"] = "ok"
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if status.Status != "ok" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(status)
}
