package agent

import (
	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/intelligence"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

// PipelineInput is the normalized input after ingestion.
type PipelineInput struct {
	TurnID        string            `json:"turn_id"`
	ParticipantID string            `json:"participant_id"`
	ChannelID     string            `json:"channel_id"`
	Content       string            `json:"content"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	RawPayload    any               `json:"raw_payload,omitempty"`
}

// TurnResult captures the full output of a pipeline run.
type TurnResult struct {
	Input          *PipelineInput                `json:"input"`
	Classification *intelligence.Classification  `json:"classification,omitempty"`
	Persona        *persona.ResolvedPersona      `json:"persona,omitempty"`
	Gate           *GaterResult                  `json:"gate,omitempty"`
	Generated      *GatewayTurnResult            `json:"generated,omitempty"`
	Assembled      AssembledContext              `json:"assembled,omitempty"`
	Validation     GroundingResult               `json:"validation,omitempty"`
	Learning       *LearningResult               `json:"learning,omitempty"`
	Blocked        bool                          `json:"blocked"`
	Gated          bool                          `json:"gated"`
	GateReason     string                        `json:"gate_reason,omitempty"`
}

type GatewayTurnResult struct {
	ReplyText          string                `json:"reply_text"`
	SuggestedReactions []string              `json:"suggested_reactions,omitempty"`
	InternalMonologue  string                `json:"internal_monologue,omitempty"`
	GroundingLedger    []string              `json:"grounding_ledger,omitempty"`
	StanceUpdates      []string              `json:"stance_updates,omitempty"`
	LLMCompletion      gateway.LLMCompletion `json:"llm_completion,omitempty"`
}

type LearningResult struct {
	BudgetLogged bool `json:"budget_logged"`
}

// GaterResult captures the outcome of the gate step.
type GaterResult struct {
	ShouldProceed bool           `json:"should_proceed"`
	Reason        string         `json:"reason,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}
