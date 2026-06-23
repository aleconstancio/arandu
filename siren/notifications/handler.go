package notifications

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/read", h.MarkRead)
	return r
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())
	rows, err := h.repo.db.QueryContext(r.Context(),
		`SELECT id, type, title, message, is_read, created_at FROM notifications WHERE organization_id = $1 ORDER BY created_at DESC LIMIT 50`, orgID,
	)
	if err != nil {
		httperror.SendInternalError(w, r, "NOTIFICATIONS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var notifications []map[string]any
	for rows.Next() {
		var id, ntype, title, message string
		var isRead bool
		var createdAt string
		if err := rows.Scan(&id, &ntype, &title, &message, &isRead, &createdAt); err != nil {
			httperror.SendInternalError(w, r, "NOTIFICATIONS_SCAN_FAILED", err, http.StatusInternalServerError)
			return
		}
		notifications = append(notifications, map[string]any{
			"id": id, "type": ntype, "title": title, "message": message, "isRead": isRead, "createdAt": createdAt,
		})
	}
	if notifications == nil {
		notifications = []map[string]any{}
	}
	httperror.WriteJSON(w, http.StatusOK, notifications)
}

func (h *Handler) MarkRead(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.IDs) > 0 {
		for _, id := range req.IDs {
			h.repo.db.ExecContext(r.Context(),
				`UPDATE notifications SET is_read = true WHERE id = $1 AND organization_id = $2 AND is_read = false`,
				id, orgID,
			)
		}
	} else {
		h.repo.db.ExecContext(r.Context(),
			`UPDATE notifications SET is_read = true WHERE organization_id = $1 AND is_read = false`, orgID,
		)
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
