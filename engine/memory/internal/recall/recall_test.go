package recall

import (
	"context"
	"testing"

	"github.com/urupedev/arandu/v2/engine/memory"
)

type mockProvider struct {
	units []memory.MemoryUnit
}

func (m *mockProvider) Store(_ context.Context, _ memory.MemoryUnit) error { return nil }
func (m *mockProvider) Recall(_ context.Context, query string, _ memory.RecallOptions) ([]memory.MemoryUnit, error) {
	if query == "" {
		return m.units, nil
	}
	return m.units, nil
}
func (m *mockProvider) GetByTier(_ context.Context, _ memory.MemoryTier, _ memory.RecallOptions) ([]memory.MemoryUnit, error) {
	return nil, nil
}
func (m *mockProvider) DeleteByID(_ context.Context, _ string) error     { return nil }
func (m *mockProvider) Forget(_ context.Context, _ float64) (int, error) { return 0, nil }
func (m *mockProvider) Count(_ context.Context) (int64, error)           { return 0, nil }

func makeUnit(id string) memory.MemoryUnit {
	return memory.MemoryUnit{ID: id, Content: "test content " + id, Salience: 1.0}
}

func TestFTSCaller(t *testing.T) {
	p := &mockProvider{units: []memory.MemoryUnit{makeUnit("a"), makeUnit("b")}}
	f := &FTSCaller{Provider: p}

	results, err := f.Recall(context.Background(), "test", memory.RecallOptions{Limit: 10})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Source != "fts" {
		t.Errorf("Source = %q, want %q", results[0].Source, "fts")
	}
}

func TestHybridRecallerSingleStrategy(t *testing.T) {
	p := &mockProvider{units: []memory.MemoryUnit{makeUnit("a"), makeUnit("b"), makeUnit("c")}}
	h := HybridRecaller{
		Strategies: []Recaller{&FTSCaller{Provider: p}},
	}

	results, err := h.Recall(context.Background(), "query", memory.RecallOptions{Limit: 2})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

func TestHybridRecallerEmptyStrategies(t *testing.T) {
	h := HybridRecaller{}
	results, err := h.Recall(context.Background(), "query", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestHybridRecallerDeduplicates(t *testing.T) {
	p := &mockProvider{units: []memory.MemoryUnit{makeUnit("a"), makeUnit("b")}}
	h := HybridRecaller{
		Strategies: []Recaller{
			&FTSCaller{Provider: p},
			&FTSCaller{Provider: p}, // duplicate strategy
		},
	}

	results, err := h.Recall(context.Background(), "query", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 deduplicated results, got %d", len(results))
	}
}

func TestVectorCallerStub(t *testing.T) {
	p := &mockProvider{units: []memory.MemoryUnit{makeUnit("a"), makeUnit("b")}}
	v := &VectorCaller{
		Provider: p,
		ScoreFn:  func(_ string, _ memory.MemoryUnit) float64 { return 0 },
	}

	results, err := v.Recall(context.Background(), "query", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected 0 results (score=0), got %d", len(results))
	}
}

func TestVectorCallerWithScores(t *testing.T) {
	p := &mockProvider{units: []memory.MemoryUnit{makeUnit("a"), makeUnit("b")}}
	v := &VectorCaller{
		Provider: p,
		ScoreFn: func(_ string, unit memory.MemoryUnit) float64 {
			if unit.ID == "a" {
				return 0.9
			}
			return 0.1
		},
	}

	results, err := v.Recall(context.Background(), "query", memory.RecallOptions{})
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Source != "vector" {
		t.Errorf("Source = %q, want %q", results[0].Source, "vector")
	}
	if results[0].Unit.ID != "a" {
		t.Errorf("top result ID = %q, want %q", results[0].Unit.ID, "a")
	}
}
