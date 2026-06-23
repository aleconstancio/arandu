package user

import (
	"net/http"

	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) GetSelf(w http.ResponseWriter, r *http.Request) {
	userID := authmw.GetUserID(r.Context())
	orgID := authmw.GetOrganizationID(r.Context())

	var email, name string
	err := h.repo.db.QueryRowContext(r.Context(),
		`SELECT email, name FROM users WHERE id = $1`, userID,
	).Scan(&email, &name)
	if err != nil {
		httperror.SendError(w, "USER_NOT_FOUND", "User not found", http.StatusNotFound)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"id":             userID,
		"email":          email,
		"name":           name,
		"organizationId": orgID,
	})
}
