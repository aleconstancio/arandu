package runpg

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/run"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// newIntegrationStore connects to ARANDU_RUN_TEST_DATABASE_URL when it is set.
// The test uses an isolated schema so it never touches application tables and
// is skipped on machines without a test database.
func newIntegrationStore(t *testing.T) (*PostgresStore, *pgClock, func()) {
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
	if err = admin.PingContext(ctx); err != nil {
		_ = admin.Close()
		t.Skipf("test database unavailable: %v", err)
	}

	schema := fmt.Sprintf("run_test_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		_ = admin.Close()
		t.Fatalf("create test schema: %v", err)
	}

	conn, err := sql.Open("pgx", withSearchPath(t, dsn, schema))
	if err != nil {
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
		t.Fatalf("open schema database: %v", err)
	}
	clock := &pgClock{now: time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)}
	store := NewPostgresStore(conn, WithPostgresClock(clock.Now))
	if err := store.Migrate(context.Background()); err != nil {
		_ = conn.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
		t.Fatalf("migrate run schema: %v", err)
	}

	cleanup := func() {
		_ = conn.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
	}
	return store, clock, cleanup
}

func withSearchPath(t *testing.T, dsn, schema string) string {
	t.Helper()
	parsed, err := url.Parse(dsn)
	if err == nil && (parsed.Scheme == "postgres" || parsed.Scheme == "postgresql") {
		query := parsed.Query()
		query.Set("search_path", schema)
		parsed.RawQuery = query.Encode()
		return parsed.String()
	}
	if strings.Contains(dsn, "://") {
		t.Fatalf("unsupported database URL: %s", dsn)
	}
	return strings.TrimSpace(dsn) + " search_path=" + schema
}

