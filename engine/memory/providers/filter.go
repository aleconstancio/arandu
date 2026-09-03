package providers

import (
	"time"

	"github.com/aleconstancio/arandu/v2/engine/memory"
)

// RecallFilter encapsulates the common in-memory filter logic shared by providers.
type RecallFilter struct {
	MinSalience float64
	Tiers       []memory.MemoryTier
	Before      *time.Time
	After       *time.Time
	Limit       int
}

// MatchesUnit returns true if the unit passes all filter criteria.
func (f *RecallFilter) MatchesUnit(unit memory.MemoryUnit) bool {
	if f.MinSalience > 0 && unit.Salience < f.MinSalience {
		return false
	}
	if len(f.Tiers) > 0 {
		matched := false
		for _, t := range f.Tiers {
			if unit.Tier == t {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if f.Before != nil && !unit.CreatedAt.Before(*f.Before) {
		return false
	}
	if f.After != nil && !unit.CreatedAt.After(*f.After) {
		return false
	}
	return true
}
