package admin

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/aleconstancio/talos/infra/auth"
	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/httperror"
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
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := auth.ClaimsFromContext(r.Context())
			if claims == nil || !claims.IsSuperAdmin {
				if authmw.GetRole(r.Context()) != "super_admin" {
					httperror.SendError(w, "FORBIDDEN", "Super admin access required", http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	})
	r.Get("/stats", h.Stats)
	return r
}

type StatsResponse struct {
	TotalUsers         int `json:"totalUsers"`
	TotalOrganizations int `json:"totalOrganizations"`
	TotalPosts         int `json:"totalPosts"`
	TotalVideos        int `json:"totalVideos"`
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	var stats StatsResponse
	h.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM users`).Scan(&stats.TotalUsers)
	h.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM organizations`).Scan(&stats.TotalOrganizations)
	h.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM posts WHERE deleted_at IS NULL`).Scan(&stats.TotalPosts)
	h.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM videos WHERE deleted_at IS NULL`).Scan(&stats.TotalVideos)
	httperror.WriteJSON(w, http.StatusOK, stats)
}
