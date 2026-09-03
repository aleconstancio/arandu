package service

import (
	"encoding/json"

	"github.com/aleconstancio/arandu/v2/apps/talos-agentd/api"
)

// ChatRequest represents a chat request for the agent service.
type ChatRequest struct {
	Prompt    string `json:"prompt"`
	SessionID string `json:"session_id,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	Model     string `json:"model,omitempty"`
	Provider  string `json:"provider,omitempty"`
}

// ChatResponse is the response body for the chat endpoint.
type ChatResponse struct {
	SessionID  string            `json:"session_id"`
	ReplyText  string            `json:"reply_text"`
	ToolCalls  []ToolCallResult  `json:"tool_calls,omitempty"`
	Citations  []string          `json:"citations,omitempty"`
}

// SessionInfo is an alias for api.SessionInfo for backward compatibility.
type SessionInfo = api.SessionInfo

// ToolCallResult represents a tool call result.
type ToolCallResult struct {
	Name   string          `json:"name"`
	Output json.RawMessage `json:"output"`
	Error  bool            `json:"error"`
}
