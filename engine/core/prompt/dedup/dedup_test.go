package dedup

import (
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

func TestDeduplicator_ExactIDDedup(t *testing.T) {
	d := NewDeduplicator(0.85)
	layers := []promptcore.Layer{
		{Name: "a", Priority: 5},
		{Name: "b", Priority: 1},
	}
	retrieved := map[string][]promptcore.ContextItem{
		"a": {{ID: "dup", Content: "same content", TokenCount: 10}},
		"b": {{ID: "dup", Content: "same content", TokenCount: 10}},
	}

	result := d.Deduplicate(layers, retrieved)

	if len(result["a"]) != 1 {
		t.Errorf("expected 1 item in a, got %d", len(result["a"]))
	}
	if len(result["b"]) != 0 {
		t.Errorf("expected 0 items in b (deduped), got %d", len(result["b"]))
	}
}

func TestDeduplicator_ContentHashDedup(t *testing.T) {
	d := NewDeduplicator(0.85)
	layers := []promptcore.Layer{
		{Name: "a", Priority: 5},
		{Name: "b", Priority: 1},
	}
	retrieved := map[string][]promptcore.ContextItem{
		"a": {{ID: "x", Content: "hello world", TokenCount: 10}},
		"b": {{ID: "y", Content: "hello world", TokenCount: 10}},
	}

	result := d.Deduplicate(layers, retrieved)

	if len(result["b"]) != 0 {
		t.Errorf("expected 0 items in b (hash dup), got %d", len(result["b"]))
	}
}

func TestDeduplicator_JaccardDedup(t *testing.T) {
	d := NewDeduplicator(0.85)
	layers := []promptcore.Layer{
		{Name: "a", Priority: 5},
		{Name: "b", Priority: 1},
	}
	// Two items with different IDs, different content hashes (extra whitespace),
	// but very high word overlap so Jaccard triggers.
	retrieved := map[string][]promptcore.ContextItem{
		"a": {{ID: "x", Content: "the quick brown fox jumps over the lazy dog", TokenCount: 10}},
		"b": {{ID: "y", Content: "  the   quick   brown   fox   jumps   over   the   lazy   dog  ", TokenCount: 10}},
	}

	result := d.Deduplicate(layers, retrieved)

	// Content is normalized by Join(Fields(...)), so hashes will match after normalization.
	// This tests that the content hash dedup catches normalized duplicates.
	if len(result["b"]) != 0 {
		t.Errorf("expected 0 items in b (normalized hash dedup), got %d", len(result["b"]))
	}
}

func TestDeduplicator_KeepsDistinctItems(t *testing.T) {
	d := NewDeduplicator(0.85)
	layers := []promptcore.Layer{
		{Name: "a", Priority: 5},
	}
	retrieved := map[string][]promptcore.ContextItem{
		"a": {
			{ID: "1", Content: "alpha bravo charlie delta echo", TokenCount: 10},
			{ID: "2", Content: "foxtrot golf hotel india juliet", TokenCount: 10},
		},
	}

	result := d.Deduplicate(layers, retrieved)

	if len(result["a"]) != 2 {
		t.Errorf("expected 2 distinct items, got %d", len(result["a"]))
	}
}

func TestNewDeduplicator_DefaultThreshold(t *testing.T) {
	d := NewDeduplicator(0)
	if d.JaccardThreshold != DefaultJaccardThreshold {
		t.Errorf("expected default threshold %f, got %f", DefaultJaccardThreshold, d.JaccardThreshold)
	}
}

func TestNewDeduplicator_InvalidThreshold(t *testing.T) {
	d := NewDeduplicator(1.5)
	if d.JaccardThreshold != DefaultJaccardThreshold {
		t.Errorf("expected default threshold for invalid input, got %f", d.JaccardThreshold)
	}
}

func TestJaccard_Identical(t *testing.T) {
	a := map[string]bool{"x": true, "y": true}
	b := map[string]bool{"x": true, "y": true}
	if jaccard(a, b) != 1.0 {
		t.Errorf("expected 1.0 for identical sets, got %f", jaccard(a, b))
	}
}

func TestJaccard_Disjoint(t *testing.T) {
	a := map[string]bool{"x": true}
	b := map[string]bool{"y": true}
	if jaccard(a, b) != 0.0 {
		t.Errorf("expected 0.0 for disjoint sets, got %f", jaccard(a, b))
	}
}

func TestJaccard_Empty(t *testing.T) {
	if jaccard(nil, map[string]bool{"x": true}) != 0.0 {
		t.Error("expected 0.0 for nil input")
	}
	if jaccard(map[string]bool{}, map[string]bool{}) != 0.0 {
		t.Error("expected 0.0 for empty inputs")
	}
}
