package budget

import (
	"context"
	"time"
)

// CostTracker records LLM token usage and enforces budget limits.
type CostTracker interface {
	// RecordTurn persists token usage for a pipeline turn.
	RecordTurn(ctx context.Context, turnID, tenantID, model string, inputTokens, outputTokens int, costUSD float64) error

	// GetTenantCost returns total USD spent by a tenant within the given period.
	GetTenantCost(ctx context.Context, tenantID string, period time.Duration) (float64, error)

	// GetTurnCost retrieves the recorded cost for a specific turn.
	GetTurnCost(ctx context.Context, turnID string) (*TokenCost, error)

	// CheckBudget evaluates the tenant's current spend against their budget limit.
	CheckBudget(ctx context.Context, tenantID string) (*BudgetStatus, error)

	// SetBudget creates or updates a budget limit.
	SetBudget(ctx context.Context, limit BudgetLimit) error
}
