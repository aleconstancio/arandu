package cost

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// PostgresTracker is a PostgreSQL-backed cost tracker.
type PostgresTracker struct {
	db *sql.DB
}

// NewPostgresTracker creates a Postgres-backed cost tracker.
func NewPostgresTracker(db *sql.DB) *PostgresTracker {
	return &PostgresTracker{db: db}
}

// CreateTables creates the required tables if they don't exist.
func (t *PostgresTracker) CreateTables(ctx context.Context) error {
	_, err := t.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS token_usage (
			id            BIGSERIAL PRIMARY KEY,
			organization_id TEXT NOT NULL,
			session_id    TEXT,
			model         TEXT NOT NULL,
			input_tokens  INTEGER NOT NULL,
			output_tokens INTEGER NOT NULL,
			cost_usd      DOUBLE PRECISION NOT NULL,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_token_usage_organization_time
			ON token_usage (organization_id, created_at);
		CREATE INDEX IF NOT EXISTS idx_token_usage_session
			ON token_usage (session_id) WHERE session_id IS NOT NULL;
		CREATE TABLE IF NOT EXISTS budget_limits (
			organization_id TEXT PRIMARY KEY,
			max_cost  DOUBLE PRECISION NOT NULL,
			period    BIGINT NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	return err
}

func (t *PostgresTracker) RecordUsage(ctx context.Context, usage TokenUsage) error {
	if usage.Timestamp.IsZero() {
		usage.Timestamp = time.Now()
	}
	_, err := t.db.ExecContext(ctx,
		`INSERT INTO token_usage (organization_id, session_id, model, input_tokens, output_tokens, cost_usd, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		usage.TenantID, usage.SessionID, usage.Model, usage.InputTokens, usage.OutputTokens,
		usage.CostUSD, usage.Timestamp,
	)
	return err
}

func (t *PostgresTracker) RecordSessionUsage(ctx context.Context, sessionID string, usage TokenUsage) error {
	usage.SessionID = sessionID
	return t.RecordUsage(ctx, usage)
}

func (t *PostgresTracker) GetTenantCost(ctx context.Context, tenantID string, period time.Duration) (float64, error) {
	var total float64
	cutoff := time.Now().Add(-period)
	err := t.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(cost_usd), 0) FROM token_usage
		 WHERE organization_id = $1 AND created_at >= $2`,
		tenantID, cutoff,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("get tenant cost: %w", err)
	}
	return total, nil
}

func (t *PostgresTracker) CheckBudget(ctx context.Context, tenantID string) (*BudgetStatus, error) {
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var limit float64
	var periodNs int64
	err = tx.QueryRowContext(ctx,
		`SELECT max_cost, period FROM budget_limits WHERE organization_id = $1`,
		tenantID,
	).Scan(&limit, &periodNs)
	if err == sql.ErrNoRows {
		return &BudgetStatus{OrganizationID: tenantID, Exceeded: false}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("check budget: %w", err)
	}

	period := time.Duration(periodNs)
	cutoff := time.Now().Add(-period)
	var total float64
	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(cost_usd), 0) FROM token_usage
		 WHERE organization_id = $1 AND created_at >= $2`,
		tenantID, cutoff,
	).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("check budget usage: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &BudgetStatus{
		OrganizationID: tenantID,
		PeriodStart:    cutoff,
		PeriodEnd:      time.Now(),
		TotalCost:      total,
		Limit:          limit,
		Exceeded:       total >= limit,
	}, nil
}

func (t *PostgresTracker) SetBudget(ctx context.Context, limit BudgetLimit) error {
	_, err := t.db.ExecContext(ctx,
		`INSERT INTO budget_limits (organization_id, max_cost, period, updated_at)
		 VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (organization_id) DO UPDATE SET max_cost = $2, period = $3, updated_at = NOW()`,
		limit.OrganizationID, limit.MaxCost, limit.Period.Nanoseconds(),
	)
	return err
}
