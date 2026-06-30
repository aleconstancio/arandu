// Package billing provides concrete CostTracker implementations (InMemory, Postgres).
// It merges the interface from engine/core/cost with richer budget features
// (alert thresholds, remaining balance, turn-level tracking).
package billing

import (
	"context"
	"time"

	"github.com/aleconstancio/minos/idgen"
)

// TokenCost records a single LLM completion's token usage and cost.
type TokenCost struct {
	ID             string    `json:"id"`
	TurnID         string    `json:"turn_id"`
	OrganizationID string    `json:"organization_id"`
	Model          string    `json:"model"`
	InputTokens    int       `json:"input_tokens"`
	OutputTokens   int       `json:"output_tokens"`
	CostUSD        float64   `json:"cost_usd"`
	Timestamp      time.Time `json:"timestamp"`
}

// BudgetLimit defines a spending cap for a scope over a time window.
type BudgetLimit struct {
	Key        string        `json:"key"`
	MaxCostUSD float64       `json:"max_cost_usd"`
	Period     time.Duration `json:"period"`
	AlertAt    float64       `json:"alert_at"` // fraction (0.8 = alert at 80%)
}

// BudgetStatus reports current spend against a limit.
type BudgetStatus struct {
	Limit      BudgetLimit `json:"limit"`
	Current    float64     `json:"current"`
	Remaining  float64     `json:"remaining"`
	Exceeded   bool        `json:"exceeded"`
	AlertFired bool        `json:"alert_fired"`
}

// Tracker records LLM token usage and enforces budget limits.
type Tracker interface {
	RecordUsage(ctx context.Context, usage Usage) error
	RecordTurn(ctx context.Context, turnID, organizationID, model string, inputTokens, outputTokens int, costUSD float64) error
	RecordSessionUsage(ctx context.Context, sessionID string, usage Usage) error
	GetOrganizationCost(ctx context.Context, organizationID string, period time.Duration) (float64, error)
	GetTurnCost(ctx context.Context, turnID string) (*TokenCost, error)
	CheckBudget(ctx context.Context, organizationID string) (*BudgetStatus, error)
	SetBudget(ctx context.Context, limit BudgetLimit) error
}

// Usage records a single LLM API call's token consumption.
type Usage struct {
	OrganizationID string
	SessionID      string
	Model          string
	InputTokens    int
	OutputTokens   int
	CostUSD        float64
	Timestamp      time.Time
	Metadata       map[string]any
}

// newID generates a prefixed unique ID.
func newID() string {
	return idgen.NewID()
}
