package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aleconstancio/arandu/v2/apps/talos-agentd/api"
	"github.com/aleconstancio/jatai/httperror"
	"github.com/aleconstancio/jatai/sse"
)

func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agent_id")
	if agentID == "" {
		agentID = "default" // backward compatibility for old routes
	}

	organizationID := getOrganizationID(r)
	sessionID := chi.URLParam(r, "sessionID")
	if sessionID == "" {
		httperror.SendError(w, api.ErrCodeSessionRequired, "Session ID is required", http.StatusBadRequest)
		return
	}

	ctx := setAgentID(r.Context(), agentID)
	if _, err := h.agent.GetSession(ctx, organizationID, sessionID); err != nil {
		httperror.SendError(w, api.ErrCodeNotFound, "Session not found", http.StatusNotFound)
		return
	}

	sse.ServeStream(h.broker, w, r, organizationID)
}