func TestPostgresStoreIntegration(t *testing.T) {
	store, clock, cleanup := newIntegrationStore(t)
	defer cleanup()
	ctx := context.Background()

	t.Run("create is idempotent and tenant scoped", func(t *testing.T) {
		req := &run.CreateRequest{
			IdempotencyKey: "int-create-1",
			TenantID:       "tenant-a",
			WorkID:         "work-1",
			Kind:           "goal",
			Input:          json.RawMessage(`{"prompt":"hello"}`),
			MaxAttempts:    2,
		}
		first, err := store.Create(ctx, req)
		if err != nil {
			t.Fatalf("first create: %v", err)
		}
		if !first.Created {
			t.Fatal("first create: Created = false")
		}
		second, err := store.Create(ctx, req)
		if err != nil {
			t.Fatalf("second create: %v", err)
		}
		if second.Created || second.Run.ID != first.Run.ID {
			t.Errorf("idempotent create: created=%v id=%q want %q", second.Created, second.Run.ID, first.Run.ID)
		}

		otherTenant := *req
		otherTenant.TenantID = "tenant-b"
		third, err := store.Create(ctx, &otherTenant)
		if err != nil {
			t.Fatalf("other tenant create: %v", err)
		}
		if !third.Created || third.Run.ID == first.Run.ID {
			t.Errorf("other tenant create: created=%v id=%q", third.Created, third.Run.ID)
		}

		conflict := *req
		conflict.Input = json.RawMessage(`{"prompt":"different"}`)
		if _, err = store.Create(ctx, &conflict); !errors.Is(err, run.ErrIdempotencyConflict) {
			t.Errorf("conflict create: err = %v, want run.ErrIdempotencyConflict", err)
		}

		if _, err = store.Get(ctx, "tenant-b", first.Run.ID); !errors.Is(err, run.ErrRunNotFound) {
			t.Errorf("cross-tenant get: err = %v, want run.ErrRunNotFound", err)
		}
		runs, err := store.List(ctx, &run.ListOptions{TenantID: "tenant-a"})
		if err != nil {
			t.Fatalf("list tenant-a: %v", err)
		}
		if len(runs) != 1 || runs[0].ID != first.Run.ID {
			t.Errorf("list tenant-a = %+v", runs)
		}
	})

	t.Run("events are monotonic and transition is atomic", func(t *testing.T) {
		created, err := store.Create(ctx, &run.CreateRequest{TenantID: "tenant-a", WorkID: "work-2", MaxAttempts: 2})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		for i := 0; i < 3; i++ {
			event, appendErr := store.AppendEvent(ctx, "tenant-a", &run.Event{
				RunID: created.Run.ID,
				Type:  "step",
			})
			if appendErr != nil {
				t.Fatalf("append event %d: %v", i, appendErr)
			}
			if event.Sequence != int64(i+1) {
				t.Errorf("append event %d: sequence = %d", i, event.Sequence)
			}
			clock.Advance(time.Second)
		}
		if _, err = store.Lease(ctx, "tenant-a", created.Run.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute}); err != nil {
			t.Fatalf("lease: %v", err)
		}
		gotRun, event, err := store.TransitionWithEvent(ctx, "tenant-a", created.Run.ID, run.StatusWaiting, &run.Event{
			Type:    "run.waiting",
			Payload: json.RawMessage(`{"reason":"user"}`),
		})
		if err != nil {
			t.Fatalf("transition with event: %v", err)
		}
		if gotRun.Status != run.StatusWaiting || gotRun.LeaseOwner != "" || !gotRun.LeaseUntil.IsZero() {
			t.Errorf("transitioned run = %+v", gotRun)
		}
		if event == nil || event.Sequence != 4 {
			t.Fatalf("transition event = %+v, want sequence 4", event)
		}
		events, err := store.Events(ctx, "tenant-a", created.Run.ID, 3)
		if err != nil {
			t.Fatalf("events after 3: %v", err)
		}
		if len(events) != 1 || events[0].Sequence != 4 || events[0].Type != "run.waiting" {
			t.Errorf("events after 3 = %+v", events)
		}
		if _, err = store.Transition(ctx, "tenant-a", created.Run.ID, run.StatusDone); !errors.Is(err, run.ErrInvalidTransition) {
			t.Errorf("waiting to done: err = %v, want run.ErrInvalidTransition", err)
		}
	})

	t.Run("checkpoint and resume validate snapshot", func(t *testing.T) {
		created, err := store.Create(ctx, &run.CreateRequest{TenantID: "tenant-a", WorkID: "work-3"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		for i := 0; i < 2; i++ {
			if _, err = store.AppendEvent(ctx, "tenant-a", &run.Event{RunID: created.Run.ID, Type: "step"}); err != nil {
				t.Fatalf("append event: %v", err)
			}
		}
		revisions := map[string]string{"docs/spec.md": "rev-1"}
		checkpoint, err := store.SaveCheckpoint(ctx, "tenant-a", &run.Checkpoint{
			RunID:             created.Run.ID,
			State:             json.RawMessage(`{"step":3}`),
			ArtifactRevisions: revisions,
		})
		if err != nil {
			t.Fatalf("save checkpoint: %v", err)
		}
		if checkpoint.Sequence != 2 {
			t.Errorf("checkpoint sequence = %d, want 2", checkpoint.Sequence)
		}
		loaded, err := store.Get(ctx, "tenant-a", created.Run.ID)
		if err != nil {
			t.Fatalf("get after checkpoint: %v", err)
		}
		var compact bytes.Buffer
		if err = json.Compact(&compact, loaded.State); err != nil {
			t.Fatalf("compact state: %v", err)
		}
		if loaded.CheckpointID != checkpoint.ID || compact.String() != `{"step":3}` {
			t.Errorf("run after checkpoint = %+v", loaded)
		}
		latest, err := store.LatestCheckpoint(ctx, "tenant-a", created.Run.ID)
		if err != nil {
			t.Fatalf("latest checkpoint: %v", err)
		}
		if latest.ID != checkpoint.ID || latest.ArtifactRevisions["docs/spec.md"] != "rev-1" {
			t.Errorf("latest checkpoint = %+v", latest)
		}

		if _, err = store.Transition(ctx, "tenant-a", created.Run.ID, run.StatusWaiting); err != nil {
			t.Fatalf("transition waiting: %v", err)
		}
		if _, err = store.Resume(ctx, "tenant-a", created.Run.ID, run.ResumeRequest{CheckpointID: "ckpt_other"}); !errors.Is(err, run.ErrSnapshotChanged) {
			t.Errorf("resume wrong checkpoint: err = %v, want run.ErrSnapshotChanged", err)
		}
		if _, err = store.Resume(ctx, "tenant-a", created.Run.ID, run.ResumeRequest{
			ArtifactRevisions: map[string]string{"docs/spec.md": "rev-2"},
		}); !errors.Is(err, run.ErrSnapshotChanged) {
			t.Errorf("resume wrong revisions: err = %v, want run.ErrSnapshotChanged", err)
		}
		resumed, err := store.Resume(ctx, "tenant-a", created.Run.ID, run.ResumeRequest{
			CheckpointID:      checkpoint.ID,
			ArtifactRevisions: revisions,
		})
		if err != nil {
			t.Fatalf("resume: %v", err)
		}
		if resumed.Status != run.StatusQueued {
			t.Errorf("resumed status = %q, want queued", resumed.Status)
		}
		rebased, err := store.Transition(ctx, "tenant-a", created.Run.ID, run.StatusWaiting)
		if err != nil {
			t.Fatalf("transition waiting again: %v", err)
		}
		if rebased.Status != run.StatusWaiting {
			t.Errorf("status = %q", rebased.Status)
		}
		rebased, err = store.Resume(ctx, "tenant-a", created.Run.ID, run.ResumeRequest{Rebase: true, CheckpointID: "ignored"})
		if err != nil {
			t.Fatalf("rebased resume: %v", err)
		}
		if rebased.Status != run.StatusQueued {
			t.Errorf("rebased status = %q", rebased.Status)
		}
	})

	t.Run("cancel is idempotent", func(t *testing.T) {
		created, err := store.Create(ctx, &run.CreateRequest{TenantID: "tenant-a", WorkID: "work-4"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if _, err = store.Lease(ctx, "tenant-a", created.Run.ID, run.LeaseRequest{Owner: "worker-a", TTL: time.Minute}); err != nil {
			t.Fatalf("lease: %v", err)
		}
		canceled, err := store.Cancel(ctx, "tenant-a", created.Run.ID)
		if err != nil {
			t.Fatalf("cancel: %v", err)
		}
		if canceled.Status != run.StatusCanceled || canceled.LeaseOwner != "" {
			t.Errorf("canceled run = %+v", canceled)
		}
		again, err := store.Cancel(ctx, "tenant-a", created.Run.ID)
		if err != nil {
			t.Fatalf("cancel again: %v", err)
		}
		if again.Status != run.StatusCanceled {
			t.Errorf("cancel again status = %q", again.Status)
		}
		if _, err = store.Lease(ctx, "tenant-a", created.Run.ID, run.LeaseRequest{Owner: "worker-b", TTL: time.Minute}); !errors.Is(err, run.ErrRunTerminal) {
			t.Errorf("lease canceled: err = %v, want run.ErrRunTerminal", err)
		}
	})

	t.Run("concurrent creates and events stay consistent", func(t *testing.T) {
		const workers = 8
		req := &run.CreateRequest{IdempotencyKey: "int-concurrent-1", TenantID: "tenant-a", WorkID: "work-6"}
		type createOutcome struct {
			id      string
			created bool
			err     error
		}
		results := make(chan createOutcome, workers)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				result, err := store.Create(ctx, req)
				outcome := createOutcome{err: err}
				if err == nil {
					outcome.id = result.Run.ID
					outcome.created = result.Created
				}
				results <- outcome
			}()
		}
		wg.Wait()
		close(results)

		createdCount := 0
		runID := ""
		for outcome := range results {
			if outcome.err != nil {
				t.Fatalf("concurrent create: %v", outcome.err)
			}
			if runID == "" {
				runID = outcome.id
			}
			if outcome.id != runID {
				t.Errorf("concurrent create ids differ: %q and %q", outcome.id, runID)
			}
			if outcome.created {
				createdCount++
			}
		}
		if createdCount != 1 {
			t.Errorf("concurrent create created %d runs, want 1", createdCount)
		}

		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := store.AppendEvent(ctx, "tenant-a", &run.Event{RunID: runID, Type: "step"}); err != nil {
					t.Errorf("concurrent append: %v", err)
				}
			}()
		}
		wg.Wait()

		events, err := store.Events(ctx, "tenant-a", runID, 0)
		if err != nil {
			t.Fatalf("events: %v", err)
		}
		if len(events) != workers {
			t.Fatalf("events = %d, want %d", len(events), workers)
		}
		for i, event := range events {
			if event.Sequence != int64(i+1) {
				t.Errorf("event %d sequence = %d, want %d", i, event.Sequence, i+1)
			}
		}
	})

	t.Run("lease expiry is reaped", func(t *testing.T) {
		created, err := store.Create(ctx, &run.CreateRequest{TenantID: "tenant-a", WorkID: "work-5", MaxAttempts: 2})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		leased, err := store.Lease(ctx, "tenant-a", created.Run.ID, run.LeaseRequest{Owner: "worker-a", TTL: 10 * time.Second})
		if err != nil {
			t.Fatalf("lease: %v", err)
		}
		if leased.Attempts != 1 || leased.Status != run.StatusRunning {
			t.Errorf("leased run = %+v", leased)
		}
		clock.Advance(11 * time.Second)
		reaped, err := store.Reap(ctx)
		if err != nil {
			t.Fatalf("reap: %v", err)
		}
		if len(reaped) == 0 || reaped[0].ID != created.Run.ID || reaped[0].Status != run.StatusQueued {
			t.Fatalf("reaped = %+v, want queued %q", reaped, created.Run.ID)
		}
		reclaimed, err := store.Lease(ctx, "tenant-a", created.Run.ID, run.LeaseRequest{Owner: "worker-b", TTL: 10 * time.Second})
		if err != nil {
			t.Fatalf("reclaim: %v", err)
		}
		if reclaimed.Attempts != 2 {
			t.Errorf("reclaimed attempts = %d, want 2", reclaimed.Attempts)
		}
		clock.Advance(11 * time.Second)
		reaped, err = store.Reap(ctx)
		if err != nil {
			t.Fatalf("second reap: %v", err)
		}
		if len(reaped) == 0 || reaped[0].ID != created.Run.ID || reaped[0].Status != run.StatusExpired {
			t.Fatalf("second reaped = %+v, want expired %q", reaped, created.Run.ID)
		}
		if _, err = store.Lease(ctx, "tenant-a", created.Run.ID, run.LeaseRequest{Owner: "worker-c", TTL: time.Minute}); !errors.Is(err, run.ErrRunTerminal) {
			t.Errorf("lease expired: err = %v, want run.ErrRunTerminal", err)
		}
	})
}

