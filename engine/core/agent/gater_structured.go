package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aleconstancio/talos/engine/core/context"
	"github.com/aleconstancio/talos/behavior/persona"
)

// GateMetadata holds structured gate decision fields.
type GateMetadata struct {
	SocialFrame      string  `json:"social_frame"`
	InvitationSignal bool    `json:"invitation_signal"`
	AdditiveValue    string  `json:"additive_value"`
	InterruptionRisk float64 `json:"interruption_risk"`
	ThinkingLedger   string  `json:"thinking_ledger"`
	ReasonCode       string  `json:"reason_code"`
	Confidence       float64 `json:"confidence"`
}

// StructuredGaterFn is a function-based gater that returns rich metadata.
type StructuredGaterFn func(ctx context.Context, input *PipelineInput, assembled *maat.AssembledContext, persona *minotaur.ResolvedPersona) (*GaterResult, error)

func (f StructuredGaterFn) ShouldProceed(ctx context.Context, input *PipelineInput, assembled *maat.AssembledContext, persona *minotaur.ResolvedPersona) (*GaterResult, error) {
	return f(ctx, input, assembled, persona)
}

// NewPermissiveGater creates a gater that always approves.
func NewPermissiveGater() Gater {
	return StructuredGaterFn(func(_ context.Context, _ *PipelineInput, _ *maat.AssembledContext, _ *minotaur.ResolvedPersona) (*GaterResult, error) {
		return &GaterResult{ShouldProceed: true, Reason: "permissive"}, nil
	})
}

// ParseGateMetadata extracts GateMetadata from a GaterResult.
func ParseGateMetadata(result *GaterResult) (*GateMetadata, error) {
	if result == nil || result.Metadata == nil {
		return nil, fmt.Errorf("no metadata in gate result")
	}
	raw, err := json.Marshal(result.Metadata)
	if err != nil {
		return nil, err
	}
	var meta GateMetadata
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}
