package handler

import (
	"net/http"

	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/pagination"

	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination.Parse(r, 50, 200)

	organizationID := authmw.GetOrganizationID(r.Context())
	logs, err := h.audit.List(r.Context(), organizationID, limit, offset)
	if err != nil {
		httperror.SendInternalError(w, r, "AUDIT_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, logs)
}
