package settings

import (
	"net/http"

	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var name string
	h.repo.db.QueryRowContext(r.Context(), `SELECT name FROM organizations WHERE id = $1`, orgID).Scan(&name)

	rows, err := h.repo.db.QueryContext(r.Context(),
		`SELECT u.id, u.name, u.email, uo.role FROM users u JOIN user_organizations uo ON u.id = uo.user_id WHERE uo.organization_id = $1`, orgID,
	)
	if err != nil {
		httperror.SendInternalError(w, r, "SETTINGS_TEAM_FAILED", err, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var team []map[string]string
	for rows.Next() {
		var id, memberName, email, role string
		if err := rows.Scan(&id, &memberName, &email, &role); err != nil {
			continue
		}
		team = append(team, map[string]string{"id": id, "name": memberName, "email": email, "role": role})
	}
	if team == nil {
		team = []map[string]string{}
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"organizationName": name,
		"timezone":         "UTC",
		"language":         "en",
		"theme":            "system",
		"team":             team,
	})
}
