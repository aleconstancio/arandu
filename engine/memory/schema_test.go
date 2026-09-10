/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import "testing"

func TestSparsifyEnforcer(t *testing.T) {
	enforcer := DefaultSparsifyEnforcer()

	unit := MemoryUnit{
		TypedFacts: TypedFacts{
			Events:    []string{"e1", "e2", "e3", "e4", "e5"},
			Traits:    []string{"t1", "t2", "t3"},
			Tensions:  []string{"tn1", "tn2", "tn3"},
			Callbacks: []string{"c1", "c2"},
		},
		OpenLoops: []OpenLoop{
			{Label: "l1"}, {Label: "l2"}, {Label: "l3"}, {Label: "l4"},
		},
	}

	enforcer.Enforce(&unit)

	if len(unit.TypedFacts.Events) != 3 {
		t.Errorf("expected 3 events, got %d", len(unit.TypedFacts.Events))
	}
	if len(unit.TypedFacts.Traits) != 2 {
		t.Errorf("expected 2 traits, got %d", len(unit.TypedFacts.Traits))
	}
	if len(unit.TypedFacts.Tensions) != 2 {
		t.Errorf("expected 2 tensions, got %d", len(unit.TypedFacts.Tensions))
	}
	if len(unit.TypedFacts.Callbacks) != 1 {
		t.Errorf("expected 1 callback, got %d", len(unit.TypedFacts.Callbacks))
	}
	if len(unit.OpenLoops) != 3 {
		t.Errorf("expected 3 open loops, got %d", len(unit.OpenLoops))
	}
}

func TestSparsifyEnforcerNoOpWhenUnderLimits(t *testing.T) {
	enforcer := DefaultSparsifyEnforcer()

	unit := MemoryUnit{
		TypedFacts: TypedFacts{
			Events:    []string{"e1"},
			Traits:    []string{"t1"},
			Tensions:  []string{"tn1"},
			Callbacks: []string{"c1"},
		},
		OpenLoops: []OpenLoop{{Label: "l1"}},
	}

	enforcer.Enforce(&unit)

	if len(unit.TypedFacts.Events) != 1 {
		t.Errorf("expected 1 event, got %d", len(unit.TypedFacts.Events))
	}
}

func TestCapsuleSignalScore(t *testing.T) {
	tests := []struct {
		name     string
		unit     MemoryUnit
		expected float64
	}{
		{
			name:     "empty",
			unit:     MemoryUnit{},
			expected: 0,
		},
		{
			name: "events only",
			unit: MemoryUnit{
				TypedFacts: TypedFacts{Events: []string{"a", "b"}},
			},
			expected: 2,
		},
		{
			name: "mixed",
			unit: MemoryUnit{
				TypedFacts: TypedFacts{
					Events:    []string{"a"},
					Traits:    []string{"t1", "t2"},
					Tensions:  []string{"tn1"},
					Callbacks: []string{"c1"},
				},
				OpenLoops: []OpenLoop{{Label: "ol1"}},
			},
			expected: 13, // events(1) + callbacks(1) + traits(2*3=6) + tensions(1*3=3) + openLoops(1*2=2)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := CapsuleSignalScore(tt.unit)
			if score != tt.expected {
				t.Errorf("expected score %f, got %f", tt.expected, score)
			}
		})
	}
}

func TestDetermineCapsuleKind(t *testing.T) {
	tests := []struct {
		name     string
		unit     MemoryUnit
		dayDate  string
		expected MemoryCapsuleKind
	}{
		{
			name:     "low score no day",
			unit:     MemoryUnit{TypedFacts: TypedFacts{Events: []string{"a"}}},
			dayDate:  "",
			expected: KindCaptureSlice,
		},
		{
			name:     "low score with day",
			unit:     MemoryUnit{TypedFacts: TypedFacts{Events: []string{"a"}}},
			dayDate:  "2026-01-01",
			expected: KindDailySummary,
		},
		{
			name: "medium score",
			unit: MemoryUnit{
				TypedFacts: TypedFacts{
					Events: []string{"a", "b"},
				},
				OpenLoops: []OpenLoop{{Label: "ol1"}},
			},
			dayDate:  "",
			expected: KindTopicSummary,
		},
		{
			name: "high score",
			unit: MemoryUnit{
				TypedFacts: TypedFacts{
					Events:    []string{"a", "b", "c"},
					Traits:    []string{"t1", "t2"},
					Tensions:  []string{"tn1", "tn2"},
					Callbacks: []string{"c1"},
				},
			},
			dayDate:  "",
			expected: KindEpisodeSnapshot,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind := DetermineCapsuleKind(tt.unit, tt.dayDate)
			if kind != tt.expected {
				t.Errorf("expected kind %q, got %q", tt.expected, kind)
			}
		})
	}
}
