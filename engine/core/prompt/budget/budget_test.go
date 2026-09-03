package budget

import (
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

func TestAllocate_EmptyLayers(t *testing.T) {
	result := Allocate(1000, nil, nil)
	if len(result.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items))
	}
}

func TestAllocate_ProportionalDistribution(t *testing.T) {
	layers := []promptcore.Layer{
		{Name: "a", Priority: 3, MaxTokens: 500, MinTokens: 0},
		{Name: "b", Priority: 1, MaxTokens: 500, MinTokens: 0},
	}
	retrieved := map[string][]promptcore.ContextItem{
		"a": {{ID: "1", Content: "x", TokenCount: 400}},
		"b": {{ID: "2", Content: "y", TokenCount: 200}},
	}

	result := Allocate(1000, layers, retrieved)

	if result.TokenUsage["a"] != 400 {
		t.Errorf("expected a to use 400 tokens, got %d", result.TokenUsage["a"])
	}
	if result.TokenUsage["b"] != 200 {
		t.Errorf("expected b to use 200 tokens, got %d", result.TokenUsage["b"])
	}
}

func TestAllocate_SurplusRedistribution(t *testing.T) {
	layers := []promptcore.Layer{
		{Name: "high", Priority: 5, MaxTokens: 500, MinTokens: 0},
		{Name: "low", Priority: 1, MaxTokens: 500, MinTokens: 0},
	}
	retrieved := map[string][]promptcore.ContextItem{
		"high": {{ID: "1", Content: "x", TokenCount: 400}},
		"low":  {{ID: "2", Content: "y", TokenCount: 50}},
	}

	result := Allocate(1000, layers, retrieved)

	if result.TokenUsage["low"] != 50 {
		t.Errorf("expected low to use 50 tokens, got %d", result.TokenUsage["low"])
	}
	if result.TokenUsage["high"] != 400 {
		t.Errorf("expected high to use 400 tokens, got %d", result.TokenUsage["high"])
	}
}

func TestAllocate_MaxTokensTruncates(t *testing.T) {
	layers := []promptcore.Layer{
		{Name: "small", Priority: 10, MaxTokens: 50, MinTokens: 0},
	}
	retrieved := map[string][]promptcore.ContextItem{
		"small": {{ID: "1", Content: "big item", TokenCount: 200}},
	}

	result := Allocate(1000, layers, retrieved)

	if result.TokenUsage["small"] != 0 {
		t.Errorf("expected 0 tokens used (item too big for budget), got %d", result.TokenUsage["small"])
	}
	if !containsStr(result.Truncated, "small") {
		t.Error("expected 'small' in truncated list")
	}
}

func TestAllocate_MinTokensFloorDropsLayer(t *testing.T) {
	layers := []promptcore.Layer{
		{Name: "big", Priority: 5, MaxTokens: 500, MinTokens: 0},
		{Name: "small", Priority: 1, MaxTokens: 500, MinTokens: 50},
	}
	retrieved := map[string][]promptcore.ContextItem{
		"big":   {{ID: "1", Content: "x", TokenCount: 300}},
		"small": {{ID: "2", Content: "y", TokenCount: 10}},
	}

	result := Allocate(1000, layers, retrieved)

	if result.TokenUsage["small"] != 0 {
		t.Errorf("expected small to be dropped (below min_tokens), got %d", result.TokenUsage["small"])
	}
	if len(result.Items["small"]) != 0 {
		t.Errorf("expected 0 items for small, got %d", len(result.Items["small"]))
	}
}

func TestAllocate_EmptyRetrieved(t *testing.T) {
	layers := []promptcore.Layer{
		{Name: "empty", Priority: 1, MaxTokens: 100, MinTokens: 0},
	}
	result := Allocate(1000, layers, nil)

	if result.TokenUsage["empty"] != 0 {
		t.Errorf("expected 0 tokens used, got %d", result.TokenUsage["empty"])
	}
	if len(result.Items["empty"]) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items["empty"]))
	}
}

func TestAllocate_SortsByRelevance(t *testing.T) {
	layers := []promptcore.Layer{
		{Name: "layer", Priority: 1, MaxTokens: 50, MinTokens: 0},
	}
	retrieved := map[string][]promptcore.ContextItem{
		"layer": {
			{ID: "low", Content: "low", TokenCount: 30, Relevance: 0.2},
			{ID: "high", Content: "high", TokenCount: 30, Relevance: 0.9},
		},
	}

	result := Allocate(100, layers, retrieved)

	if len(result.Items["layer"]) != 1 {
		t.Fatalf("expected 1 item, got %d", len(result.Items["layer"]))
	}
	if result.Items["layer"][0].ID != "high" {
		t.Errorf("expected highest relevance item kept, got %q", result.Items["layer"][0].ID)
	}
}