func TestPostgresForceRLSArtifactsAndUsage(t *testing.T) {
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
	defer func() { _ = admin.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if pingErr := admin.PingContext(ctx); pingErr != nil {
		t.Skipf("test database unavailable: %v", pingErr)
	}

	schema := fmt.Sprintf("run_rls_%d", time.Now().UnixNano())
	if _, execErr := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); execErr != nil {
		t.Fatalf("create schema: %v", execErr)
	}
	defer func() { _, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE") }()

	migConn, err := sql.Open("pgx", withSearchPath(t, dsn, schema))
	if err != nil {
		t.Fatalf("open schema db: %v", err)
	}
	defer func() { _ = migConn.Close() }()
	if migErr := NewPostgresStore(migConn).Migrate(context.Background()); migErr != nil {
		t.Fatalf("Migrate: %v", migErr)
	}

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

	u, err := url.Parse(dsn)
	if err != nil {
		t.Skipf("non-URL DSN cannot switch role: %v", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	u.User = url.UserPassword(appRole, "arandu_rls_pass")

	rlsConn, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatalf("open RLS conn: %v", err)
	}
	defer func() { _ = rlsConn.Close() }()

	clock := &pgClock{now: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	st := NewPostgresStore(rlsConn, WithPostgresClock(clock.Now))
	bg := context.Background()

	created, err := st.Create(bg, &run.CreateRequest{TenantID: "tenant-a", Kind: "legal-memo"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	art, err := st.PutArtifact(bg, "tenant-a", run.Artifact{
		ID:        "art-1",
		RunID:     created.Run.ID,
		TenantID:  "tenant-a",
		Name:      "brief.md",
		MediaType: "text/markdown",
		Status:    arandu.ArtifactDraft,
		Body:      []byte("Draft brief citing [clm-1]."),
	})
	if err != nil || art.Version != 1 {
		t.Fatalf("PutArtifact: %+v err=%v", art, err)
	}
	if usageErr := st.AddUsage(bg, "tenant-a", created.Run.ID, arandu.Usage{CostMicroCents: 30_000}); usageErr != nil {
		t.Fatalf("AddUsage: %v", usageErr)
	}

	// Cross-tenant access under non-BYPASSRLS role must fail closed.
	if _, getErr := st.Get(bg, "tenant-b", created.Run.ID); !errors.Is(getErr, run.ErrRunNotFound) {
		t.Fatalf("expected ErrRunNotFound cross-tenant under FORCE RLS, got %v", getErr)
	}
	if _, artErr := st.GetArtifact(bg, "tenant-b", created.Run.ID, "art-1"); !errors.Is(artErr, arandu.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant artifact under FORCE RLS, got %v", artErr)
	}
}
