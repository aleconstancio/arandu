package service

import (
	"encoding/json"
	"time"
)

type ChatRequest struct {
	Prompt    string `json:"prompt"`
	SessionID string `json:"session_id,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	Model     string `json:"model,omitempty"`
	Provider  string `json:"provider,omitempty"`
}

type ChatResponse struct {
	SessionID  string            `json:"session_id"`
	ReplyText  string            `json:"reply_text"`
	ToolCalls  []ToolCallResult  `json:"tool_calls,omitempty"`
	Citations  []string          `json:"citations,omitempty"`
}

type ToolCallResult struct {
	Name   string          `json:"name"`
	Output json.RawMessage `json:"output"`
	Error  bool            `json:"error"`
}

type SessionInfo struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	TurnCount int       `json:"turn_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
