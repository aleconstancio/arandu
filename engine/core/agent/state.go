package agent

import (
	"time"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt"
)

type PipelineState struct {
	TurnID         string
	CheckpointID   string
	Input          *PipelineInput
	Context        *prompt.AssembledContext
	Persona        *domain.ResolvedPersona
	Generated      *GatewayTurnResult
	GateResult     *GateResult
	Validation     *prompt.GroundingResult
	Classification domain.Classification
	Blocked        bool
	BlockReason    string
	Gated          bool
	GateReason     string
	Audit          []StageAudit
	Metrics        map[string]any
}

type StageAudit struct {
	Stage    string
	Duration time.Duration
	Error    error
}

// Clone returns a deep copy of the pipeline state.
func (s *PipelineState) Clone() *PipelineState {
	cp := *s

	cp.Audit = make([]StageAudit, len(s.Audit))
	copy(cp.Audit, s.Audit)

	if s.Metrics != nil {
		cp.Metrics = make(map[string]any, len(s.Metrics))
		for k, v := range s.Metrics {
			cp.Metrics[k] = v
		}
	}

	if s.Input != nil {
		inputCopy := *s.Input
		cp.Input = &inputCopy
	}
	if s.Persona != nil {
		personaCopy := *s.Persona
		cp.Persona = &personaCopy
	}
	if s.GateResult != nil {
		gateCopy := *s.GateResult
		cp.GateResult = &gateCopy
	}
	if s.Generated != nil {
		genCopy := *s.Generated
		if len(s.Generated.Completion.ToolCalls) > 0 {
			genCopy.Completion.ToolCalls = make([]domain.ToolCall, len(s.Generated.Completion.ToolCalls))
			copy(genCopy.Completion.ToolCalls, s.Generated.Completion.ToolCalls)
		}
		cp.Generated = &genCopy
	}

	return &cp
}
