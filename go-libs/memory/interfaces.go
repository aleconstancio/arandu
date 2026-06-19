/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import (
	"context"
	"time"
)

// MemoryProvider is the storage backend interface.
type MemoryProvider interface {
	Store(ctx context.Context, unit MemoryUnit) error
	Recall(ctx context.Context, query string, opts RecallOptions) ([]MemoryUnit, error)
	GetByTier(ctx context.Context, tier MemoryTier, opts RecallOptions) ([]MemoryUnit, error)
	DeleteByID(ctx context.Context, id string) error
	Forget(ctx context.Context, threshold float64) (int, error)
	Count(ctx context.Context) (int64, error)
}

// RecallOptions controls memory recall behavior.
type RecallOptions struct {
	Limit       int
	MinSalience float64
	Tags        []string
	Before      *time.Time
	After       *time.Time
	Tiers       []MemoryTier
}

// Segmenter splits raw observations into compilable segments.
type Segmenter interface {
	Segment(ctx context.Context, observations []Observation) ([]Segment, error)
}

// Compiler turns a segment into a MemoryUnit.
type Compiler interface {
	Compile(ctx context.Context, segment Segment) (*MemoryUnit, error)
}

// Consolidator merges multiple MemoryUnits into a summary.
type Consolidator interface {
	Consolidate(ctx context.Context, units []MemoryUnit) (*MemoryUnit, error)
}

// DecayStrategy controls how memory fades over time.
type DecayStrategy interface {
	Score(unit MemoryUnit, now time.Time) float64
	ShouldEvict(unit MemoryUnit, now time.Time) bool
}

// Promoter handles tier transitions (e.g., episodic -> semantic).
type Promoter interface {
	Promote(ctx context.Context, unit MemoryUnit) (MemoryTier, bool)
}
