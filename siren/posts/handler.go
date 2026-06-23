package posts

import (
	"encoding/json"
	"net/http"
	"time"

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
	r.Post("/", h.Create)
	r.Get("/{id}", h.Get)
	r.Put("/{id}", h.Update)
	r.Delete("/{group}", h.Delete)
	r.Put("/{id}/date", h.Reschedule)
	r.Post("/valid", h.Validate)
	r.Get("/list", h.ListFull)
	r.Get("/find-slot", h.FindSlot)
	r.Get("/{id}/statistics", h.GetStatistics)
	r.Get("/tags", h.ListTags)
	r.Post("/tags", h.CreateTag)
	return r
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var startDate, endDate *time.Time

	if s := r.URL.Query().Get("startDate"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			httperror.SendError(w, "INVALID_DATE", "Invalid startDate format, use RFC3339", http.StatusBadRequest)
			return
		}
		startDate = &t
	}
	if s := r.URL.Query().Get("endDate"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			httperror.SendError(w, "INVALID_DATE", "Invalid endDate format, use RFC3339", http.StatusBadRequest)
			return
		}
		endDate = &t
	}

	posts, err := h.repo.List(r.Context(), orgID, startDate, endDate)
	if err != nil {
		httperror.SendInternalError(w, r, "POSTS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, posts)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var req CreatePostRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Content == "" {
		httperror.SendError(w, "VALIDATION_ERROR", "Content is required", http.StatusBadRequest)
		return
	}

	post, err := h.repo.Create(r.Context(), orgID, req)
	if err != nil {
		httperror.SendInternalError(w, r, "POST_CREATE_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusCreated, post)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	post, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendError(w, "POST_NOT_FOUND", err.Error(), http.StatusNotFound)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, post)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdatePostRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.repo.Update(r.Context(), id, req); err != nil {
		httperror.SendError(w, "POST_UPDATE_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}

	post, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendInternalError(w, r, "POST_FETCH_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, post)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	group := chi.URLParam(r, "group")

	if err := h.repo.Delete(r.Context(), group); err != nil {
		httperror.SendError(w, "POST_DELETE_FAILED", err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Reschedule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var body struct {
		Date        string `json:"date"`
		PublishDate string `json:"publishDate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	dateStr := body.PublishDate
	if dateStr == "" {
		dateStr = body.Date
	}

	publishDate, err := time.Parse(time.RFC3339, dateStr)
	if err != nil {
		httperror.SendError(w, "INVALID_DATE", "Invalid date format, use RFC3339", http.StatusBadRequest)
		return
	}

	if err := h.repo.Reschedule(r.Context(), id, publishDate); err != nil {
		httperror.SendError(w, "POST_RESCHEDULE_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}

	post, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendInternalError(w, r, "POST_FETCH_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, post)
}

func (h *Handler) Validate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content       string `json:"content"`
		Provider      string `json:"provider"`
		ImageCount    int    `json:"imageCount"`
		IntegrationID string `json:"integrationId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	errors := ValidatePost(body.Content, body.Provider, body.ImageCount)
	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"valid":  len(errors) == 0,
		"errors": errors,
	})
}

func (h *Handler) ListFull(w http.ResponseWriter, r *http.Request) { h.List(w, r) }
func (h *Handler) FindSlot(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]any{"slot": nil})
}
func (h *Handler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]any{"views": 0, "engagement": 0})
}
func (h *Handler) ListTags(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode([]any{}) }
func (h *Handler) CreateTag(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name, Color string }
	json.NewDecoder(r.Body).Decode(&req)
	json.NewEncoder(w).Encode(map[string]string{"id": "tag-" + req.Name, "name": req.Name, "color": req.Color})
}
