package prompt

import (
	"testing"
)

func TestNewDeduplicatorDefaultThreshold(t *testing.T) {
	d := NewDeduplicator(0)
	if d.JaccardThreshold != 0.85 {
		t.Errorf("default threshold = %f, want 0.85", d.JaccardThreshold)
	}
}

func TestNewDeduplicatorCustomThreshold(t *testing.T) {
	d := NewDeduplicator(0.7)
	if d.JaccardThreshold != 0.7 {
		t.Errorf("threshold = %f, want 0.7", d.JaccardThreshold)
	}
}

func TestDeduplicateExactIDDup(t *testing.T) {
	d := NewDeduplicator(0.85)
	layers := []Layer{
		{Name: "a", Priority: 100},
		{Name: "b", Priority: 50},
	}
	retrieved := map[string][]ContextItem{
		"a": {{ID: "dup", Content: "hello", Relevance: 1.0, TokenCount: 10}},
		"b": {{ID: "dup", Content: "hello", Relevance: 0.5, TokenCount: 10}},
	}

	result := d.Deduplicate(layers, retrieved)

	if len(result["a"]) != 1 {
		t.Errorf("layer a: expected 1 item, got %d", len(result["a"]))
	}
	if len(result["b"]) != 0 {
		t.Errorf("layer b: expected 0 items (deduped), got %d", len(result["b"]))
	}
}

func TestDeduplicateContentHashDup(t *testing.T) {
	d := NewDeduplicator(0.85)
	layers := []Layer{
		{Name: "a", Priority: 100},
		{Name: "b", Priority: 50},
	}
	retrieved := map[string][]ContextItem{
		"a": {{ID: "id1", Content: "same content here", Relevance: 1.0, TokenCount: 10}},
		"b": {{ID: "id2", Content: "same content here", Relevance: 0.5, TokenCount: 10}},
	}

	result := d.Deduplicate(layers, retrieved)

	total := len(result["a"]) + len(result["b"])
	if total != 1 {
		t.Errorf("expected 1 item total after hash dedup, got %d", total)
	}
}

func TestDeduplicateKeepsDifferentContent(t *testing.T) {
	d := NewDeduplicator(0.85)
	layers := []Layer{
		{Name: "a", Priority: 100},
		{Name: "b", Priority: 50},
	}
	retrieved := map[string][]ContextItem{
		"a": {{ID: "id1", Content: "completely different topic A", Relevance: 1.0, TokenCount: 10}},
		"b": {{ID: "id2", Content: "completely different topic B", Relevance: 0.5, TokenCount: 10}},
	}

	result := d.Deduplicate(layers, retrieved)

	total := len(result["a"]) + len(result["b"])
	if total != 2 {
		t.Errorf("expected 2 items (different content), got %d", total)
	}
}

func TestDeduplicatePreservesHigherPriority(t *testing.T) {
	d := NewDeduplicator(0.85)
	layers := []Layer{
		{Name: "high", Priority: 100},
		{Name: "low", Priority: 50},
	}
	retrieved := map[string][]ContextItem{
		"high": {{ID: "h1", Content: "important doc", Relevance: 1.0, TokenCount: 10}},
		"low":  {{ID: "l1", Content: "important doc", Relevance: 0.3, TokenCount: 10}},
	}

	result := d.Deduplicate(layers, retrieved)

	if len(result["high"]) != 1 {
		t.Error("high priority layer should keep its item")
	}
	if len(result["low"]) != 0 {
		t.Error("low priority layer should lose the duplicate")
	}
}
