package context

import (
	"fmt"
	"math"
)

const (
	// DefaultCompactionTrigger is the usage ratio that requires compaction when
	// a policy is enabled.
	DefaultCompactionTrigger = 0.85
	// DefaultCompactionTarget is the usage ratio a compaction aims for.
	DefaultCompactionTarget = 0.60
)

// Strategy names a declarative compaction technique. The package records the
// chosen strategy but does not execute it.
type Strategy string

const (
	// StrategySummarize replaces compactable content with a summary.
	StrategySummarize Strategy = "summarize"
	// StrategyTruncate removes the oldest compactable content.
	StrategyTruncate Strategy = "truncate"
	// StrategyPrune drops compactable content without replacement.
	StrategyPrune Strategy = "prune"
)

// Valid reports whether s is a defined compaction strategy.
func (s Strategy) Valid() bool {
	switch s {
	case StrategySummarize, StrategyTruncate, StrategyPrune:
		return true
	default:
		return false
	}
}

// CompactionPolicy declares when and how to compact a context. It is data only:
// the Accountant reports a CompactionDecision and leaves execution to the
// runtime.
type CompactionPolicy struct {
	// Enabled turns the policy on. The zero value is disabled.
	Enabled bool `json:"enabled"`
	// Strategy selects the technique; empty defaults to StrategySummarize.
	Strategy Strategy `json:"strategy,omitempty"`
	// TriggerRatio is the usage ratio that requires compaction, in (0, 1].
	// Zero defaults to DefaultCompactionTrigger.
	TriggerRatio float64 `json:"trigger_ratio,omitempty"`
	// TargetRatio is the usage ratio compaction should reach, in (0, TriggerRatio).
	// Zero defaults to DefaultCompactionTarget.
	TargetRatio float64 `json:"target_ratio,omitempty"`
	// Preserve lists kinds that compaction must not touch.
	Preserve []Kind `json:"preserve,omitempty"`
	// KeepRecent keeps this many recent messages verbatim.
	KeepRecent int `json:"keep_recent,omitempty"`
}

// CompactionDecision is the accountant's declarative compaction verdict.
type CompactionDecision struct {
	Required      bool     `json:"required"`
	Strategy      Strategy `json:"strategy,omitempty"`
	TriggerTokens int      `json:"trigger_tokens,omitempty"`
	TargetTokens  int      `json:"target_tokens,omitempty"`
	Preserve      []Kind   `json:"preserve,omitempty"`
	KeepRecent    int      `json:"keep_recent,omitempty"`
}

func (p CompactionPolicy) normalize() (CompactionPolicy, error) {
	if !p.Enabled {
		return CompactionPolicy{}, nil
	}

	if p.Strategy == "" {
		p.Strategy = StrategySummarize
	}
	if !p.Strategy.Valid() {
		return CompactionPolicy{}, fmt.Errorf("%w: unknown strategy %q", ErrInvalidPolicy, p.Strategy)
	}

	if p.TriggerRatio == 0 {
		p.TriggerRatio = DefaultCompactionTrigger
	}
	if math.IsNaN(p.TriggerRatio) || math.IsInf(p.TriggerRatio, 0) ||
		p.TriggerRatio <= 0 || p.TriggerRatio > 1 {
		return CompactionPolicy{}, fmt.Errorf("%w: trigger ratio %v outside (0, 1]",
			ErrInvalidPolicy, p.TriggerRatio)
	}

	if p.TargetRatio == 0 {
		p.TargetRatio = DefaultCompactionTarget
	}
	if math.IsNaN(p.TargetRatio) || math.IsInf(p.TargetRatio, 0) ||
		p.TargetRatio <= 0 || p.TargetRatio >= p.TriggerRatio {
		return CompactionPolicy{}, fmt.Errorf("%w: target ratio %v outside (0, %v)",
			ErrInvalidPolicy, p.TargetRatio, p.TriggerRatio)
	}

	if p.KeepRecent < 0 {
		return CompactionPolicy{}, fmt.Errorf("%w: negative keep recent", ErrInvalidPolicy)
	}

	preserve := make([]Kind, 0, len(p.Preserve))
	seen := make(map[Kind]struct{}, len(p.Preserve))
	for _, kind := range p.Preserve {
		if !kind.Valid() {
			return CompactionPolicy{}, fmt.Errorf("%w: unknown preserved kind %q", ErrInvalidPolicy, kind)
		}
		if _, ok := seen[kind]; ok {
			continue
		}
		seen[kind] = struct{}{}
		preserve = append(preserve, kind)
	}
	p.Preserve = preserve
	return p, nil
}

// TriggerTokens returns the token count that requires compaction for a token
// budget. It returns zero when the policy is disabled or the budget is
// unbounded.
func (p CompactionPolicy) TriggerTokens(maxTokens int) int {
	if !p.Enabled || maxTokens <= 0 {
		return 0
	}
	return int(math.Ceil(p.TriggerRatio * float64(maxTokens)))
}

// TargetTokens returns the token count compaction should reach. It returns zero
// when the policy is disabled or the budget is unbounded.
func (p CompactionPolicy) TargetTokens(maxTokens int) int {
	if !p.Enabled || maxTokens <= 0 {
		return 0
	}
	return int(math.Floor(p.TargetRatio * float64(maxTokens)))
}

// ShouldCompact reports whether used tokens require compaction for maxTokens.
func (p CompactionPolicy) ShouldCompact(usedTokens, maxTokens int) bool {
	trigger := p.TriggerTokens(maxTokens)
	return trigger > 0 && usedTokens >= trigger
}

func (p CompactionPolicy) decide(usedTokens, maxTokens int) CompactionDecision {
	if !p.Enabled || maxTokens <= 0 {
		return CompactionDecision{}
	}
	return CompactionDecision{
		Required:      usedTokens >= p.TriggerTokens(maxTokens),
		Strategy:      p.Strategy,
		TriggerTokens: p.TriggerTokens(maxTokens),
		TargetTokens:  p.TargetTokens(maxTokens),
		Preserve:      append([]Kind(nil), p.Preserve...),
		KeepRecent:    p.KeepRecent,
	}
}
