package handler

import (
	"net/http"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := h.audit.List(r.Context())
	if err != nil {
		httperror.SendErrorContext(r.Context(), w, "AUDIT_LIST_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, logs)
}
