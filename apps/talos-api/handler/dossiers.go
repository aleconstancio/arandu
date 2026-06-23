package handler

import (
	"net/http"

	authmw "github.com/aleconstancio/minos/middleware/auth"
	"github.com/aleconstancio/minos/pagination"

	"github.com/aleconstancio/minos/httperror"
)

func (h *Handler) ListDossiers(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination.Parse(r, 50, 200)

	organizationID := authmw.GetOrganizationID(r.Context())
	dossiers, err := h.dossiers.List(r.Context(), organizationID, limit, offset)
	if err != nil {
		httperror.SendInternalError(w, r, "DOSSIERS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, dossiers)
}
