package user

import (
	"net/http"

	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) GetSelf(w http.ResponseWriter, r *http.Request) {
	userID := authmw.GetUserID(r.Context())
	orgID := authmw.GetOrganizationID(r.Context())

	var email, name, createdAt string
	err := h.repo.db.QueryRowContext(r.Context(),
		`SELECT email, name, created_at::text FROM users WHERE id = $1`, userID,
	).Scan(&email, &name, &createdAt)
	if err != nil {
		httperror.SendError(w, "USER_NOT_FOUND", "User not found", http.StatusNotFound)
		return
	}

	var tier string
	h.repo.db.QueryRowContext(r.Context(),
		`SELECT COALESCE(tier, 'FREE') FROM subscriptions WHERE organization_id = $1 AND deleted_at IS NULL`, orgID,
	).Scan(&tier)
	if tier == "" {
		tier = "FREE"
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"id":             userID,
		"email":          email,
		"name":           name,
		"tier":           tier,
		"organizationId": orgID,
		"createdAt":      createdAt,
		"updatedAt":      createdAt,
	})
}
