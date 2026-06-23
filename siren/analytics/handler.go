package analytics

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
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
	r.Get("/{integrationId}", h.GetAnalytics)
	return r
}

func (h *Handler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	integrationID := chi.URLParam(r, "integrationId")
	days, _ := strconv.Atoi(r.URL.Query().Get("date"))
	if days == 0 {
		days = 30
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"integrationId": integrationID,
		"days":          days,
		"metrics": []map[string]any{
			{"label": "Followers", "value": 0, "change": "0%", "positive": true},
			{"label": "Engagement Rate", "value": "0%", "change": "0%", "positive": true},
			{"label": "Impressions", "value": 0, "change": "0%", "positive": true},
			{"label": "Reach", "value": 0, "change": "0%", "positive": true},
		},
	})
}
