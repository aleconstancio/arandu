package prompt

import (
	"testing"
)

func TestAllocateEmptyLayers(t *testing.T) {
	result := Allocate(1000, nil, nil)
	if len(result.Items) != 0 {
		t.Errorf("expected empty items, got %d", len(result.Items))
	}
}

func TestAllocateBasic(t *testing.T) {
	layers := []Layer{
		{Name: "docs", Priority: 100, MaxTokens: 5000, MinTokens: 0},
		{Name: "memory", Priority: 50, MaxTokens: 3000, MinTokens: 0},
	}
	retrieved := map[string][]ContextItem{
		"docs": {
			{ID: "d1", Content: "doc1", Relevance: 0.9, TokenCount: 200},
			{ID: "d2", Content: "doc2", Relevance: 0.7, TokenCount: 300},
		},
		"memory": {
			{ID: "m1", Content: "mem1", Relevance: 0.8, TokenCount: 150},
		},
	}

	result := Allocate(1000, layers, retrieved)

	if len(result.Items) != 2 {
		t.Fatalf("expected 2 layers, got %d", len(result.Items))
	}
	if len(result.Items["docs"]) == 0 {
		t.Error("expected docs layer to have items")
	}
	if len(result.Items["memory"]) == 0 {
		t.Error("expected memory layer to have items")
	}
}

func TestAllocateRespectsBudget(t *testing.T) {
	layers := []Layer{
		{Name: "a", Priority: 100, MaxTokens: 10000, MinTokens: 0},
		{Name: "b", Priority: 100, MaxTokens: 10000, MinTokens: 0},
	}
	retrieved := map[string][]ContextItem{
		"a": {{ID: "a1", Content: "a", Relevance: 1.0, TokenCount: 4000}},
		"b": {{ID: "b1", Content: "b", Relevance: 1.0, TokenCount: 4000}},
	}

	result := Allocate(5000, layers, retrieved)

	totalUsed := 0
	for _, used := range result.TokenUsage {
		totalUsed += used
	}
	if totalUsed > 5000 {
		t.Errorf("total token usage %d exceeds budget 5000", totalUsed)
	}
}

func TestAllocatePassesItemsThrough(t *testing.T) {
	// Allocator no longer performs global dedup (Deduplicator handles that upstream).
	// Items with different IDs in different layers should both appear.
	layers := []Layer{
		{Name: "high", Priority: 100, MaxTokens: 5000, MinTokens: 0},
		{Name: "low", Priority: 50, MaxTokens: 5000, MinTokens: 0},
	}
	retrieved := map[string][]ContextItem{
		"high": {{ID: "id-1", Content: "high version", Relevance: 1.0, TokenCount: 100}},
		"low":  {{ID: "id-2", Content: "low version", Relevance: 0.5, TokenCount: 100}},
	}

	result := Allocate(10000, layers, retrieved)

	if len(result.Items["high"]) != 1 {
		t.Errorf("high layer: expected 1 item, got %d", len(result.Items["high"]))
	}
	if len(result.Items["low"]) != 1 {
		t.Errorf("low layer: expected 1 item, got %d", len(result.Items["low"]))
	}
}

func TestAllocateTruncatesToFitBudget(t *testing.T) {
	layers := []Layer{
		{Name: "docs", Priority: 100, MaxTokens: 100, MinTokens: 0},
	}
	retrieved := map[string][]ContextItem{
		"docs": {
			{ID: "d1", Content: "d1", Relevance: 0.9, TokenCount: 60},
			{ID: "d2", Content: "d2", Relevance: 0.8, TokenCount: 60},
			{ID: "d3", Content: "d3", Relevance: 0.7, TokenCount: 60},
		},
	}

	result := Allocate(100, layers, retrieved)

	if len(result.Items["docs"]) > 1 {
		t.Errorf("expected at most 1 item in truncated layer, got %d", len(result.Items["docs"]))
	}
	if len(result.Truncated) == 0 {
		t.Error("expected truncated to be non-empty")
	}
}

func TestContextWindowAssemblyBudget(t *testing.T) {
	w := ContextWindow{
		ModelLimit:      128000,
		ResponseReserve: 4096,
		ExternalTokens:  1000,
	}

	budget := w.AssemblyBudget()
	expected := 128000 - 4096 - 1000
	if budget != expected {
		t.Errorf("AssemblyBudget() = %d, want %d", budget, expected)
	}
}

func TestContextWindowWithPreamble(t *testing.T) {
	w := ContextWindow{ModelLimit: 128000, ResponseReserve: 4096}
	w2 := w.WithPreamble(500)

	if w.PreambleTokens != 0 {
		t.Error("original should not be modified")
	}
	if w2.PreambleTokens != 500 {
		t.Errorf("WithPreamble() preamble = %d, want 500", w2.PreambleTokens)
	}
	if w2.AssemblyBudget() != 128000-4096-500 {
		t.Errorf("AssemblyBudget() = %d, want %d", w2.AssemblyBudget(), 128000-4096-500)
	}
}

func TestContextWindowNegativeBudgetClampsToZero(t *testing.T) {
	w := ContextWindow{
		ModelLimit:      100,
		ResponseReserve: 200,
	}
	if w.AssemblyBudget() != 0 {
		t.Errorf("AssemblyBudget() = %d, want 0 (clamped)", w.AssemblyBudget())
	}
}
