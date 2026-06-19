package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database,omitempty"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	resp := healthResponse{Status: "ok"}

	if h.health != nil {
		if err := h.health.Ping(r.Context()); err != nil {
			resp.Status = "degraded"
			resp.Database = fmt.Sprintf("error: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			if err := json.NewEncoder(w).Encode(resp); err != nil {
				log.Printf("health: encode degraded response: %v", err)
			}
			return
		}
		resp.Database = "connected"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("health: encode ok response: %v", err)
	}
}
