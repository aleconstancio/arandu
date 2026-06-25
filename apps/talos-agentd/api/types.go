// Package api defines the request/response types for the talos-agentd REST API.
package api

import (
	"time"
)

// ChatRequest represents the request body for the chat endpoint.
type ChatRequest struct {
	Prompt    string `json:"prompt"`
	SessionID string `json:"session_id,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	Model     string `json:"model,omitempty"`
	Provider  string `json:"provider,omitempty"`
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
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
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
