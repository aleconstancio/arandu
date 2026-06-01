package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
)

func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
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

	if _, err := h.agent.GetSession(r.Context(), tenantID, sessionID); err != nil {
		http.Error(w, `{"code":"NOT_FOUND","message":"Session not found"}`, http.StatusNotFound)
		return
	}

	sse.ServeStream(h.broker, w, r, tenantID)
}
