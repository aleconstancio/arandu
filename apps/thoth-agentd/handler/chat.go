package handler

import (
	"encoding/json"
	"net/http"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"

	"github.com/aleconstancio/thoth/apps/thoth-agentd/service"
)

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	tenantID := authmw.GetTenantID(r.Context())
	if tenantID == "" {
		http.Error(w, `{"code":"TENANT_REQUIRED","message":"Tenant ID not found"}`, http.StatusUnauthorized)
		return
	}

	var req service.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"code":"INVALID_JSON","message":"Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Prompt == "" {
		http.Error(w, `{"code":"PROMPT_REQUIRED","message":"Prompt is required"}`, http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	resp, err := h.agent.Chat(ctx, req)
	if err != nil {
		h.logger.Error("chat handler error", "error", err, "tenant_id", tenantID)
		http.Error(w, `{"code":"CHAT_ERROR","message":"Failed to process chat request"}`, http.StatusInternalServerError)
		return
	}

	if h.broker != nil {
		h.broker.Broadcast(tenantID, "turn_complete", map[string]any{
			"session_id": resp.SessionID,
			"reply_text": resp.ReplyText,
			"tool_calls": resp.ToolCalls,
			"citations":  resp.Citations,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
