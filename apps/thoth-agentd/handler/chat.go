package handler

import (
	"encoding/json"
	"net/http"

	"github.com/aleconstancio/thoth/apps/thoth-agentd/service"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	var req service.ChatRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	if req.Prompt == "" {
		writeJSONError(w, http.StatusBadRequest, "PROMPT_REQUIRED", "Prompt is required")
		return
	}

	organizationID := getOrganizationID(r)
	ctx := r.Context()

	resp, err := h.agent.Chat(ctx, organizationID, req)
	if err != nil {
		h.logger.Error("chat handler error", "error", err, "organization_id", organizationID)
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
