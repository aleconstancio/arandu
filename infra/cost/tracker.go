package cost

import (
	"context"
	"time"
)

// CostTracker tracks token usage and enforces budget limits.
type CostTracker interface {
	RecordUsage(ctx context.Context, usage TokenUsage) error
	GetOrganizationCost(ctx context.Context, organizationID string, period time.Duration) (float64, error)
	CheckBudget(ctx context.Context, organizationID string) (*BudgetStatus, error)
	SetBudget(ctx context.Context, limit BudgetLimit) error
}

// TokenUsage records a single LLM API call's token consumption.
type TokenUsage struct {
	OrganizationID     string
	Model        string
	InputTokens  int
	OutputTokens int
	CostUSD      float64
	Timestamp    time.Time
}

// BudgetStatus reports current budget consumption.
type BudgetStatus struct {
	OrganizationID    string
	PeriodStart time.Time
	PeriodEnd   time.Time
	TotalCost   float64
	Limit       float64
	Exceeded    bool
}

// BudgetLimit sets a spending limit for a organization.
type BudgetLimit struct {
	OrganizationID string
	MaxCost  float64
	Period   time.Duration
}
