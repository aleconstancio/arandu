package handler

import (
	"net/http"
	"strconv"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func (h *Handler) ListDossiers(w http.ResponseWriter, r *http.Request) {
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
	dossiers, err := h.dossiers.List(r.Context(), tenantID, limit, offset)
	if err != nil {
		httperror.SendInternalError(w, r, "DOSSIERS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, dossiers)
}
