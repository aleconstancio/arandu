package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
)

func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	tenantID := getTenantID(r)

	sessionID := chi.URLParam(r, "sessionID")
	if sessionID == "" {
		httperror.SendError(w, "SESSION_REQUIRED", "Session ID is required", http.StatusBadRequest)
		return
	}

	if _, err := h.agent.GetSession(r.Context(), tenantID, sessionID); err != nil {
		httperror.SendError(w, "NOT_FOUND", "Session not found", http.StatusNotFound)
		return
	}

	sse.ServeStream(h.broker, w, r, tenantID)
}
