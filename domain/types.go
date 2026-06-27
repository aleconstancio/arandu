// Package domain defines pure domain types for the Talos framework.
// These types have no dependencies on infrastructure or provider packages.
package domain

import (
	"time"

	"github.com/aleconstancio/talos/engine/core/classification"
	"github.com/aleconstancio/talos/engine/core/persona"
)

// PipelineInput is the normalized input after ingestion.
type PipelineInput struct {
	TurnID        string            `json:"turn_id"`
	OrganizationID string          `json:"organization_id"`
	ParticipantID string            `json:"participant_id"`
	ChannelID     string            `json:"channel_id"`
	Content       string            `json:"content"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	RawPayload    any               `json:"raw_payload,omitempty"`
}

// ReasoningStep captures one step of the agent's internal reasoning.
type ReasoningStep struct {
	Label   string `json:"label"`
	Content string `json:"content"`
}

// MemoryOp describes a memory operation the agent wants to perform.
type MemoryOp struct {
	Op    string `json:"op"`
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

// GaterResult captures the outcome of the gate step.
type GaterResult struct {
	ShouldProceed bool           `json:"should_proceed"`
	Reason        string         `json:"reason,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

// ToolCall represents a tool call from the LLM.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall holds the name and serialized arguments of a tool call.
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ToolResult represents the result of executing a tool.
type ToolResult struct {
	Content any    `json:"content"`
	IsError bool   `json:"is_error,omitempty"`
}

// Completion represents the result of an LLM completion.
type Completion struct {
	Text         string     `json:"text"`
	ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
	FinishReason string     `json:"finish_reason,omitempty"`
	Usage        *Usage     `json:"usage,omitempty"`
}

// Usage reports token consumption from an LLM call.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ResponsePlan is the structured output of the Generator stage.
type ResponsePlan struct {
	Reasoning    []ReasoningStep      `json:"reasoning,omitempty"`
	ResponseText string               `json:"response_text"`
	ToolCalls    []ToolCall           `json:"tool_calls,omitempty"`
	MemoryOps    []MemoryOp           `json:"memory_ops,omitempty"`
	Citations    []string             `json:"citations,omitempty"`
	Meta         map[string]any       `json:"meta,omitempty"`
}

// GatewayTurnResult is the output of the Generator stage.
type GatewayTurnResult struct {
	ReplyText          string                `json:"reply_text"`
	SuggestedReactions []string              `json:"suggested_reactions,omitempty"`
	InternalMonologue  string                `json:"internal_monologue,omitempty"`
	GroundingLedger    []string              `json:"grounding_ledger,omitempty"`
	StanceUpdates      []string              `json:"stance_updates,omitempty"`
	Completion         Completion            `json:"completion,omitempty"`
	ResponsePlan       *ResponsePlan         `json:"response_plan,omitempty"`
}

// LearningResult captures the learning outcome from a pipeline run.
type LearningResult struct {
	BudgetLogged    bool              `json:"budget_logged"`
	ChannelID       string            `json:"channel_id,omitempty"`
	StanceUpdates   []string          `json:"stance_updates,omitempty"`
	PersonaAdjust   map[string]string `json:"persona_adjust,omitempty"`
	Classification  string            `json:"classification,omitempty"`
	LearningSummary string            `json:"learning_summary,omitempty"`
}

// TurnResult captures the full output of a pipeline run.
type TurnResult struct {
	Input          *PipelineInput                `json:"input"`
	Classification classification.Classification `json:"classification,omitempty"`
	Persona        *persona.ResolvedPersona      `json:"persona,omitempty"`
	Gate           *GaterResult                  `json:"gate,omitempty"`
	Generated      *GatewayTurnResult            `json:"generated,omitempty"`
	Learning       *LearningResult               `json:"learning,omitempty"`
	Blocked        bool                          `json:"blocked"`
	BlockReason    string                        `json:"block_reason,omitempty"`
	Gated          bool                          `json:"gated"`
	GateReason     string                        `json:"gate_reason,omitempty"`
}

// SessionTurn represents a single turn in a conversation session.
type SessionTurn struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// Session represents a conversation session.
type Session struct {
	ID        string       `json:"id"`
	Turns     []SessionTurn `json:"turns"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}
