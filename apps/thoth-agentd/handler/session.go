package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
)

func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	tenantID := authmw.GetTenantID(r.Context())
	if tenantID == "" {
		http.Error(w, `{"code":"TENANT_REQUIRED","message":"Tenant ID not found"}`, http.StatusUnauthorized)
		return
	}

	sessions, err := h.agent.ListSessions(r.Context(), tenantID)
	if err != nil {
		h.logger.Error("list sessions error", "error", err, "tenant_id", tenantID)
		http.Error(w, `{"code":"LIST_ERROR","message":"Failed to list sessions"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	tenantID := authmw.GetTenantID(r.Context())
	if tenantID == "" {
		http.Error(w, `{"code":"TENANT_REQUIRED","message":"Tenant ID not found"}`, http.StatusUnauthorized)
		return
	}

	sessionID := chi.URLParam(r, "sessionID")
	if sessionID == "" {
		http.Error(w, `{"code":"SESSION_REQUIRED","message":"Session ID is required"}`, http.StatusBadRequest)
		return
	}

	info, err := h.agent.GetSession(r.Context(), tenantID, sessionID)
	if err != nil {
		h.logger.Error("get session error", "error", err, "tenant_id", tenantID, "session_id", sessionID)
		http.Error(w, `{"code":"NOT_FOUND","message":"Session not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}
