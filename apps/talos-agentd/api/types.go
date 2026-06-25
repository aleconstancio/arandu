// Package api defines the request/response types for the talos-agentd REST API.
package api

import (
	"encoding/json"
	"time"
)

// ChatRequest represents the request body for the chat endpoint.
type ChatRequest struct {
	Prompt    string `json:"prompt" validate:"required"`
	SessionID string `json:"session_id,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	Model     string `json:"model,omitempty"`
	Provider  string `json:"provider,omitempty"`
}

// ChatResponse represents the response body for the chat endpoint.
type ChatResponse struct {
	SessionID string           `json:"session_id"`
	ReplyText string           `json:"reply_text"`
	ToolCalls []ToolCallResult `json:"tool_calls,omitempty"`
	Citations []string         `json:"citations,omitempty"`
}

// ToolCallResult represents the result of a tool call within a chat response.
type ToolCallResult struct {
	Name   string          `json:"name"`
	Output json.RawMessage `json:"output"`
	Error  bool            `json:"error"`
}

// SessionInfo contains metadata about a chat session.
type SessionInfo struct {
	ID        string    `json:"id"`
	TurnCount int       `json:"turn_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToolRegisterRequest represents the request body for registering a tool.
type ToolRegisterRequest struct {
	Name        string         `json:"name" validate:"required"`
	Description string         `json:"description" validate:"required"`
	Parameters  map[string]any `json:"parameters" validate:"required"`
	WebhookURL  string         `json:"webhook_url,omitempty"`
	AuthHeader  string         `json:"auth_header,omitempty"`
}

// ToolRegisterResponse represents the response body for tool registration.
type ToolRegisterResponse struct {
	Status string `json:"status"`
	Name   string `json:"name"`
}

// ToolDeleteResponse represents the response body for tool deletion.
type ToolDeleteResponse struct {
	Status string `json:"status"`
	Name   string `json:"name"`
}

// HealthStatus represents the health check response.
type HealthStatus struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}
