package budget

import "time"

// TokenCost records a single LLM completion's token usage and cost.
type TokenCost struct {
	ID           string    `json:"id"`
	TurnID       string    `json:"turn_id"`
	OrganizationID     string    `json:"organization_id"`
	Model        string    `json:"model"`
	InputTokens  int       `json:"input_tokens"`
	OutputTokens int       `json:"output_tokens"`
	CostUSD      float64   `json:"cost_usd"`
	Timestamp    time.Time `json:"timestamp"`
}

// BudgetLimit defines a spending cap for a scope over a time window.
type BudgetLimit struct {
	Key        string        `json:"key"`         // e.g. "organization:X", "channel:Y", "user:Z"
	MaxCostUSD float64       `json:"max_cost_usd"`
	Period     time.Duration `json:"period"`      // e.g. 24h, 30d
	AlertAt    float64       `json:"alert_at"`    // fraction (0.8 = alert at 80%)
}

// BudgetStatus reports current spend against a limit.
type BudgetStatus struct {
	Limit      BudgetLimit `json:"limit"`
	Current    float64     `json:"current"`
	Remaining  float64     `json:"remaining"`
	Exceeded   bool        `json:"exceeded"`
	AlertFired bool        `json:"alert_fired"`
}
