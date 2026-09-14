package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/urupedev/arandu/v2/infra/httperror"
	"github.com/urupedev/arandu/v2/apps/talos-agentd/api"
)

func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agent_id")
	if agentID == "" {
		agentID = "default" // backward compatibility for old routes
	}

	organizationID := getOrganizationID(r)
	ctx := setAgentID(r.Context(), agentID)

	sessions, err := h.agent.ListSessions(ctx, organizationID)
	if err != nil {
		h.logger.Error("list sessions error", "error", err, "organization_id", organizationID, "agent_id", agentID)
		httperror.SendInternalError(w, r, api.ErrCodeInternal, err, http.StatusInternalServerError)
		return
	}

	apiSessions := make([]api.SessionInfo, 0, len(sessions))
	for _, s := range sessions {
		apiSessions = append(apiSessions, api.SessionInfo(s))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apiSessions)
}

func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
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
	info, err := h.agent.GetSession(ctx, organizationID, sessionID)
	if err != nil {
		h.logger.Error("get session error", "error", err, "organization_id", organizationID, "agent_id", agentID, "session_id", sessionID)
		httperror.SendError(w, api.ErrCodeNotFound, "Session not found", http.StatusNotFound)
		return
	}

	apiInfo := api.SessionInfo(*info)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apiInfo)
}
