package handler

import (
	"net/http"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
	"github.com/aleconstancio/thoth/go-libs/util/pagination"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func (h *Handler) ListDossiers(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination.Parse(r, 50, 200)

	tenantID := authmw.GetTenantID(r.Context())
	dossiers, err := h.dossiers.List(r.Context(), tenantID, limit, offset)
	if err != nil {
		httperror.SendInternalError(w, r, "DOSSIERS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, dossiers)
}
