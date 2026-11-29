package llm

import (
	"context"

	"github.com/aleconstancio/arandu"
)

// Tier classifies model cost and reasoning capability for economic routing.
type Tier string

// Model economic tiers.
const (
	TierLocal     Tier = "local"
	TierFast      Tier = "fast"
	TierStandard  Tier = "standard"
	TierReasoning Tier = "reasoning"
	TierDecider   Tier = "decider"
)

// ProviderConfig holds credentials and endpoint configuration for an LLM provider.
type ProviderConfig struct {
	Name    string      `yaml:"name" json:"name"`
	Type    string      `yaml:"type" json:"type"` // "openai-compat", "gemini"
	BaseURL string      `yaml:"base_url" json:"base_url"`
	APIKey  string      `yaml:"api_key,omitempty" json:"api_key,omitempty"`
	Models  []ModelSpec `yaml:"models,omitempty" json:"models,omitempty"`
}

// ModelSpec describes capabilities and integer micro-cent pricing of a model.
type ModelSpec struct {
	ID                string `yaml:"id" json:"id"`
	Provider          string `yaml:"provider" json:"provider"`
	Tier              Tier   `yaml:"tier" json:"tier"`
	ContextWindow     int    `yaml:"context_window" json:"context_window"`
	MaxOutputTokens   int    `yaml:"max_output_tokens,omitempty" json:"max_output_tokens,omitempty"`
	CanReason         bool   `yaml:"can_reason,omitempty" json:"can_reason,omitempty"`
	CanCallTools      bool   `yaml:"can_call_tools,omitempty" json:"can_call_tools,omitempty"`
	CostPer1MInMicro  int64  `yaml:"cost_per_1m_in_micro,omitempty" json:"cost_per_1m_in_micro,omitempty"`
	CostPer1MOutMicro int64  `yaml:"cost_per_1m_out_micro,omitempty" json:"cost_per_1m_out_micro,omitempty"`
}

// EstimateCostMicroCents calculates estimated cost in integer micro-cents.
func (s ModelSpec) EstimateCostMicroCents(inputTokens, outputTokens int) int64 {
	in := (int64(inputTokens) * s.CostPer1MInMicro) / 1_000_000
	out := (int64(outputTokens) * s.CostPer1MOutMicro) / 1_000_000
	return in + out
}

// Factory constructs an arandu.StreamModel from ProviderConfig.
type Factory func(cfg ProviderConfig) (arandu.StreamModel, error)

// RouteRequest selects a registered model by tier, explicit ID, or task category.
type RouteRequest struct {
	Tier             Tier
	ModelID          string
	Category         string
	RequireTools     bool
	RequireReasoning bool
	MaxCostMicro     int64
	EstimatedTokens  int
}

// RoutedModel is the selected model and its metadata.
type RoutedModel struct {
	Spec  ModelSpec
	Model arandu.StreamModel
}

// CompleteWithFallback tries models in order until one succeeds or context cancels.
func CompleteWithFallback(ctx context.Context, models []arandu.Model, req arandu.CompletionRequest) (arandu.Completion, error) {
	var lastErr error
	for _, m := range models {
		if ctx.Err() != nil {
			return arandu.Completion{}, ctx.Err()
		}
		resp, err := m.Complete(ctx, req)
		if err == nil {
			return resp, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		return arandu.Completion{}, arandu.ErrNotFound
	}
	return arandu.Completion{}, lastErr
}
