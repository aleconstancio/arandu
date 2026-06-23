package user

import (
	"database/sql"

	"github.com/go-chi/chi/v5"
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
	r.Get("/self", h.GetSelf)
	r.Get("/personal", h.GetPersonal)
	r.Post("/personal", h.UpdatePersonal)
	r.Post("/change-org", h.ChangeOrg)
	r.Get("/subscription", h.GetSubscription)
	r.Get("/subscription/tiers", h.GetTiers)
	return r
}
