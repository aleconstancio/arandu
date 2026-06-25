package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/aleconstancio/talos/apps/talos-agentd/api"
	"github.com/aleconstancio/talos/apps/talos-agentd/service"
	"github.com/aleconstancio/minos/httperror"
)

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agent_id")
	if agentID == "" {
		agentID = "default" // backward compatibility for old routes
	}

	var req api.ChatRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	if req.Prompt == "" {
		writeJSONError(w, http.StatusBadRequest, "PROMPT_REQUIRED", "Prompt is required")
		return
	}

	organizationID := getOrganizationID(r)
	ctx := setAgentID(r.Context(), agentID)

	resp, err := h.agent.Chat(ctx, organizationID, service.ChatRequest(req))
	if err != nil {
		h.logger.Error("chat handler error", "error", err, "organization_id", organizationID, "agent_id", agentID)
		writeJSONError(w, http.StatusInternalServerError, "CHAT_ERROR", "Failed to process chat request")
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
