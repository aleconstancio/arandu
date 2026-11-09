package context

import (
	"fmt"
	"math"
	"sort"
)

// DefaultWarnAt is the default warning threshold when a budget sets a limit but
// no explicit thresholds.
const DefaultWarnAt = 0.80

// Status is the budget verdict for a context snapshot.
type Status string

const (
	// StatusOK means usage is below every warning threshold and the budget.
	StatusOK Status = "ok"
	// StatusWarning means at least one warning threshold was crossed but the
	// hard limit is not reached.
	StatusWarning Status = "warning"
	// StatusStop means a hard limit is reached. The caller must not issue
	// further model calls for the run until usage is reduced or the budget is
	// raised.
	StatusStop Status = "stop"
)

// WarningKind names the budget dimension a warning belongs to.
type WarningKind string

const (
	// WarningTokens reports a token threshold crossing.
	WarningTokens WarningKind = "tokens"
	// WarningCost reports a cost threshold crossing.
	WarningCost WarningKind = "cost"
)

// Budget declares the token and cost limits for one run. A zero limit means the
// dimension is unbounded. WarnAt holds ratios in (0, 1]; a nil slice defaults to
// DefaultWarnAt whenever a limit is set.
type Budget struct {
	MaxTokens    int       `json:"max_tokens,omitempty"`
	MaxCostCents int64     `json:"max_cost_cents,omitempty"`
	WarnAt       []float64 `json:"warn_at,omitempty"`
}

// Warning reports one crossed threshold.
type Warning struct {
	Kind      WarningKind `json:"kind"`
	Threshold float64     `json:"threshold"`
	Used      int64       `json:"used"`
	Limit     int64       `json:"limit"`
}

func (b Budget) normalize() (Budget, error) {
	if b.MaxTokens < 0 {
		return Budget{}, fmt.Errorf("%w: negative max tokens", ErrInvalidBudget)
	}
	if b.MaxCostCents < 0 {
		return Budget{}, fmt.Errorf("%w: negative max cost", ErrInvalidBudget)
	}

	warnAt := append([]float64(nil), b.WarnAt...)
	if len(warnAt) == 0 && (b.MaxTokens > 0 || b.MaxCostCents > 0) {
		warnAt = []float64{DefaultWarnAt}
	}
	for _, threshold := range warnAt {
		if math.IsNaN(threshold) || math.IsInf(threshold, 0) ||
			threshold <= 0 || threshold > 1 {
			return Budget{}, fmt.Errorf("%w: warning threshold %v outside (0, 1]",
				ErrInvalidBudget, threshold)
		}
	}
	sort.Float64s(warnAt)
	warnAt = dedupeFloats(warnAt)

	b.WarnAt = warnAt
	return b, nil
}

func (b Budget) evaluate(usedTokens int, costCents int64) (Status, []Warning) {
	status := StatusOK
	var warnings []Warning

	if b.MaxTokens > 0 {
		ratio := float64(usedTokens) / float64(b.MaxTokens)
		for _, threshold := range b.WarnAt {
			if ratio >= threshold {
				warnings = append(warnings, Warning{
					Kind:      WarningTokens,
					Threshold: threshold,
					Used:      int64(usedTokens),
					Limit:     int64(b.MaxTokens),
				})
			}
		}
		if usedTokens >= b.MaxTokens {
			status = StatusStop
		}
	}

	if b.MaxCostCents > 0 {
		ratio := float64(costCents) / float64(b.MaxCostCents)
		for _, threshold := range b.WarnAt {
			if ratio >= threshold {
				warnings = append(warnings, Warning{
					Kind:      WarningCost,
					Threshold: threshold,
					Used:      costCents,
					Limit:     b.MaxCostCents,
				})
			}
		}
		if costCents >= b.MaxCostCents {
			status = StatusStop
		}
	}

	if status != StatusStop && len(warnings) > 0 {
		status = StatusWarning
	}
	return status, warnings
}

func dedupeFloats(values []float64) []float64 {
	if len(values) < 2 {
		return values
	}
	deduped := values[:1]
	for _, value := range values[1:] {
		if value != deduped[len(deduped)-1] {
			deduped = append(deduped, value)
		}
	}
	return deduped
}
