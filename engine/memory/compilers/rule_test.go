/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package compilers

import (
	"context"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/engine/memory"
)

func TestRuleBasedCompiler(t *testing.T) {
	compiler := NewRuleBasedCompiler()
	ctx := context.Background()

	segment := memory.Segment{
		ID:        "seg-1",
		Reason:    "test segment",
		StartTime: time.Now().Add(-time.Minute),
		EndTime:   time.Now(),
		Observations: []memory.Observation{
			{
				Kind:      memory.ObsTurn,
				Content:   "hello there everyone",
				Metadata:  map[string]any{"author": "alice"},
				Timestamp: time.Now(),
			},
			{
				Kind:      memory.ObsTurn,
				Content:   "how are you doing today",
				Metadata:  map[string]any{"author": "bob"},
				Timestamp: time.Now(),
			},
			{
				Kind:      memory.ObsDecision,
				Content:   "we decided to go with option A",
				Metadata:  map[string]any{"author": "alice"},
				Timestamp: time.Now(),
			},
		},
	}

	unit, err := compiler.Compile(ctx, segment)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if unit.ID != "seg-1" {
		t.Errorf("expected ID seg-1, got %q", unit.ID)
	}
	if unit.Tier != memory.TierEpisodic {
		t.Errorf("expected tier episodic, got %q", unit.Tier)
	}
	if unit.Kind != memory.KindEpisodeSnapshot {
		t.Errorf("expected kind episode_snapshot, got %q", unit.Kind)
	}
	if unit.Mood != "neutral" {
		t.Errorf("expected mood neutral, got %q", unit.Mood)
	}
	if unit.Source != "rule_compiler" {
		t.Errorf("expected source rule_compiler, got %q", unit.Source)
	}

	// Should have 2 unique participants (alice, bob)
	if len(unit.Participants) != 2 {
		t.Errorf("expected 2 participants, got %d: %v", len(unit.Participants), unit.Participants)
	}

	// Content should combine all observations
	if unit.Content == "" {
		t.Error("expected non-empty content")
	}

	// TypedFacts should have events from turn observations
	if len(unit.TypedFacts.Events) != 2 {
		t.Errorf("expected 2 events, got %d", len(unit.TypedFacts.Events))
	}

	// Most common kind is turn (2x), so topic should be "turn"
	if unit.MainTopic != "turn" {
		t.Errorf("expected main topic 'turn', got %q", unit.MainTopic)
	}
}
