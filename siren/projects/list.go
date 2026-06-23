package projects

import (
	"net/http"

	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	rows, err := h.repo.db.QueryContext(r.Context(),
		`SELECT id, name, description, created_at FROM projects WHERE organization_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`, orgID,
	)
	if err != nil {
		httperror.SendInternalError(w, r, "PROJECTS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var projects []map[string]any
	for rows.Next() {
		var id, name, desc string
		var createdAt string
		if err := rows.Scan(&id, &name, &desc, &createdAt); err != nil {
			httperror.SendInternalError(w, r, "PROJECTS_SCAN_FAILED", err, http.StatusInternalServerError)
			return
		}
		projects = append(projects, map[string]any{"id": id, "name": name, "description": desc, "createdAt": createdAt})
	}
	if projects == nil {
		projects = []map[string]any{}
	}
	httperror.WriteJSON(w, http.StatusOK, projects)
}
