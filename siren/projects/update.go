package projects

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name != nil {
		h.repo.db.ExecContext(r.Context(), `UPDATE projects SET name = $1, updated_at = NOW() WHERE id = $2`, *req.Name, id)
	}
	if req.Description != nil {
		h.repo.db.ExecContext(r.Context(), `UPDATE projects SET description = $1, updated_at = NOW() WHERE id = $2`, *req.Description, id)
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
