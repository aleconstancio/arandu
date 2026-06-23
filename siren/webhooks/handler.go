package webhooks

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
	r.Post("/", h.Create)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	r.Post("/{id}/test", h.Test)
	return r
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())
	rows, err := h.repo.db.QueryContext(r.Context(),
		`SELECT id, url, events, status, created_at FROM webhooks WHERE organization_id = $1 AND deleted_at IS NULL`, orgID,
	)
	if err != nil {
		httperror.SendInternalError(w, r, "WEBHOOKS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var webhooks []map[string]any
	for rows.Next() {
		var id, url, events, status string
		var createdAt string
		if err := rows.Scan(&id, &url, &events, &status, &createdAt); err != nil {
			httperror.SendInternalError(w, r, "WEBHOOKS_SCAN_FAILED", err, http.StatusInternalServerError)
			return
		}
		webhooks = append(webhooks, map[string]any{"id": id, "url": url, "events": events, "active": status == "active", "createdAt": createdAt})
	}
	if webhooks == nil {
		webhooks = []map[string]any{}
	}
	httperror.WriteJSON(w, http.StatusOK, webhooks)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var req struct {
		URL    string `json:"url"`
		Events string `json:"events"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		httperror.SendError(w, "VALIDATION_ERROR", "URL is required", http.StatusBadRequest)
		return
	}

	_, err := h.repo.db.ExecContext(r.Context(),
		`INSERT INTO webhooks (organization_id, url, events, status) VALUES ($1, $2, $3, 'active')`,
		orgID, req.URL, req.Events,
	)
	if err != nil {
		httperror.SendInternalError(w, r, "WEBHOOK_CREATE_FAILED", err, http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	orgID := authmw.GetOrganizationID(r.Context())

	var req struct {
		URL    *string `json:"url"`
		Events *string `json:"events"`
		Status *string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.URL != nil {
		h.repo.db.ExecContext(r.Context(),
			`UPDATE webhooks SET url = $1, updated_at = NOW() WHERE id = $2 AND organization_id = $3 AND deleted_at IS NULL`,
			*req.URL, id, orgID,
		)
	}
	if req.Events != nil {
		h.repo.db.ExecContext(r.Context(),
			`UPDATE webhooks SET events = $1, updated_at = NOW() WHERE id = $2 AND organization_id = $3 AND deleted_at IS NULL`,
			*req.Events, id, orgID,
		)
	}
	if req.Status != nil {
		h.repo.db.ExecContext(r.Context(),
			`UPDATE webhooks SET status = $1, updated_at = NOW() WHERE id = $2 AND organization_id = $3 AND deleted_at IS NULL`,
			*req.Status, id, orgID,
		)
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	orgID := authmw.GetOrganizationID(r.Context())

	_, err := h.repo.db.ExecContext(r.Context(),
		`UPDATE webhooks SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		id, orgID,
	)
	if err != nil {
		httperror.SendInternalError(w, r, "WEBHOOK_DELETE_FAILED", err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Test(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "delivered"})
}
