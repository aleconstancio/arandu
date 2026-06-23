package video

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/httperror"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/generate", h.Generate)
	r.Get("/{id}", h.Get)
	r.Delete("/{id}", h.Delete)
	r.Get("/{id}/progress", h.GetProgress)
	return r
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	videos, err := h.repo.List(r.Context(), orgID)
	if err != nil {
		httperror.SendInternalError(w, r, "VIDEOS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	if videos == nil {
		videos = []Video{}
	}
	httperror.WriteJSON(w, http.StatusOK, videos)
}

type GenerateRequest struct {
	Subject string `json:"subject"`
	Config  string `json:"config"`
}

func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var req GenerateRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Subject == "" {
		httperror.SendError(w, "VALIDATION_ERROR", "Subject is required", http.StatusBadRequest)
		return
	}

	video, err := h.repo.Create(r.Context(), orgID, req.Subject, req.Config)
	if err != nil {
		httperror.SendInternalError(w, r, "VIDEO_CREATE_FAILED", err, http.StatusInternalServerError)
		return
	}

	// Enqueue outbox event to trigger video generation
	payload, _ := json.Marshal(map[string]string{"video_id": video.ID})
	metadata, _ := json.Marshal(map[string]string{"type": "video.generate"})
	_, _ = h.repo.db.ExecContext(r.Context(),
		`INSERT INTO outbox (type, payload, metadata) VALUES ($1, $2, $3)`,
		"video.generate", payload, metadata,
	)

	httperror.WriteJSON(w, http.StatusCreated, video)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	video, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendError(w, "VIDEO_NOT_FOUND", err.Error(), http.StatusNotFound)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, video)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.repo.Delete(r.Context(), id); err != nil {
		httperror.SendError(w, "VIDEO_DELETE_FAILED", err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetProgress(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var status string
	var progress int
	err := h.repo.db.QueryRowContext(r.Context(),
		`SELECT status, progress FROM videos WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&status, &progress)
	if err != nil {
		httperror.SendError(w, "VIDEO_NOT_FOUND", "Video not found", http.StatusNotFound)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"status":   status,
		"progress": progress,
	})
}
