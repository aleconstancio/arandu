package dbtest

import (
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/ory/dockertest/v3"
)

// StartPostgres spins up a Postgres 15 container and returns a connected *sql.DB
// plus a cleanup function. Call cleanup() in the test's teardown.
func StartPostgres(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	pool, err := dockertest.NewPool("")
	if err != nil {
		t.Fatalf("dockertest pool: %v", err)
	}

	resource, err := pool.Run("postgres", "15-alpine", []string{
		"POSTGRES_USER=test",
		"POSTGRES_PASSWORD=test",
		"POSTGRES_DB=arandu_test",
	})
	if err != nil {
		t.Fatalf("postgres container: %v", err)
	}

	var db *sql.DB
	if err := pool.Retry(func() error {
		db, err = sql.Open("pgx", "postgres://test:test@localhost:"+resource.GetPort("5432/tcp")+"/arandu_test?sslmode=disable")
		if err != nil {
			return err
		}
		return db.Ping()
	}); err != nil {
		t.Fatalf("connect postgres: %v", err)
	}

	cleanup := func() {
		db.Close()
		pool.Purge(resource)
	}
	return db, cleanup
}
