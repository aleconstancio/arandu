package agent

import (
	"time"

	"github.com/aleconstancio/thoth/go-libs/intelligence"
	"github.com/aleconstancio/thoth/go-libs/maat"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

type PipelineState struct {
	TurnID         string
	CheckpointID   string
	Input          *PipelineInput
	Context        *maat.AssembledContext
	Persona        *persona.ResolvedPersona
	Generated      *GatewayTurnResult
	GateResult     *GaterResult
	Validation     *maat.GroundingResult
	Classification intelligence.DetailedClassification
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

func (s *PipelineState) StageAuditFor(name string) *StageAudit {
	for i := range s.Audit {
		if s.Audit[i].Stage == name {
			return &s.Audit[i]
		}
	}
	return nil
}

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
	return &cp
}
