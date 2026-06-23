package user

import (
	"encoding/json"
	"net/http"

	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) ChangeOrg(w http.ResponseWriter, r *http.Request) {
	userID := authmw.GetUserID(r.Context())

	var req struct {
		OrganizationID string `json:"organizationId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.OrganizationID == "" {
		httperror.SendError(w, "VALIDATION_ERROR", "organizationId is required", http.StatusBadRequest)
		return
	}

	// Verify user is in the org
	var exists bool
	err := h.repo.db.QueryRowContext(r.Context(),
		`SELECT EXISTS(SELECT 1 FROM user_organizations WHERE user_id = $1 AND organization_id = $2)`,
		userID, req.OrganizationID,
	).Scan(&exists)
	if err != nil || !exists {
		httperror.SendError(w, "FORBIDDEN", "Not a member of this organization", http.StatusForbidden)
		return
	}

	// Update default org in user preferences
	_, err = h.repo.db.ExecContext(r.Context(),
		`INSERT INTO user_preferences (user_id, key, value) VALUES ($1, 'activeOrg', $2)
		 ON CONFLICT (user_id, key) DO UPDATE SET value = $2`,
		userID, req.OrganizationID,
	)
	if err != nil {
		httperror.SendInternalError(w, r, "CHANGE_ORG_FAILED", err, http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
