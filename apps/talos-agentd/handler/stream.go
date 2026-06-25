package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aleconstancio/minos/httperror"
	"github.com/aleconstancio/minos/sse"
)

func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agent_id")
	if agentID == "" {
		agentID = "default" // backward compatibility for old routes
	}

	organizationID := getOrganizationID(r)
	sessionID := chi.URLParam(r, "sessionID")
	if sessionID == "" {
		httperror.SendError(w, "SESSION_REQUIRED", "Session ID is required", http.StatusBadRequest)
		return
	}

	ctx := setAgentID(r.Context(), agentID)
	if _, err := h.agent.GetSession(ctx, organizationID, sessionID); err != nil {
		httperror.SendError(w, "NOT_FOUND", "Session not found", http.StatusNotFound)
		return
	}

	sse.ServeStream(h.broker, w, r, organizationID)
}
