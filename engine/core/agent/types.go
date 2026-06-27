package agent

import (
	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/core/classification"
	"github.com/aleconstancio/talos/engine/core/prompt"
	"github.com/aleconstancio/talos/engine/core/persona"
)

// PipelineInput is the normalized input after ingestion.
type PipelineInput = domain.PipelineInput

// ReasoningStep captures one step of the agent's internal reasoning.
type ReasoningStep = domain.ReasoningStep

// ResponsePlan is the structured output of the Generator stage.
type ResponsePlan = domain.ResponsePlan

// MemoryOp describes a memory operation the agent wants to perform.
type MemoryOp = domain.MemoryOp

// TurnResult captures the full output of a pipeline run.
type TurnResult struct {
	Input          *PipelineInput                `json:"input"`
	Classification classification.Classification `json:"classification,omitempty"`
	Persona        *persona.ResolvedPersona      `json:"persona,omitempty"`
	Gate           *GaterResult                  `json:"gate,omitempty"`
	Generated      *GatewayTurnResult            `json:"generated,omitempty"`
	Assembled      *prompt.AssembledContext       `json:"assembled,omitempty"`
	Validation     *prompt.GroundingResult       `json:"validation,omitempty"`
	Learning       *LearningResult               `json:"learning,omitempty"`
	Blocked        bool                          `json:"blocked"`
	BlockReason    string                        `json:"block_reason,omitempty"`
	Gated          bool                          `json:"gated"`
	GateReason     string                        `json:"gate_reason,omitempty"`
}

// GatewayTurnResult is the output of the Generator stage.
type GatewayTurnResult = domain.GatewayTurnResult

// LearningResult captures the learning outcome from a pipeline run.
type LearningResult = domain.LearningResult

// GaterResult captures the outcome of the gate step.
type GaterResult = domain.GaterResult
