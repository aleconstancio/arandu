package integrations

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
	r.Post("/", h.Create)
	r.Delete("/{id}", h.Delete)
	r.Post("/{id}/enable", h.Enable)
	r.Post("/{id}/disable", h.Disable)
	r.Post("/{id}/settings", h.UpdateSettings)
	r.Post("/{id}/time", h.UpdatePostingTimes)
	r.Post("/{id}/nickname", h.UpdateNickname)
	r.Post("/{id}/project", h.UpdateProject)
	r.Get("/social/{provider}", h.GetOAuthURL)
	r.Post("/provider/{id}/connect", h.ConnectProvider)
	return r
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	integrations, err := h.repo.List(r.Context(), orgID)
	if err != nil {
		httperror.SendInternalError(w, r, "INTEGRATIONS_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	if integrations == nil {
		integrations = []Integration{}
	}
	httperror.WriteJSON(w, http.StatusOK, integrations)
}

type CreateIntegrationRequest struct {
	Provider     string  `json:"provider"`
	AccessToken  string  `json:"accessToken"`
	RefreshToken string  `json:"refreshToken"`
	ExpiresAt    *string `json:"expiresAt"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var req CreateIntegrationRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Provider == "" {
		httperror.SendError(w, "VALIDATION_ERROR", "Provider is required", http.StatusBadRequest)
		return
	}

	integration, err := h.repo.Create(r.Context(), orgID, req.Provider, req.AccessToken, req.RefreshToken, nil)
	if err != nil {
		httperror.SendInternalError(w, r, "INTEGRATION_CREATE_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusCreated, integration)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.repo.Delete(r.Context(), id); err != nil {
		httperror.SendError(w, "INTEGRATION_DELETE_FAILED", err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Enable(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.repo.Enable(r.Context(), id); err != nil {
		httperror.SendError(w, "INTEGRATION_ENABLE_FAILED", err.Error(), http.StatusNotFound)
		return
	}

	integration, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendInternalError(w, r, "INTEGRATION_FETCH_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, integration)
}

func (h *Handler) Disable(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.repo.Disable(r.Context(), id); err != nil {
		httperror.SendError(w, "INTEGRATION_DISABLE_FAILED", err.Error(), http.StatusNotFound)
		return
	}

	integration, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendInternalError(w, r, "INTEGRATION_FETCH_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, integration)
}

type UpdateSettingsRequest struct {
	Settings string `json:"settings"`
}

func (h *Handler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateSettingsRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.repo.UpdateSettings(r.Context(), id, req.Settings); err != nil {
		httperror.SendError(w, "INTEGRATION_UPDATE_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}

	integration, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendInternalError(w, r, "INTEGRATION_FETCH_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, integration)
}

type UpdatePostingTimesRequest struct {
	PostingTimes string `json:"postingTimes"`
}

func (h *Handler) UpdatePostingTimes(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdatePostingTimesRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.repo.UpdatePostingTimes(r.Context(), id, req.PostingTimes); err != nil {
		httperror.SendError(w, "INTEGRATION_UPDATE_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}

	integration, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendInternalError(w, r, "INTEGRATION_FETCH_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, integration)
}

type UpdateNicknameRequest struct {
	Nickname string `json:"nickname"`
}

func (h *Handler) UpdateNickname(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateNicknameRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.repo.UpdateNickname(r.Context(), id, req.Nickname); err != nil {
		httperror.SendError(w, "INTEGRATION_UPDATE_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}

	integration, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendInternalError(w, r, "INTEGRATION_FETCH_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, integration)
}

type UpdateProjectRequest struct {
	ProjectID *string `json:"projectId"`
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateProjectRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.repo.UpdateProject(r.Context(), id, req.ProjectID); err != nil {
		httperror.SendError(w, "INTEGRATION_UPDATE_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}

	integration, err := h.repo.Get(r.Context(), id)
	if err != nil {
		httperror.SendInternalError(w, r, "INTEGRATION_FETCH_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusOK, integration)
}

func (h *Handler) GetOAuthURL(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"url": "#" + chi.URLParam(r, "provider") + "-oauth"})
}
func (h *Handler) ConnectProvider(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "connected"})
}
