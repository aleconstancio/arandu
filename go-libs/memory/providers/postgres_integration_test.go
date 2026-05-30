//go:build integration

package providers

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/aleconstancio/thoth/go-libs/memory"
	"github.com/ory/dockertest/v3"
)

func startPostgres(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	pool, err := dockertest.NewPool("")
	if err != nil {
		t.Fatalf("dockertest pool: %v", err)
	}

	resource, err := pool.Run("postgres", "15-alpine", []string{
		"POSTGRES_USER=test",
		"POSTGRES_PASSWORD=test",
		"POSTGRES_DB=thoth_test",
	})
	if err != nil {
		t.Fatalf("postgres container: %v", err)
	}

	var db *sql.DB
	if err := pool.Retry(func() error {
		db, err = sql.Open("postgres", "postgres://test:test@localhost:"+resource.GetPort("5432/tcp")+"/thoth_test?sslmode=disable")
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

func withPostgresProvider(t *testing.T) (*PostgresProvider, func()) {
	t.Helper()
	conn, cleanup := startPostgres(t)
	ctx := context.Background()
	provider := &PostgresProvider{DB: conn}
	if err := provider.EnsureSchema(ctx); err != nil {
		cleanup()
		t.Fatalf("EnsureSchema: %v", err)
	}
	return provider, cleanup
}

func TestPostgresProvider_EnsureSchema(t *testing.T) {
	conn, cleanup := startPostgres(t)
	defer cleanup()

	ctx := context.Background()
	p := &PostgresProvider{DB: conn}
	if err := p.EnsureSchema(ctx); err != nil {
		t.Fatalf("EnsureSchema: %v", err)
	}

	var exists bool
	err := conn.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT FROM information_schema.tables WHERE table_name = 'memory_units'
	)`).Scan(&exists)
	if err != nil {
		t.Fatalf("check table: %v", err)
	}
	if !exists {
		t.Fatal("memory_units table not created")
	}

	var triggerExists bool
	err = conn.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT FROM information_schema.triggers WHERE event_object_table = 'memory_units'
	)`).Scan(&triggerExists)
	if err != nil {
		t.Fatalf("check trigger: %v", err)
	}
	if !triggerExists {
		t.Fatal("search_vector trigger not created")
	}

	var idxExists bool
	err = conn.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT FROM pg_indexes WHERE tablename = 'memory_units' AND indexname = 'idx_memory_units_search'
	)`).Scan(&idxExists)
	if err != nil {
		t.Fatalf("check index: %v", err)
	}
	if !idxExists {
		t.Fatal("GIN search index not created")
	}
}

func TestPostgresProvider_StoreAndRecall(t *testing.T) {
	provider, cleanup := withPostgresProvider(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC()

	err := provider.Store(ctx, memory.MemoryUnit{
		ID:         "mem-1",
		Content:    "The capital of France is Paris",
		MainTopic:  "geography",
		Tier:       memory.TierSemantic,
		Kind:       memory.KindTopicSummary,
		Salience:   0.9,
		CreatedAt:  now,
		AccessedAt: now,
	})
	if err != nil {
		t.Fatalf("Store: %v", err)
	}

	results, err := provider.Recall(ctx, "France Paris", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result from FTS, got %d", len(results))
	}
	if results[0].ID != "mem-1" {
		t.Errorf("expected mem-1, got %s", results[0].ID)
	}
}

func TestPostgresProvider_RecallOrderedBySalience(t *testing.T) {
	provider, cleanup := withPostgresProvider(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC()

	provider.Store(ctx, memory.MemoryUnit{
		ID: "mem-low", Content: "low importance", MainTopic: "data",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.3,
		CreatedAt: now, AccessedAt: now,
	})
	provider.Store(ctx, memory.MemoryUnit{
		ID: "mem-high", Content: "high importance", MainTopic: "data",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.9,
		CreatedAt: now, AccessedAt: now,
	})

	results, err := provider.Recall(ctx, "", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].ID != "mem-high" {
		t.Errorf("expected mem-high first (salience=0.9), got %s", results[0].ID)
	}
	if results[1].ID != "mem-low" {
		t.Errorf("expected mem-low second (salience=0.3), got %s", results[1].ID)
	}
}

func TestPostgresProvider_RecallEmptyQueryReturnsAll(t *testing.T) {
	provider, cleanup := withPostgresProvider(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC()

	provider.Store(ctx, memory.MemoryUnit{
		ID: "a", Content: "alpha", MainTopic: "one",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.5,
		CreatedAt: now, AccessedAt: now,
	})
	provider.Store(ctx, memory.MemoryUnit{
		ID: "b", Content: "beta", MainTopic: "two",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.7,
		CreatedAt: now, AccessedAt: now,
	})

	results, err := provider.Recall(ctx, "", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

func TestPostgresProvider_RecallNonMatchingReturnsEmpty(t *testing.T) {
	provider, cleanup := withPostgresProvider(t)
	defer cleanup()

	ctx := context.Background()
	provider.Store(ctx, memory.MemoryUnit{
		ID: "mem-1", Content: "hello world", MainTopic: "greeting",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.5,
		CreatedAt: time.Now().UTC(), AccessedAt: time.Now().UTC(),
	})

	results, err := provider.Recall(ctx, "xyznonexistent23456789", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected 0 results for non-matching query, got %d", len(results))
	}
}

func TestPostgresProvider_GetByTier(t *testing.T) {
	provider, cleanup := withPostgresProvider(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC()

	provider.Store(ctx, memory.MemoryUnit{
		ID: "working-1", Content: "current task", MainTopic: "task",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.6,
		CreatedAt: now, AccessedAt: now,
	})
	provider.Store(ctx, memory.MemoryUnit{
		ID: "episodic-1", Content: "session summary", MainTopic: "summary",
		Tier: memory.TierEpisodic, Kind: memory.KindEpisodeSnapshot, Salience: 0.8,
		CreatedAt: now, AccessedAt: now,
	})

	results, err := provider.GetByTier(ctx, memory.TierWorking, memory.RecallOptions{})
	if err != nil {
		t.Fatalf("GetByTier: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 working tier unit, got %d", len(results))
	}
	if results[0].ID != "working-1" {
		t.Errorf("expected working-1, got %s", results[0].ID)
	}
}

func TestPostgresProvider_Forget(t *testing.T) {
	provider, cleanup := withPostgresProvider(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC()

	provider.Store(ctx, memory.MemoryUnit{
		ID: "keep", Content: "keep me", MainTopic: "keep",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.9,
		CreatedAt: now, AccessedAt: now,
	})
	provider.Store(ctx, memory.MemoryUnit{
		ID: "remove", Content: "remove me", MainTopic: "remove",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.1,
		CreatedAt: now, AccessedAt: now,
	})

	forgotten, err := provider.Forget(ctx, 0.5)
	if err != nil {
		t.Fatalf("Forget: %v", err)
	}
	if forgotten != 1 {
		t.Fatalf("expected 1 forgotten unit, got %d", forgotten)
	}

	count, _ := provider.Count(ctx)
	if count != 1 {
		t.Fatalf("expected 1 remaining unit, got %d", count)
	}
}

func TestPostgresProvider_Count(t *testing.T) {
	provider, cleanup := withPostgresProvider(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC()

	count, _ := provider.Count(ctx)
	if count != 0 {
		t.Fatalf("expected 0 at start, got %d", count)
	}

	provider.Store(ctx, memory.MemoryUnit{
		ID: "c1", Content: "one", MainTopic: "x",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.5,
		CreatedAt: now, AccessedAt: now,
	})
	provider.Store(ctx, memory.MemoryUnit{
		ID: "c2", Content: "two", MainTopic: "x",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.5,
		CreatedAt: now, AccessedAt: now,
	})

	count, _ = provider.Count(ctx)
	if count != 2 {
		t.Fatalf("expected 2, got %d", count)
	}
}

func TestPostgresProvider_UpdateUpsert(t *testing.T) {
	provider, cleanup := withPostgresProvider(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC()

	provider.Store(ctx, memory.MemoryUnit{
		ID: "upsert-1", Content: "original", MainTopic: "test",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.5,
		CreatedAt: now, AccessedAt: now,
	})

	provider.Store(ctx, memory.MemoryUnit{
		ID: "upsert-1", Content: "updated", MainTopic: "test",
		Tier: memory.TierWorking, Kind: memory.KindCaptureSlice, Salience: 0.9,
		CreatedAt: now, AccessedAt: now,
	})

	results, err := provider.Recall(ctx, "updated", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Content != "updated" {
		t.Errorf("expected content 'updated', got %q", results[0].Content)
	}
	if results[0].Salience != 0.9 {
		t.Errorf("expected salience 0.9, got %f", results[0].Salience)
	}

	count, _ := provider.Count(ctx)
	if count != 1 {
		t.Fatalf("expected 1 unit after upsert, got %d", count)
	}
}
