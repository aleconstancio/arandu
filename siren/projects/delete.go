package projects

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	_, err := h.repo.db.ExecContext(r.Context(), `UPDATE projects SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		httperror.SendInternalError(w, r, "PROJECT_DELETE_FAILED", err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
