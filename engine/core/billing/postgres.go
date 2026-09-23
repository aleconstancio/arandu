package billing

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// PostgresTracker persists cost events in PostgreSQL.
type PostgresTracker struct {
	db *sql.DB
}

// NewPostgresTracker wraps an existing *sql.DB connection.
func NewPostgresTracker(db *sql.DB) *PostgresTracker {
	return &PostgresTracker{db: db}
}

const createEventsTable = `
CREATE TABLE IF NOT EXISTS billing_events (
	id              TEXT PRIMARY KEY,
	turn_id         TEXT NOT NULL,
	session_id      TEXT NOT NULL DEFAULT '',
	organization_id TEXT NOT NULL,
	model           TEXT NOT NULL,
	input_tokens    INT  NOT NULL,
	output_tokens   INT  NOT NULL,
	cost_usd        DOUBLE PRECISION NOT NULL,
	created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_billing_events_organization_time
	ON billing_events (organization_id, created_at);

CREATE INDEX IF NOT EXISTS idx_billing_events_turn
	ON billing_events (turn_id);

CREATE INDEX IF NOT EXISTS idx_billing_events_session
	ON billing_events (session_id);
`

const createLimitsTable = `
CREATE TABLE IF NOT EXISTS billing_limits (
	key           TEXT PRIMARY KEY,
	max_cost_usd  DOUBLE PRECISION NOT NULL,
	period_sec    INT NOT NULL,
	alert_at      DOUBLE PRECISION NOT NULL DEFAULT 0
);
`

// Migrate creates the required tables and indexes.
func (p *PostgresTracker) Migrate(ctx context.Context) error {
	if p == nil || p.db == nil {
		return fmt.Errorf("nil database connection")
	}
	if _, err := p.db.ExecContext(ctx, createEventsTable); err != nil {
		return fmt.Errorf("create billing_events: %w", err)
	}
	if _, err := p.db.ExecContext(ctx, createLimitsTable); err != nil {
		return fmt.Errorf("create billing_limits: %w", err)
	}
	return nil
}

func (p *PostgresTracker) RecordUsage(ctx context.Context, usage Usage) error {
	if usage.Timestamp.IsZero() {
		usage.Timestamp = time.Now()
	}
	const q = `
		INSERT INTO billing_events (id, turn_id, session_id, organization_id, model, input_tokens, output_tokens, cost_usd, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := p.db.ExecContext(ctx, q, newID(), "", usage.SessionID, usage.OrganizationID, usage.Model,
		usage.InputTokens, usage.OutputTokens, usage.CostUSD, usage.Timestamp)
	return err
}

func (p *PostgresTracker) RecordTurn(ctx context.Context, turnID, organizationID, model string, inputTokens, outputTokens int, costUSD float64) error {
	const q = `
		INSERT INTO billing_events (id, turn_id, session_id, organization_id, model, input_tokens, output_tokens, cost_usd, created_at)
		VALUES ($1, $2, '', $3, $4, $5, $6, $7, $8)`
	_, err := p.db.ExecContext(ctx, q, newID(), turnID, organizationID, model,
		inputTokens, outputTokens, costUSD, time.Now().UTC())
	return err
}

func (p *PostgresTracker) RecordSessionUsage(ctx context.Context, sessionID string, usage Usage) error {
	if usage.Timestamp.IsZero() {
		usage.Timestamp = time.Now()
	}
	const q = `
		INSERT INTO billing_events (id, turn_id, session_id, organization_id, model, input_tokens, output_tokens, cost_usd, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := p.db.ExecContext(ctx, q, newID(), "", sessionID, usage.OrganizationID, usage.Model,
		usage.InputTokens, usage.OutputTokens, usage.CostUSD, usage.Timestamp)
	return err
}

func (p *PostgresTracker) GetOrganizationCost(ctx context.Context, organizationID string, period time.Duration) (float64, error) {
	const q = `SELECT COALESCE(SUM(cost_usd), 0) FROM billing_events WHERE organization_id = $1 AND created_at >= $2`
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
		FROM billing_events WHERE turn_id = $1 LIMIT 1`
	tc := &TokenCost{}
	err := p.db.QueryRowContext(ctx, q, turnID).Scan(
		&tc.TurnID, &tc.OrganizationID, &tc.Model,
		&tc.InputTokens, &tc.OutputTokens, &tc.CostUSD, &tc.Timestamp,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get turn cost: %w", err)
	}
	return tc, nil
}

func (p *PostgresTracker) CheckBudget(ctx context.Context, organizationID string) (*BudgetStatus, error) {
	var limit BudgetLimit
	const getLimit = `SELECT key, max_cost_usd, period_sec, alert_at FROM billing_limits WHERE key = $1`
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
		INSERT INTO billing_limits (key, max_cost_usd, period_sec, alert_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE SET max_cost_usd = EXCLUDED.max_cost_usd, period_sec = EXCLUDED.period_sec, alert_at = EXCLUDED.alert_at`
	_, err := p.db.ExecContext(ctx, q, limit.Key, limit.MaxCostUSD, int(limit.Period.Seconds()), limit.AlertAt)
	return err
}
