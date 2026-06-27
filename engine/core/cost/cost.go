// Package cost defines the cost tracking interfaces and types for the engine core.
// Concrete implementations (InMemory, Postgres) live in the app/SDK layer.
package cost

import (
	"context"
	"time"
)

// CostTracker tracks token usage and enforces budget limits.
type CostTracker interface {
	RecordUsage(ctx context.Context, usage TokenUsage) error
	RecordSessionUsage(ctx context.Context, sessionID string, usage TokenUsage) error
	GetTenantCost(ctx context.Context, tenantID string, period time.Duration) (float64, error)
	CheckBudget(ctx context.Context, tenantID string) (*BudgetStatus, error)
	SetBudget(ctx context.Context, limit BudgetLimit) error
}

// TokenUsage records a single LLM API call's token consumption.
type TokenUsage struct {
	TenantID     string
	SessionID    string
	Model        string
	InputTokens  int
	OutputTokens int
	CostUSD      float64
	Timestamp    time.Time
	Metadata     map[string]any
}

// BudgetStatus reports current budget consumption.
type BudgetStatus struct {
	OrganizationID string
	PeriodStart    time.Time
	PeriodEnd      time.Time
	TotalCost      float64
	Limit          float64
	Exceeded       bool
}

// BudgetLimit sets a spending limit for an organization.
type BudgetLimit struct {
	OrganizationID string
	MaxCost        float64
	Period         time.Duration
}
