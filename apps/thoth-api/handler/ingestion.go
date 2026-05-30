package handler

import (
	"net/http"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func (h *Handler) GetIngestion(w http.ResponseWriter, r *http.Request) {
	data, err := h.ingestion.Get(r.Context())
	if err != nil {
		httperror.SendErrorContext(r.Context(), w, "INGESTION_GET_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, data)
}
