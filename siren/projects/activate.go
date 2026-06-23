package projects

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) Activate(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	orgID := authmw.GetOrganizationID(r.Context())

	h.repo.db.ExecContext(r.Context(), `UPDATE projects SET is_active = false, updated_at = NOW() WHERE organization_id = $1`, orgID)
	h.repo.db.ExecContext(r.Context(), `UPDATE projects SET is_active = true, updated_at = NOW() WHERE id = $1`, id)

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "activated"})
}
