package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt"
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
type StructuredGaterFn func(ctx context.Context, input *PipelineInput, assembled *prompt.AssembledContext, p *domain.ResolvedPersona) (*GateResult, error)

func (f StructuredGaterFn) ShouldProceed(ctx context.Context, input *PipelineInput, assembled *prompt.AssembledContext, p *domain.ResolvedPersona) (*GateResult, error) {
	return f(ctx, input, assembled, p)
}

// NewPermissiveGater creates a gater that always approves.
func NewPermissiveGater() Gater {
	return StructuredGaterFn(func(_ context.Context, _ *PipelineInput, _ *prompt.AssembledContext, _ *domain.ResolvedPersona) (*GateResult, error) {
		return &GateResult{ShouldProceed: true, Reason: "permissive"}, nil
	})
}

// ParseGateMetadata extracts GateMetadata from a GateResult.
func ParseGateMetadata(result *GateResult) (*GateMetadata, error) {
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
