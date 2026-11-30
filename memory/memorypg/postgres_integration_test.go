package memorypg

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/memory"
	"github.com/aleconstancio/probat/migrations"
)

func openIntegrationStore(t *testing.T) (*PostgresStore, *sql.DB, func()) {
	t.Helper()
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		dsn = os.Getenv("ARANDU_RUN_TEST_DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("set DB_URL or ARANDU_RUN_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Skipf("open test database: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if pingErr := admin.PingContext(ctx); pingErr != nil {
		_ = admin.Close()
		t.Skipf("test database unavailable: %v", pingErr)
	}

	schema := fmt.Sprintf("mem_test_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		_ = admin.Close()
		t.Fatalf("create test schema: %v", err)
	}

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()

	conn, err := sql.Open("pgx", u.String())
	if err != nil {
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
		t.Fatalf("open schema database: %v", err)
	}

	// Apply runtime base schema (creates outbox_events used by RevokeEvidence).
	baseSQL, readErr := migrations.FS.ReadFile("000001_runtime.up.sql")
	if readErr != nil {
		_ = conn.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
		t.Fatalf("read runtime migration: %v", readErr)
	}
	if _, execErr := conn.ExecContext(context.Background(), string(baseSQL)); execErr != nil {
		_ = conn.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
		t.Fatalf("apply runtime migration: %v", execErr)
	}

	st := NewPostgresStore(conn)
	if schemaErr := st.EnsureSchema(context.Background()); schemaErr != nil {
		_ = conn.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
		t.Fatalf("EnsureSchema: %v", schemaErr)
	}

	// Create/use a non-superuser role without BYPASSRLS so PostgreSQL FORCE ROW LEVEL SECURITY
	// is genuinely enforced during integration tests.
	const appRole = "arandu_rls_tester"
	_, _ = admin.ExecContext(context.Background(), fmt.Sprintf(`
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '%s') THEN
				CREATE ROLE %s LOGIN PASSWORD 'arandu_rls_pass' NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;
			END IF;
		END $$;
		GRANT USAGE ON SCHEMA %s TO %s;
		GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA %s TO %s;
		GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA %s TO %s;
	`, appRole, appRole, schema, appRole, schema, appRole, schema, appRole))

	rlsURL := *u
	rlsURL.User = url.UserPassword(appRole, "arandu_rls_pass")
	rlsConn, err := sql.Open("pgx", rlsURL.String())
	if err != nil {
		_ = conn.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
		t.Fatalf("open RLS connection: %v", err)
	}

	cleanup := func() {
		_ = rlsConn.Close()
		_ = conn.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
	}
	return NewPostgresStore(rlsConn), admin, cleanup
}

func TestPostgresEpistemicForceRLSAndRevocation(t *testing.T) {
	st, _, cleanup := openIntegrationStore(t)
	defer cleanup()

	ctx := context.Background()
	scopeA := probat.Scope{TenantID: "tenant-a", SpaceID: "case-1"}
	scopeB := probat.Scope{TenantID: "tenant-b", SpaceID: "case-1"}

	evID, err := st.PutEvidence(ctx, scopeA, "doc://contract-a", "Liability cap is USD 50000.", probat.TrustSystemVerified)
	if err != nil {
		t.Fatalf("PutEvidence: %v", err)
	}
	if !strings.HasPrefix(evID, "ev_") {
		t.Fatalf("unexpected evidence id: %q", evID)
	}

	quote := "Liability cap is USD 50000."
	_, err = st.CommitClaim(ctx, memory.ClaimCandidate{
		Evidence: memory.EvidenceRef{
			ID:         evID,
			Scope:      scopeA,
			SourceURI:  "doc://contract-a",
			RawContent: quote,
			Trust:      probat.TrustSystemVerified,
		},
		SubjectRaw:  "liability_cap",
		Predicate:   "amount",
		ObjectRaw:   "USD 50000",
		NaturalText: quote,
		Quote:       quote,
	})
	if err != nil {
		t.Fatalf("CommitClaim: %v", err)
	}

	// Cross-tenant query under FORCE RLS must return 0 claims.
	bundleB, err := st.QueryMemory(ctx, memory.RecallQuery{Scope: scopeB, Text: "liability"})
	if err != nil {
		t.Fatalf("QueryMemory tenant B: %v", err)
	}
	if len(bundleB.Claims) != 0 {
		t.Fatalf("FORCE RLS violation: tenant B saw %d claims from tenant A", len(bundleB.Claims))
	}

	// Same-tenant query returns the claim, then RevokeEvidence invalidates it.
	bundleA, err := st.QueryMemory(ctx, memory.RecallQuery{Scope: scopeA, Text: "liability"})
	if err != nil {
		t.Fatalf("QueryMemory tenant A: %v", err)
	}
	if len(bundleA.Claims) != 1 {
		t.Fatalf("expected 1 claim for tenant A, got %d", len(bundleA.Claims))
	}

	rep, err := st.RevokeEvidence(ctx, scopeA, evID, "retraction-1")
	if err != nil {
		t.Fatalf("RevokeEvidence: %v", err)
	}
	if len(rep.RevokedClaimIDs) != 1 {
		t.Fatalf("expected 1 revoked claim, got %d", len(rep.RevokedClaimIDs))
	}
}
