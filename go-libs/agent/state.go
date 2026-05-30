package agent

import "time"

type PipelineState struct {
	TurnID      string
	Input       *PipelineInput
	Context     AssembledContext
	Persona     any
	Generated   *GatewayTurnResult
	Grounding   GroundingResult
	MemoryOps   []MemoryOp
	Blocked     bool
	BlockReason string
	Audit       []StageAudit
	Metrics     map[string]any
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
