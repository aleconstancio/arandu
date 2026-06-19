package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	tenantID := getTenantID(r)

	sessions, err := h.agent.ListSessions(r.Context(), tenantID)
	if err != nil {
		h.logger.Error("list sessions error", "error", err, "tenant_id", tenantID)
		httperror.SendInternalError(w, r, "LIST_ERROR", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	tenantID := getTenantID(r)

	sessionID := chi.URLParam(r, "sessionID")
	if sessionID == "" {
		httperror.SendError(w, "SESSION_REQUIRED", "Session ID is required", http.StatusBadRequest)
		return
	}

	info, err := h.agent.GetSession(r.Context(), tenantID, sessionID)
	if err != nil {
		h.logger.Error("get session error", "error", err, "tenant_id", tenantID, "session_id", sessionID)
		httperror.SendError(w, "NOT_FOUND", "Session not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}
