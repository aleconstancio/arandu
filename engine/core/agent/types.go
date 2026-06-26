package agent

import (
	"github.com/aleconstancio/talos/engine/core/classification"
	"github.com/aleconstancio/talos/engine/core/prompt"
	"github.com/aleconstancio/talos/engine/core/persona"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

// PipelineInput is the normalized input after ingestion.
type PipelineInput struct {
	TurnID        string            `json:"turn_id"`
	OrganizationID      string            `json:"organization_id"`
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

// ResponsePlan is the structured output of the Generator stage.
type ResponsePlan struct {
	Reasoning    []ReasoningStep      `json:"reasoning,omitempty"`
	ResponseText string               `json:"response_text"`
	ToolCalls    []llmiface.ToolCall  `json:"tool_calls,omitempty"`
	MemoryOps    []MemoryOp           `json:"memory_ops,omitempty"`
	Citations    []string             `json:"citations,omitempty"`
	Meta         map[string]any       `json:"meta,omitempty"`
}

// MemoryOp describes a memory operation the agent wants to perform.
type MemoryOp struct {
	Op    string `json:"op"`
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

// TurnResult captures the full output of a pipeline run.
type TurnResult struct {
	Input            *PipelineInput                `json:"input"`
	Classification   classification.Classification `json:"classification,omitempty"`
	Persona          *persona.ResolvedPersona        `json:"persona,omitempty"`
	Gate             *GaterResult                  `json:"gate,omitempty"`
	Generated        *GatewayTurnResult            `json:"generated,omitempty"`
	Assembled        *prompt.AssembledContext         `json:"assembled,omitempty"`
	Validation       *prompt.GroundingResult         `json:"validation,omitempty"`
	Learning         *LearningResult               `json:"learning,omitempty"`
	Blocked          bool                          `json:"blocked"`
	BlockReason      string                        `json:"block_reason,omitempty"`
	Gated            bool                          `json:"gated"`
	GateReason       string                        `json:"gate_reason,omitempty"`
}

// GatewayTurnResult is the output of the Generator stage.
type GatewayTurnResult struct {
	ReplyText          string                `json:"reply_text"`
	SuggestedReactions []string              `json:"suggested_reactions,omitempty"`
	InternalMonologue  string                `json:"internal_monologue,omitempty"`
	GroundingLedger    []string              `json:"grounding_ledger,omitempty"`
	StanceUpdates      []string              `json:"stance_updates,omitempty"`
	LLMCompletion      llmiface.Completion   `json:"llm_completion,omitempty"`
	ResponsePlan       *ResponsePlan         `json:"response_plan,omitempty"`
}

type LearningResult struct {
	BudgetLogged    bool              `json:"budget_logged"`
	ChannelID       string            `json:"channel_id,omitempty"`
	StanceUpdates   []string          `json:"stance_updates,omitempty"`
	PersonaAdjust   map[string]string `json:"persona_adjust,omitempty"`
	Classification  string            `json:"classification,omitempty"`
	LearningSummary string            `json:"learning_summary,omitempty"`
}

// GaterResult captures the outcome of the gate step.
type GaterResult struct {
	ShouldProceed bool           `json:"should_proceed"`
	Reason        string         `json:"reason,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}
