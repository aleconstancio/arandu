package session

import (
	"time"

	"github.com/urupedev/arandu/v2/domain"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCompleted Status = "completed"
	StatusError     Status = "error"
)

type Session struct {
	ID               string                 `json:"id"`
	OrganizationID   string                 `json:"organization_id"`
	UserID           string                 `json:"user_id,omitempty"`
	Title            string                 `json:"title,omitempty"`
	Pinned           bool                   `json:"pinned,omitempty"`
	Archived         bool                   `json:"archived,omitempty"`
	Metadata         map[string]any         `json:"metadata,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	Turns            []Turn                 `json:"turns"`
	Status           Status                 `json:"status"`
	PromptTokens     int64                  `json:"prompt_tokens"`
	CompletionTokens int64                  `json:"completion_tokens"`
	Cost             float64                `json:"cost"`
	SummaryMessageID string                 `json:"summary_message_id,omitempty"`
}

type SessionUpdates struct {
	Title    *string
	Pinned   *bool
	Archived *bool
	Status   *Status
	Metadata map[string]any
}

type Turn struct {
	ID          string              `json:"id"`
	Role        string              `json:"role"`
	Content     string              `json:"content"`
	ToolCalls   []domain.ToolCall   `json:"tool_calls,omitempty"`
	ToolResults []domain.ToolResult `json:"tool_results,omitempty"`
	Timestamp   time.Time           `json:"timestamp"`
}
