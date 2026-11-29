package sqlutil

import (
	"context"
	"database/sql"
	"fmt"
)

// RunInTenantTx executes fn inside a transaction scoped by app.current_organization for PostgreSQL RLS.
func RunInTenantTx(ctx context.Context, db *sql.DB, tenantID string, fn func(tx *sql.Tx) error) error {
	if db == nil {
		return fmt.Errorf("sqlutil: db is required")
	}
	if tenantID == "" {
		return fmt.Errorf("sqlutil: tenant_id is required")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sqlutil: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, "SELECT set_config('app.current_organization', $1, true)", tenantID); err != nil {
		return fmt.Errorf("sqlutil: set tenant guc: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqlutil: commit tx: %w", err)
	}
	return nil
}
