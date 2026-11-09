package usage

import "fmt"

// DefaultWarnAtBasisPoints is the default warning threshold (80%) used when a
// budget sets a limit but no explicit threshold. Basis points are integers, so
// budget evaluation stays in the integer path.
const DefaultWarnAtBasisPoints int64 = 8_000

const basisPointsPerUnit int64 = 10_000

// Budget is an optional integer ceiling for an aggregate. A zero limit is
// unbounded. WarnAtBasisPoints is in (0, 10000]; zero selects
// DefaultWarnAtBasisPoints whenever a limit is set.
type Budget struct {
	MaxCostMicroCents int64 `json:"max_cost_micro_cents,omitempty"`
	MaxTokens         int64 `json:"max_tokens,omitempty"`
	WarnAtBasisPoints int64 `json:"warn_at_basis_points,omitempty"`
}

// Validate reports whether the budget has non-negative limits and a warning
// threshold in range.
func (b *Budget) Validate() error {
	if b == nil {
		return fmt.Errorf("%w: budget is required", ErrInvalidBudget)
	}
	if b.MaxCostMicroCents < 0 {
		return fmt.Errorf("%w: negative cost limit", ErrInvalidBudget)
	}
	if b.MaxTokens < 0 {
		return fmt.Errorf("%w: negative token limit", ErrInvalidBudget)
	}
	if b.WarnAtBasisPoints < 0 || b.WarnAtBasisPoints > basisPointsPerUnit {
		return fmt.Errorf("%w: warning threshold outside (0, 10000]", ErrInvalidBudget)
	}
	return nil
}

func (b Budget) normalized() (Budget, error) {
	if err := b.Validate(); err != nil {
		return Budget{}, err
	}
	if b.WarnAtBasisPoints == 0 && (b.MaxCostMicroCents > 0 || b.MaxTokens > 0) {
		b.WarnAtBasisPoints = DefaultWarnAtBasisPoints
	}
	return b, nil
}

// BudgetStatus reports an aggregate against a budget. Warning means a threshold
// was crossed while the limit was not; Exceeded means a hard limit was reached.
type BudgetStatus struct {
	Budget                  Budget `json:"budget"`
	CostMicroCents          int64  `json:"cost_micro_cents"`
	Tokens                  int64  `json:"tokens"`
	RemainingCostMicroCents int64  `json:"remaining_cost_micro_cents"`
	RemainingTokens         int64  `json:"remaining_tokens"`
	Exceeded                bool   `json:"exceeded"`
	Warning                 bool   `json:"warning"`
}

// CheckBudget compares the aggregate with budget. Both dimensions are checked
// independently; Exceeded is true when either hard limit is reached.
func (a *Aggregate) CheckBudget(budget Budget) (BudgetStatus, error) {
	normalized, err := budget.normalized()
	if err != nil {
		return BudgetStatus{}, err
	}
	totalTokens, err := a.Tokens.Total()
	if err != nil {
		return BudgetStatus{}, err
	}

	status := BudgetStatus{
		Budget:         normalized,
		CostMicroCents: a.CostMicroCents,
		Tokens:         totalTokens,
	}
	var warning bool

	if normalized.MaxCostMicroCents > 0 {
		limit := normalized.MaxCostMicroCents
		if a.CostMicroCents >= limit {
			status.Exceeded = true
		} else {
			status.RemainingCostMicroCents = limit - a.CostMicroCents
			reached, err := thresholdReached(a.CostMicroCents, limit, normalized.WarnAtBasisPoints)
			if err != nil {
				return BudgetStatus{}, err
			}
			warning = warning || reached
		}
	}

	if normalized.MaxTokens > 0 {
		limit := normalized.MaxTokens
		if totalTokens >= limit {
			status.Exceeded = true
		} else {
			status.RemainingTokens = limit - totalTokens
			reached, err := thresholdReached(totalTokens, limit, normalized.WarnAtBasisPoints)
			if err != nil {
				return BudgetStatus{}, err
			}
			warning = warning || reached
		}
	}

	status.Warning = warning && !status.Exceeded
	return status, nil
}

func thresholdReached(used, limit, basisPoints int64) (bool, error) {
	threshold, err := mulDivRound(limit, basisPoints, basisPointsPerUnit)
	if err != nil {
		return false, fmt.Errorf("%w: budget threshold", ErrOverflow)
	}
	return used >= threshold, nil
}
