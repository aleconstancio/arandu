package handler

import (
	"net/http"

	authmw "github.com/aleconstancio/talos/util/middleware/auth"

	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) GetIngestion(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	organizationID := authmw.GetOrganizationID(r.Context())
	data, err := h.ingestion.Get(r.Context(), organizationID)
	if err != nil {
		httperror.SendInternalError(w, r, "INGESTION_GET_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, data)
}
