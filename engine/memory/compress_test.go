/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import (
	"context"
	"testing"
	"time"
)

func TestObserverEstimateTokens(t *testing.T) {
	o := DefaultObserver()
	unit := MemoryUnit{
		Content:    "hello world",
		TypedFacts: TypedFacts{Events: []string{"e1", "e2"}, Traits: []string{"t1"}},
	}
	tokens := o.EstimateTokens(unit)
	if tokens <= 0 {
		t.Errorf("expected positive token estimate, got %d", tokens)
	}
}

func TestObserverShouldCompressByUnitCount(t *testing.T) {
	o := &Observer{UnitThreshold: 5, TokenThreshold: 100000}
	units := make([]MemoryUnit, 5)
	for i := range units {
		units[i] = MemoryUnit{Content: "x"}
	}
	if !o.ShouldCompress(units) {
		t.Error("expected ShouldCompress=true when unit count >= threshold")
	}
}

func TestObserverShouldCompressByTokenCount(t *testing.T) {
	o := &Observer{UnitThreshold: 100, TokenThreshold: 10, EstTokensPerChar: 1.0}
	units := []MemoryUnit{{Content: "this is a long enough string to trigger compression"}}
	if !o.ShouldCompress(units) {
		t.Error("expected ShouldCompress=true when token count >= threshold")
	}
}

func TestObserverShouldNotCompress(t *testing.T) {
	o := &Observer{UnitThreshold: 100, TokenThreshold: 10000}
	units := []MemoryUnit{{Content: "short"}}
	if o.ShouldCompress(units) {
		t.Error("expected ShouldCompress=false for small input")
	}
}

func TestObserverSelectCompressionBatch(t *testing.T) {
	o := DefaultObserver()
	units := []MemoryUnit{
		{ID: "low", Salience: 0.2},
		{ID: "high", Salience: 0.9},
		{ID: "mid", Salience: 0.5},
	}
	batch := o.SelectCompressionBatch(units, 2)
	if len(batch) != 2 {
		t.Fatalf("expected batch size 2, got %d", len(batch))
	}
	if batch[0].ID != "low" {
		t.Errorf("expected lowest salience first, got %q", batch[0].ID)
	}
	if batch[1].ID != "mid" {
		t.Errorf("expected mid salience second, got %q", batch[1].ID)
	}
}

func TestObserverSelectCompressionBatchEmpty(t *testing.T) {
	o := DefaultObserver()
	batch := o.SelectCompressionBatch(nil, 5)
	if batch != nil {
		t.Errorf("expected nil batch for empty input, got %v", batch)
	}
}

func TestReflectorDeduplicateExact(t *testing.T) {
	r := DefaultReflector()
	items := []string{"Alice visited the museum yesterday", "Bob cooked dinner at home", "Alice visited the museum yesterday"}
	result := r.Deduplicate(items)
	// "Alice visited the museum yesterday" appears twice and is identical, so it deduplicates to 1 copy.
	if len(result) != 2 {
		t.Errorf("expected 2 unique items, got %d: %v", len(result), result)
	}
	seen := make(map[string]bool)
	for _, item := range result {
		seen[item] = true
	}
	if !seen["Alice visited the museum yesterday"] || !seen["Bob cooked dinner at home"] {
		t.Errorf("expected both distinct items, got %v", result)
	}
}

func TestReflectorDeduplicateSimilar(t *testing.T) {
	r := &Reflector{SimilarityThreshold: 0.6}
	items := []string{
		"Alice went to the store",
		"Alice went to the store yesterday",
		"Bob bought a car",
	}
	result := r.Deduplicate(items)
	// The first two are very similar and should be merged.
	if len(result) > 2 {
		t.Errorf("expected at most 2 items after dedup, got %d: %v", len(result), result)
	}
}

func TestReflectorDeduplicateEmpty(t *testing.T) {
	r := DefaultReflector()
	result := r.Deduplicate(nil)
	if result != nil {
		t.Errorf("expected nil for nil input, got %v", result)
	}
}

func TestReflectorDeduplicateSingle(t *testing.T) {
	r := DefaultReflector()
	result := r.Deduplicate([]string{"only"})
	if len(result) != 1 || result[0] != "only" {
		t.Errorf("expected [only], got %v", result)
	}
}

func TestReflectorMergeUnits(t *testing.T) {
	r := DefaultReflector()
	units := []MemoryUnit{
		{
			ID: "a", Salience: 0.8,
			TypedFacts: TypedFacts{
				Events:   []string{"event1"},
				Traits:   []string{"trait1"},
				Tensions: []string{"tension1"},
			},
			Participants: []string{"alice"},
			Tags:         []string{"tag1"},
		},
		{
			ID: "b", Salience: 0.6,
			TypedFacts: TypedFacts{
				Events:    []string{"event1", "event2"}, // event1 is duplicate
				Traits:    []string{"trait2"},
				Callbacks: []string{"cb1"},
			},
			Participants: []string{"alice", "bob"}, // alice is duplicate
			Tags:         []string{"tag1", "tag2"}, // tag1 is duplicate
		},
	}

	result, err := r.MergeUnits(units)
	if err != nil {
		t.Fatalf("MergeUnits() error: %v", err)
	}

	if result.ID != "a" {
		t.Errorf("expected base ID 'a', got %q", result.ID)
	}
	if len(result.TypedFacts.Events) != 2 {
		t.Errorf("expected 2 unique events, got %d", len(result.TypedFacts.Events))
	}
	if len(result.TypedFacts.Traits) != 2 {
		t.Errorf("expected 2 unique traits, got %d", len(result.TypedFacts.Traits))
	}
	if len(result.Participants) != 2 {
		t.Errorf("expected 2 unique participants, got %d", len(result.Participants))
	}
	if len(result.Tags) != 2 {
		t.Errorf("expected 2 unique tags, got %d", len(result.Tags))
	}
}

