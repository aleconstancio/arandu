package handler

import (
	"encoding/json"
	"net/http"

	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.events.List(r.Context())
	if err != nil {
		httperror.SendErrorContext(r.Context(), w, "EVENTS_LIST_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, events)
}

func (h *Handler) PromoteEvent(w http.ResponseWriter, r *http.Request) {
	var req service.PromoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.events.Promote(r.Context(), req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "EVENT_PROMOTE_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
