package memory

import (
	"context"
	"math"
	"slices"
	"sort"
	"time"
)

var _ Consolidator = (*SalienceConsolidator)(nil)

// SalienceConsolidator merges multiple MemoryUnits into one summary by picking the
// highest-salience unit and filling gaps from others. No LLM required.
type SalienceConsolidator struct{}

func (c *SalienceConsolidator) Consolidate(_ context.Context, units []MemoryUnit) (*MemoryUnit, error) {
	if len(units) == 0 {
		return nil, nil
	}
	if len(units) == 1 {
		u := units[0]
		return &u, nil
	}

	// Sort by salience descending and pick the highest.
	sorted := make([]MemoryUnit, len(units))
	copy(sorted, units)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Salience > sorted[j].Salience
	})

	base := cloneUnit(sorted[0])

	// Fill gaps from other units.
	var earliest, latest time.Time
	seenEvents := make(map[string]bool)
	seenTraits := make(map[string]bool)
	seenTensions := make(map[string]bool)
	seenCallbacks := make(map[string]bool)
	seenTags := make(map[string]bool)

	for _, ev := range base.TypedFacts.Events {
		seenEvents[ev] = true
	}
	for _, tr := range base.TypedFacts.Traits {
		seenTraits[tr] = true
	}
	for _, tn := range base.TypedFacts.Tensions {
		seenTensions[tn] = true
	}
	for _, cb := range base.TypedFacts.Callbacks {
		seenCallbacks[cb] = true
	}
	for _, tag := range base.Tags {
		seenTags[tag] = true
	}
	earliest = base.CreatedAt
	latest = base.CreatedAt

	seenLoops := make(map[string]bool)
	for _, ol := range base.OpenLoops {
		seenLoops[ol.Label] = true
	}

	for _, u := range sorted[1:] {
		if u.CreatedAt.Before(earliest) {
			earliest = u.CreatedAt
		}
		if u.CreatedAt.After(latest) {
			latest = u.CreatedAt
		}

		for _, ev := range u.TypedFacts.Events {
			if !seenEvents[ev] {
				base.TypedFacts.Events = append(base.TypedFacts.Events, ev)
				seenEvents[ev] = true
			}
		}
		for _, tr := range u.TypedFacts.Traits {
			if !seenTraits[tr] {
				base.TypedFacts.Traits = append(base.TypedFacts.Traits, tr)
				seenTraits[tr] = true
			}
		}
		for _, tn := range u.TypedFacts.Tensions {
			if !seenTensions[tn] {
				base.TypedFacts.Tensions = append(base.TypedFacts.Tensions, tn)
				seenTensions[tn] = true
			}
		}
		for _, cb := range u.TypedFacts.Callbacks {
			if !seenCallbacks[cb] {
				base.TypedFacts.Callbacks = append(base.TypedFacts.Callbacks, cb)
				seenCallbacks[cb] = true
			}
		}
		for _, tag := range u.Tags {
			if !seenTags[tag] {
				base.Tags = append(base.Tags, tag)
				seenTags[tag] = true
			}
		}
		for _, ol := range u.OpenLoops {
			if !seenLoops[ol.Label] {
				base.OpenLoops = append(base.OpenLoops, ol)
				seenLoops[ol.Label] = true
			}
		}

		// Merge participants.
		for _, p := range u.Participants {
			if !slices.Contains(base.Participants, p) {
				base.Participants = append(base.Participants, p)
			}
		}

		// Merge mood — pick higher salience only if base is empty.
		if base.Mood == "" && u.Mood != "" {
			base.Mood = u.Mood
		}
	}

	base.AccessCount = 0
	for _, u := range sorted {
		base.AccessCount += u.AccessCount
	}

	base.CreatedAt = earliest
	base.AccessedAt = time.Now()
	base.Salience = math.Max(sorted[0].Salience, DefaultSalience)

	return base, nil
}

func cloneUnit(u MemoryUnit) *MemoryUnit {
	clone := u
	clone.Participants = append([]string{}, u.Participants...)
	clone.Tags = append([]string{}, u.Tags...)
	clone.OpenLoops = append([]OpenLoop{}, u.OpenLoops...)
	clone.TypedFacts.Events = append([]string{}, u.TypedFacts.Events...)
	clone.TypedFacts.Traits = append([]string{}, u.TypedFacts.Traits...)
	clone.TypedFacts.Tensions = append([]string{}, u.TypedFacts.Tensions...)
	clone.TypedFacts.Callbacks = append([]string{}, u.TypedFacts.Callbacks...)
	return &clone
}

// contains is a helper function that checks if a string slice contains a value.
// Deprecated: Use slices.Contains() instead.
