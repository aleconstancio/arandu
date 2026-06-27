package agent

import (
	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/core/prompt"
)

// PipelineInput is the normalized input after ingestion.
type PipelineInput = domain.PipelineInput

// TurnResult captures the full output of a pipeline run.
// This extends domain.TurnResult with prompt-specific fields (Assembled, Validation)
// that are only available when the pipeline uses the prompt context engine.
type TurnResult struct {
	Input          *PipelineInput                `json:"input"`
	Classification domain.Classification `json:"classification,omitempty"`
	Persona        *domain.ResolvedPersona      `json:"persona,omitempty"`
	Gate           *GateResult                   `json:"gate,omitempty"`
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

// GateResult captures the outcome of the gate step.
type GateResult = domain.GateResult

// GaterResult is a backward-compat alias for GateResult.
type GaterResult = GateResult
