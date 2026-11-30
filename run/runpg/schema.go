package runpg

import (
	"context"
	"fmt"

	"github.com/aleconstancio/probat/migrations"
	"github.com/aleconstancio/probat/run"
)

// SchemaSQL returns the canonical PostgreSQL runtime DDL from embedded migrations.
func SchemaSQL() string {
	ddl, err := migrations.RuntimeUpSQL()
	if err != nil {
		return ""
	}
	return ddl
}

// Migrate applies the canonical runtime migration (tables, outbox, and FORCE RLS policies) idempotently.
func (s *PostgresStore) Migrate(ctx context.Context) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	ddl, err := migrations.RuntimeUpSQL()
	if err != nil {
		return fmt.Errorf("load runtime migration: %w", err)
	}
	if _, err := s.DB.ExecContext(ctx, ddl); err != nil {
		return fmt.Errorf("migrate run schema: %w", err)
	}
	return nil
}
