package handler

import (
	"net/http"

	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/pagination"

	"github.com/aleconstancio/talos/apps/talos-api/service"
	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination.Parse(r, 50, 200)

	organizationID := authmw.GetOrganizationID(r.Context())
	events, err := h.events.List(r.Context(), organizationID, limit, offset)
	if err != nil {
		httperror.SendInternalError(w, r, "EVENTS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, events)
}

func (h *Handler) PromoteEvent(w http.ResponseWriter, r *http.Request) {
	var req service.PromoteRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	organizationID := authmw.GetOrganizationID(r.Context())
	if err := h.events.Promote(r.Context(), organizationID, req); err != nil {
		httperror.SendInternalError(w, r, "EVENT_PROMOTE_FAILED", err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
