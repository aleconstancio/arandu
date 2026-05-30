package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"

	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	tenantID := authmw.GetTenantID(r.Context())
	events, err := h.events.List(r.Context(), tenantID, limit, offset)
	if err != nil {
		httperror.SendInternalError(w, r, "EVENTS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, events)
}

func (h *Handler) PromoteEvent(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req service.PromoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	tenantID := authmw.GetTenantID(r.Context())
	if err := h.events.Promote(r.Context(), tenantID, req); err != nil {
		httperror.SendInternalError(w, r, "EVENT_PROMOTE_FAILED", err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
