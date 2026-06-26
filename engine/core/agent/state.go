package agent

import (
	"time"

	"github.com/aleconstancio/talos/engine/core/classification"
	"github.com/aleconstancio/talos/engine/core/prompt"
	"github.com/aleconstancio/talos/engine/core/persona"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

// LGPDConsent captures consent state for a pipeline run.
type LGPDConsent struct {
	HasConsent bool      `json:"has_consent"`
	Purpose    string    `json:"purpose"`
	GrantedAt  time.Time `json:"granted_at,omitempty"`
}

// OABConflict captures conflict state for a pipeline run.
type OABConflict struct {
	HasConflict   bool   `json:"has_conflict"`
	ConflictCount int    `json:"conflict_count"`
	Detail        string `json:"detail,omitempty"`
}

// AuditEntry captures a single audit event.
type AuditEntry struct {
	Stage     string         `json:"stage"`
	Event     string         `json:"event"`
	Timestamp time.Time      `json:"timestamp"`
	Data      map[string]any `json:"data,omitempty"`
}

type PipelineState struct {
	TurnID         string
	CheckpointID   string
	Input          *PipelineInput
	Context        *prompt.AssembledContext
	Persona        *persona.ResolvedPersona
	Generated      *GatewayTurnResult
	GateResult     *GaterResult
	Validation     *prompt.GroundingResult
	Classification classification.Classification
	Blocked        bool
	BlockReason    string
	Gated          bool
	GateReason     string
	Audit          []StageAudit
	Metrics        map[string]any
	LGPDConsent    *LGPDConsent  `json:"lgpd_consent,omitempty"`
	OABConflict    *OABConflict  `json:"oab_conflict,omitempty"`
	AuditTrail     []AuditEntry  `json:"audit_trail,omitempty"`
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

// Clone returns a deep copy of the pipeline state. All pointer fields are
// cloned so mutations to the copy do not affect the original.
func (s *PipelineState) Clone() *PipelineState {
	cp := *s

	// Deep copy Audit slice
	cp.Audit = make([]StageAudit, len(s.Audit))
	copy(cp.Audit, s.Audit)

	// Deep copy Metrics map
	if s.Metrics != nil {
		cp.Metrics = make(map[string]any, len(s.Metrics))
		for k, v := range s.Metrics {
			cp.Metrics[k] = v
		}
	}

	// Deep copy pointer fields (shallow clone of the pointed-to struct is
	// sufficient for our use case — we never mutate nested pointers deeply,
	// but we must not share the top-level struct pointers).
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
		// Deep copy ToolCalls slice
		if len(s.Generated.LLMCompletion.ToolCalls) > 0 {
			genCopy.LLMCompletion.ToolCalls = make([]llmiface.ToolCall, len(s.Generated.LLMCompletion.ToolCalls))
			copy(genCopy.LLMCompletion.ToolCalls, s.Generated.LLMCompletion.ToolCalls)
		}
		cp.Generated = &genCopy
	}

	// Deep copy compliance fields
	if s.LGPDConsent != nil {
		consentCopy := *s.LGPDConsent
		cp.LGPDConsent = &consentCopy
	}
	if s.OABConflict != nil {
		conflictCopy := *s.OABConflict
		cp.OABConflict = &conflictCopy
	}
	if len(s.AuditTrail) > 0 {
		cp.AuditTrail = make([]AuditEntry, len(s.AuditTrail))
		copy(cp.AuditTrail, s.AuditTrail)
	}

	return &cp
}
