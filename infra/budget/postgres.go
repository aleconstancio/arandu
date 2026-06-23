package budget

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/aleconstancio/thoth/util/idgen"
)

// PostgresTracker persists cost events in PostgreSQL.
type PostgresTracker struct {
	db *sql.DB
}

// NewPostgresTracker wraps an existing *sql.DB connection.
func NewPostgresTracker(db *sql.DB) *PostgresTracker {
	return &PostgresTracker{db: db}
}

const createBudgetEventsTable = `
CREATE TABLE IF NOT EXISTS budget_events (
	id            TEXT PRIMARY KEY,
	turn_id       TEXT NOT NULL,
	organization_id     TEXT NOT NULL,
	model         TEXT NOT NULL,
	input_tokens  INT  NOT NULL,
	output_tokens INT  NOT NULL,
	cost_usd      DOUBLE PRECISION NOT NULL,
	created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_budget_events_organization_time
	ON budget_events (organization_id, created_at);

CREATE INDEX IF NOT EXISTS idx_budget_events_turn
	ON budget_events (turn_id);
`

const createBudgetLimitsTable = `
CREATE TABLE IF NOT EXISTS budget_limits (
	key           TEXT PRIMARY KEY,
	max_cost_usd  DOUBLE PRECISION NOT NULL,
	period_sec    INT NOT NULL,
	alert_at      DOUBLE PRECISION NOT NULL DEFAULT 0
);
`

// Migrate creates the required tables and indexes.
func (p *PostgresTracker) Migrate(ctx context.Context) error {
	if _, err := p.db.ExecContext(ctx, createBudgetEventsTable); err != nil {
		return fmt.Errorf("create budget_events: %w", err)
	}
	if _, err := p.db.ExecContext(ctx, createBudgetLimitsTable); err != nil {
		return fmt.Errorf("create budget_limits: %w", err)
	}
	return nil
}

func (p *PostgresTracker) RecordTurn(ctx context.Context, turnID, organizationID, model string, inputTokens, outputTokens int, costUSD float64) error {
	const q = `
		INSERT INTO budget_events (id, turn_id, organization_id, model, input_tokens, output_tokens, cost_usd, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := p.db.ExecContext(ctx, q, idgen.NewID(), turnID, organizationID, model, inputTokens, outputTokens, costUSD, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("record turn: %w", err)
	}
	return nil
}

func (p *PostgresTracker) GetOrganizationCost(ctx context.Context, organizationID string, period time.Duration) (float64, error) {
	const q = `SELECT COALESCE(SUM(cost_usd), 0) FROM budget_events WHERE organization_id = $1 AND created_at >= $2`
	var total float64
	since := time.Now().UTC().Add(-period)
	err := p.db.QueryRowContext(ctx, q, organizationID, since).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("get organization cost: %w", err)
	}
	return total, nil
}

func (p *PostgresTracker) GetTurnCost(ctx context.Context, turnID string) (*TokenCost, error) {
	const q = `
		SELECT turn_id, organization_id, model, input_tokens, output_tokens, cost_usd, created_at
		FROM budget_events WHERE turn_id = $1 LIMIT 1`
	tc := &TokenCost{}
	err := p.db.QueryRowContext(ctx, q, turnID).Scan(
		&tc.TurnID, &tc.OrganizationID, &tc.Model,
		&tc.InputTokens, &tc.OutputTokens, &tc.CostUSD, &tc.Timestamp,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("turn %s not found", turnID)
	}
	if err != nil {
		return nil, fmt.Errorf("get turn cost: %w", err)
	}
	return tc, nil
}

func (p *PostgresTracker) CheckBudget(ctx context.Context, organizationID string) (*BudgetStatus, error) {
	var limit BudgetLimit
	const getLimit = `SELECT key, max_cost_usd, period_sec, alert_at FROM budget_limits WHERE key = $1`
	err := p.db.QueryRowContext(ctx, getLimit, organizationID).Scan(
		&limit.Key, &limit.MaxCostUSD, &limit.Period, &limit.AlertAt,
	)
	if err == sql.ErrNoRows {
		return &BudgetStatus{Exceeded: false}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get budget limit: %w", err)
	}

	current, err := p.GetOrganizationCost(ctx, organizationID, limit.Period)
	if err != nil {
		return nil, fmt.Errorf("get organization cost for budget check: %w", err)
	}

	remaining := limit.MaxCostUSD - current
	exceeded := current >= limit.MaxCostUSD
	alertFired := limit.AlertAt > 0 && current >= limit.MaxCostUSD*limit.AlertAt

	return &BudgetStatus{
		Limit:      limit,
		Current:    current,
		Remaining:  remaining,
		Exceeded:   exceeded,
		AlertFired: alertFired,
	}, nil
}

func (p *PostgresTracker) SetBudget(ctx context.Context, limit BudgetLimit) error {
	const q = `
		INSERT INTO budget_limits (key, max_cost_usd, period_sec, alert_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE SET max_cost_usd = EXCLUDED.max_cost_usd, period_sec = EXCLUDED.period_sec, alert_at = EXCLUDED.alert_at`
	_, err := p.db.ExecContext(ctx, q, limit.Key, limit.MaxCostUSD, int(limit.Period.Seconds()), limit.AlertAt)
	if err != nil {
		return fmt.Errorf("set budget: %w", err)
	}
	return nil
}
