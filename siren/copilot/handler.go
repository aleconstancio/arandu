package copilot

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

type Handler struct {
	runner AgentRunner
}

type AgentRunner interface {
	Run(ctx context.Context, orgID string, message string) (string, error)
}

func NewHandler(runner AgentRunner) *Handler {
	return &Handler{runner: runner}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/agent", h.AgentChat)
	r.Post("/chat", h.Chat)
	r.Get("/list", h.ListThreads)
	r.Get("/{id}/list", h.GetThreadMessages)
	return r
}

type AgentRequest struct {
	Message  string `json:"message"`
	ThreadID string `json:"threadId,omitempty"`
}

type AgentResponse struct {
	Content string `json:"content"`
}

func (h *Handler) AgentChat(w http.ResponseWriter, r *http.Request) {
	var req AgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		httperror.SendError(w, "VALIDATION_ERROR", "Message is required", http.StatusBadRequest)
		return
	}

	orgID := authmw.GetOrganizationID(r.Context())

	response, err := h.runner.Run(r.Context(), orgID, req.Message)
	if err != nil {
		httperror.SendInternalError(w, r, "AGENT_FAILED", err, http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, AgentResponse{Content: response})
}

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	h.AgentChat(w, r)
}

func (h *Handler) ListThreads(w http.ResponseWriter, r *http.Request) {
	httperror.WriteJSON(w, http.StatusOK, map[string]any{"threads": []any{}})
}

func (h *Handler) GetThreadMessages(w http.ResponseWriter, r *http.Request) {
	httperror.WriteJSON(w, http.StatusOK, map[string]any{"messages": []any{}})
}
