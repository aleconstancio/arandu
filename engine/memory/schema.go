/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

// CapsuleSchema is the JSON schema for LLM-based capsule compilation.
var CapsuleSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"main_topic": map[string]any{
			"type":        "string",
			"description": "The primary topic of this memory segment",
		},
		"participants": map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": "People involved in this segment",
		},
		"mood": map[string]any{
			"type":        "string",
			"description": "The emotional tone of the segment",
		},
		"typed_facts": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"events":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"traits":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"tensions":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"callbacks": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			},
		},
		"open_loops": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"label":     map[string]any{"type": "string"},
					"status":    map[string]any{"type": "string"},
					"owner":     map[string]any{"type": "string"},
					"next_step": map[string]any{"type": "string"},
				},
			},
		},
	},
	"required": []string{"main_topic"},
}

// SparsifyEnforcer enforces hard field limits on memory units.
type SparsifyEnforcer struct {
	MaxEvents      int
	MaxTraits      int
	MaxTensions    int
	MaxCallbacks   int
	MaxOpenLoops   int
}

// DefaultSparsifyEnforcer returns a SparsifyEnforcer with standard limits.
func DefaultSparsifyEnforcer() *SparsifyEnforcer {
	return &SparsifyEnforcer{
		MaxEvents:    3,
		MaxTraits:    2,
		MaxTensions:  2,
		MaxCallbacks: 1,
		MaxOpenLoops: 3,
	}
}

// Enforce applies hard field limits to a MemoryUnit.
func (e *SparsifyEnforcer) Enforce(unit *MemoryUnit) {
	unit.TypedFacts.Events = truncateSlice(unit.TypedFacts.Events, e.MaxEvents)
	unit.TypedFacts.Traits = truncateSlice(unit.TypedFacts.Traits, e.MaxTraits)
	unit.TypedFacts.Tensions = truncateSlice(unit.TypedFacts.Tensions, e.MaxTensions)
	unit.TypedFacts.Callbacks = truncateSlice(unit.TypedFacts.Callbacks, e.MaxCallbacks)
	unit.OpenLoops = truncateOpenLoops(unit.OpenLoops, e.MaxOpenLoops)
}

// CapsuleSignalScore computes a signal score for a memory unit.
// Events + Callbacks + 2*openLoops + 3*traits + 3*tensions.
func CapsuleSignalScore(unit MemoryUnit) float64 {
	score := float64(len(unit.TypedFacts.Events))
	score += float64(len(unit.TypedFacts.Callbacks))
	score += 2.0 * float64(len(unit.OpenLoops))
	score += 3.0 * float64(len(unit.TypedFacts.Traits))
	score += 3.0 * float64(len(unit.TypedFacts.Tensions))
	return score
}

// DetermineCapsuleKind classifies a memory unit based on its signal score.
func DetermineCapsuleKind(unit MemoryUnit, dayDate string) MemoryCapsuleKind {
	score := CapsuleSignalScore(unit)

	if score >= 6 {
		return KindEpisodeSnapshot
	}
	if score >= 3 {
		return KindTopicSummary
	}
	if dayDate != "" {
		return KindDailySummary
	}
	return KindCaptureSlice
}

func truncateSlice(s []string, max int) []string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func truncateOpenLoops(loops []OpenLoop, max int) []OpenLoop {
	if len(loops) <= max {
		return loops
	}
	return loops[:max]
}
