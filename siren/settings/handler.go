package settings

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
	r.Get("/", h.Get)
	r.Put("/", h.Update)
	r.Post("/team/invite", h.InviteMember)
	r.Delete("/team/{id}", h.RemoveMember)
	return r
}
