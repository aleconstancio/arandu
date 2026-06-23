package budget

import (
	"context"
	"time"
)

// CostTracker records LLM token usage and enforces budget limits.
type CostTracker interface {
	// RecordTurn persists token usage for a pipeline turn.
	RecordTurn(ctx context.Context, turnID, organizationID, model string, inputTokens, outputTokens int, costUSD float64) error

	// GetOrganizationCost returns total USD spent by a organization within the given period.
	GetOrganizationCost(ctx context.Context, organizationID string, period time.Duration) (float64, error)

	// GetTurnCost retrieves the recorded cost for a specific turn.
	GetTurnCost(ctx context.Context, turnID string) (*TokenCost, error)

	// CheckBudget evaluates the organization's current spend against their budget limit.
	CheckBudget(ctx context.Context, organizationID string) (*BudgetStatus, error)

	// SetBudget creates or updates a budget limit.
	SetBudget(ctx context.Context, limit BudgetLimit) error
}