func TestReflectorMergeUnitsEmpty(t *testing.T) {
	r := DefaultReflector()
	result, err := r.MergeUnits(nil)
	if err != nil {
		t.Fatalf("MergeUnits() error: %v", err)
	}
	if result != nil {
		t.Error("expected nil for empty input")
	}
}

func TestReflectorMergeUnitsSingle(t *testing.T) {
	r := DefaultReflector()
	unit := MemoryUnit{ID: "only", Content: "test"}
	result, err := r.MergeUnits([]MemoryUnit{unit})
	if err != nil {
		t.Fatalf("MergeUnits() error: %v", err)
	}
	if result.ID != "only" {
		t.Errorf("expected ID 'only', got %q", result.ID)
	}
}

func TestReflectorMergeUnitsDeduplicatesOpenLoops(t *testing.T) {
	r := DefaultReflector()
	units := []MemoryUnit{
		{
			ID: "a", Salience: 0.9,
			OpenLoops: []OpenLoop{{Label: "fix bug", Status: "open", NextStep: "review"}},
		},
		{
			ID: "b", Salience: 0.5,
			OpenLoops: []OpenLoop{
				{Label: "fix bug", Status: "open", NextStep: "review"},
				{Label: "write docs", Status: "pending", NextStep: "draft"},
			},
		},
	}

	result, err := r.MergeUnits(units)
	if err != nil {
		t.Fatalf("MergeUnits() error: %v", err)
	}
	if len(result.OpenLoops) != 2 {
		t.Errorf("expected 2 unique open loops, got %d", len(result.OpenLoops))
	}
}

func TestReflectorMergeUnitsPreservesEarliestTimestamp(t *testing.T) {
	now := time.Now()
	earlier := now.Add(-2 * time.Hour)
	r := DefaultReflector()
	units := []MemoryUnit{
		{ID: "a", Salience: 0.8, CreatedAt: now},
		{ID: "b", Salience: 0.6, CreatedAt: earlier},
	}
	result, err := r.MergeUnits(units)
	if err != nil {
		t.Fatalf("MergeUnits() error: %v", err)
	}
	if !result.CreatedAt.Equal(earlier) {
		t.Errorf("expected earliest timestamp %v, got %v", earlier, result.CreatedAt)
	}
}

func TestReflectorMergeUnitsPreservesHighestSalience(t *testing.T) {
	r := DefaultReflector()
	units := []MemoryUnit{
		{ID: "a", Salience: 0.3},
		{ID: "b", Salience: 0.9},
	}
	result, err := r.MergeUnits(units)
	if err != nil {
		t.Fatalf("MergeUnits() error: %v", err)
	}
	if result.Salience != 0.9 {
		t.Errorf("expected highest salience 0.9, got %f", result.Salience)
	}
}

func TestReflectorSimilarityIdentical(t *testing.T) {
	r := DefaultReflector()
	s := r.similarity("hello", "hello")
	if s != 1.0 {
		t.Errorf("expected 1.0 for identical strings, got %f", s)
	}
}

func TestReflectorSimilarityEmpty(t *testing.T) {
	r := DefaultReflector()
	s := r.similarity("", "hello")
	if s != 0.0 {
		t.Errorf("expected 0.0 for empty string, got %f", s)
	}
}

func TestReflectorSimilarityDifferent(t *testing.T) {
	r := DefaultReflector()
	s := r.similarity("aaa", "zzz")
	if s >= 0.1 {
		t.Errorf("expected low similarity for different strings, got %f", s)
	}
}

func TestReflectorSimilarityCaseInsensitive(t *testing.T) {
	r := DefaultReflector()
	s := r.similarity("Hello", "hello")
	if s != 1.0 {
		t.Errorf("expected 1.0 for case-only difference, got %f", s)
	}
}

// mockProvider implements MemoryProvider for testing.
type mockProvider struct {
	units []MemoryUnit
}

func (m *mockProvider) Store(_ context.Context, unit MemoryUnit) error {
	m.units = append(m.units, unit)
	return nil
}

func (m *mockProvider) Recall(_ context.Context, _ string, opts RecallOptions) ([]MemoryUnit, error) {
	var result []MemoryUnit
	for _, u := range m.units {
		if opts.Before != nil && u.CreatedAt.After(*opts.Before) {
			continue
		}
		result = append(result, u)
	}
	if opts.Limit > 0 && len(result) > opts.Limit {
		result = result[:opts.Limit]
	}
	return result, nil
}

func (m *mockProvider) GetByTier(_ context.Context, _ MemoryTier, _ RecallOptions) ([]MemoryUnit, error) {
	return nil, nil
}

func (m *mockProvider) DeleteByID(_ context.Context, _ string) error { return nil }

func (m *mockProvider) Forget(_ context.Context, _ float64) (int, error) { return 0, nil }

func (m *mockProvider) Count(_ context.Context) (int64, error) {
	return int64(len(m.units)), nil
}

func TestGetObservationsAsOf(t *testing.T) {
	now := time.Now()
	earlier := now.Add(-1 * time.Hour)
	later := now.Add(1 * time.Hour)

	provider := &mockProvider{
		units: []MemoryUnit{
			{ID: "old", CreatedAt: earlier},
			{ID: "current", CreatedAt: now},
			{ID: "future", CreatedAt: later},
		},
	}

	result, err := GetObservationsAsOf(context.Background(), provider, now)
	if err != nil {
		t.Fatalf("GetObservationsAsOf() error: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 units at or before now, got %d", len(result))
	}
	for _, u := range result {
		if u.ID == "future" {
			t.Error("future unit should not be returned")
		}
	}
}
