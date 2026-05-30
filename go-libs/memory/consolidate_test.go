package memory

import (
	"context"
	"testing"
	"time"
)

func TestSalienceConsolidatorEmpty(t *testing.T) {
	c := &SalienceConsolidator{}
	result, err := c.Consolidate(context.Background(), nil)
	if err != nil {
		t.Fatalf("Consolidate() error: %v", err)
	}
	if result != nil {
		t.Error("expected nil for empty input")
	}
}

func TestSalienceConsolidatorSingleUnit(t *testing.T) {
	c := &SalienceConsolidator{}
	unit := MemoryUnit{ID: "mem-1", Content: "test", Salience: 0.8}
	result, err := c.Consolidate(context.Background(), []MemoryUnit{unit})
	if err != nil {
		t.Fatalf("Consolidate() error: %v", err)
	}
	if result.ID != "mem-1" {
		t.Errorf("ID = %q, want %q", result.ID, "mem-1")
	}
}

func TestSalienceConsolidatorPicksHighest(t *testing.T) {
	c := &SalienceConsolidator{}
	units := []MemoryUnit{
		{ID: "low", Content: "low value", Salience: 0.3},
		{ID: "high", Content: "high value", Salience: 0.9},
		{ID: "mid", Content: "mid value", Salience: 0.6},
	}
	result, err := c.Consolidate(context.Background(), units)
	if err != nil {
		t.Fatalf("Consolidate() error: %v", err)
	}
	if result.ID != "high" {
		t.Errorf("expected highest salience unit 'high', got %q", result.ID)
	}
}

func TestSalienceConsolidatorMergesFacts(t *testing.T) {
	c := &SalienceConsolidator{}
	units := []MemoryUnit{
		{
			ID: "a", Salience: 0.8,
			TypedFacts: TypedFacts{
				Events:   []string{"event1"},
				Traits:   []string{"trait1"},
				Tensions: []string{"tension1"},
			},
		},
		{
			ID: "b", Salience: 0.6,
			TypedFacts: TypedFacts{
				Events:   []string{"event2", "event3"},
				Traits:   []string{"trait2"},
				Callbacks: []string{"cb1"},
			},
		},
	}
	result, err := c.Consolidate(context.Background(), units)
	if err != nil {
		t.Fatalf("Consolidate() error: %v", err)
	}
	if len(result.TypedFacts.Events) != 3 {
		t.Errorf("expected 3 events, got %d: %v", len(result.TypedFacts.Events), result.TypedFacts.Events)
	}
	if len(result.TypedFacts.Traits) != 2 {
		t.Errorf("expected 2 traits, got %d", len(result.TypedFacts.Traits))
	}
	if len(result.TypedFacts.Callbacks) != 1 {
		t.Errorf("expected 1 callback, got %d", len(result.TypedFacts.Callbacks))
	}
}

func TestSalienceConsolidatorMergesParticipants(t *testing.T) {
	c := &SalienceConsolidator{}
	units := []MemoryUnit{
		{ID: "a", Salience: 0.8, Participants: []string{"alice", "bob"}},
		{ID: "b", Salience: 0.6, Participants: []string{"bob", "charlie"}},
	}
	result, err := c.Consolidate(context.Background(), units)
	if err != nil {
		t.Fatalf("Consolidate() error: %v", err)
	}
	if len(result.Participants) != 3 {
		t.Errorf("expected 3 unique participants, got %d: %v", len(result.Participants), result.Participants)
	}
}

func TestSalienceConsolidatorMergesTags(t *testing.T) {
	c := &SalienceConsolidator{}
	units := []MemoryUnit{
		{ID: "a", Salience: 0.8, Tags: []string{"tag1", "tag2"}},
		{ID: "b", Salience: 0.6, Tags: []string{"tag2", "tag3"}},
	}
	result, err := c.Consolidate(context.Background(), units)
	if err != nil {
		t.Fatalf("Consolidate() error: %v", err)
	}
	if len(result.Tags) != 3 {
		t.Errorf("expected 3 unique tags, got %d", len(result.Tags))
	}
}

func TestSalienceConsolidatorEarliestTimestamp(t *testing.T) {
	now := time.Now()
	earliest := now.Add(-1 * time.Hour)
	c := &SalienceConsolidator{}
	units := []MemoryUnit{
		{ID: "a", Salience: 0.8, CreatedAt: now},
		{ID: "b", Salience: 0.6, CreatedAt: earliest},
	}
	result, err := c.Consolidate(context.Background(), units)
	if err != nil {
		t.Fatalf("Consolidate() error: %v", err)
	}
	if !result.CreatedAt.Equal(earliest) {
		t.Errorf("expected earliest timestamp, got %v", result.CreatedAt)
	}
}

func TestSalienceConsolidatorDeduplicatesFacts(t *testing.T) {
	c := &SalienceConsolidator{}
	units := []MemoryUnit{
		{ID: "a", Salience: 0.9, TypedFacts: TypedFacts{Events: []string{"same"}}},
		{ID: "b", Salience: 0.5, TypedFacts: TypedFacts{Events: []string{"same"}}},
	}
	result, err := c.Consolidate(context.Background(), units)
	if err != nil {
		t.Fatalf("Consolidate() error: %v", err)
	}
	if len(result.TypedFacts.Events) != 1 {
		t.Errorf("expected deduped events, got %d", len(result.TypedFacts.Events))
	}
}
