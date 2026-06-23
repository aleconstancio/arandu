package projects

import (
	"net/http"

	"github.com/google/uuid"
	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		httperror.SendError(w, "VALIDATION_ERROR", "Name is required", http.StatusBadRequest)
		return
	}

	id := uuid.New().String()
	_, err := h.repo.db.ExecContext(r.Context(),
		`INSERT INTO projects (id, organization_id, name, description, created_at, updated_at) VALUES ($1, $2, $3, $4, NOW(), NOW())`,
		id, orgID, req.Name, req.Description,
	)
	if err != nil {
		httperror.SendInternalError(w, r, "PROJECT_CREATE_FAILED", err, http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusCreated, map[string]any{"id": id, "name": req.Name, "description": req.Description})
}
