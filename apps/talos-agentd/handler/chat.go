package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/aleconstancio/arandu/v2/apps/talos-agentd/api"
	"github.com/aleconstancio/arandu/v2/apps/talos-agentd/service"
	"github.com/aleconstancio/jatai/httperror"
)

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agent_id")
	if agentID == "" {
		agentID = "default" // backward compatibility for old routes
	}

	var req api.ChatRequest
	if err := httperror.DecodeBody(w, r, 1<<20, &req); err != nil {
		httperror.SendError(w, api.ErrCodeInvalidJSON, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Prompt == "" {
		httperror.SendError(w, api.ErrCodePromptRequired, "Prompt is required", http.StatusBadRequest)
		return
	}

	organizationID := getOrganizationID(r)
	ctx := setAgentID(r.Context(), agentID)

	resp, err := h.agent.Chat(ctx, organizationID, service.ChatRequest(req))
	if err != nil {
		h.logger.Error("chat handler error", "error", err, "organization_id", organizationID, "agent_id", agentID)
		httperror.SendInternalError(w, r, api.ErrCodeChatError, err, http.StatusInternalServerError)
		return
	}

	if h.broker != nil {
		h.broker.Broadcast(organizationID, "turn_complete", map[string]any{
			"session_id": resp.SessionID,
			"reply_text": resp.ReplyText,
			"tool_calls": resp.ToolCalls,
			"citations":  resp.Citations,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
