package handler

import (
	"net/http"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func (h *Handler) ListDossiers(w http.ResponseWriter, r *http.Request) {
	dossiers, err := h.dossiers.List(r.Context())
	if err != nil {
		httperror.SendErrorContext(r.Context(), w, "DOSSIERS_LIST_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, dossiers)
}
