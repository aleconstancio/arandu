package user

import (
	"net/http"

	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) GetPersonal(w http.ResponseWriter, r *http.Request) {
	userID := authmw.GetUserID(r.Context())

	var email, name, bio, timezone string
	err := h.repo.db.QueryRowContext(r.Context(),
		`SELECT email, name, COALESCE(bio, ''), COALESCE(timezone, 'UTC') FROM users WHERE id = $1`, userID,
	).Scan(&email, &name, &bio, &timezone)
	if err != nil {
		httperror.SendError(w, "USER_NOT_FOUND", "User not found", http.StatusNotFound)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"id":       userID,
		"email":    email,
		"name":     name,
		"bio":      bio,
		"timezone": timezone,
	})
}

func (h *Handler) UpdatePersonal(w http.ResponseWriter, r *http.Request) {
	userID := authmw.GetUserID(r.Context())

	var req struct {
		Name     *string `json:"name"`
		Bio      *string `json:"bio"`
		Timezone *string `json:"timezone"`
	}
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name != nil {
		h.repo.db.ExecContext(r.Context(), `UPDATE users SET name = $1, updated_at = NOW() WHERE id = $2`, *req.Name, userID)
	}
	if req.Bio != nil {
		h.repo.db.ExecContext(r.Context(), `UPDATE users SET bio = $1, updated_at = NOW() WHERE id = $2`, *req.Bio, userID)
	}
	if req.Timezone != nil {
		h.repo.db.ExecContext(r.Context(), `UPDATE users SET timezone = $1, updated_at = NOW() WHERE id = $2`, *req.Timezone, userID)
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
