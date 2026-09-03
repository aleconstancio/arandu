package legal

import (
	"context"
	"strings"

	"github.com/aleconstancio/arandu/v2/domain"
)

// LegalConsolidator merges related legal observations into summaries.
type LegalConsolidator struct{}

// NewLegalConsolidator creates a new consolidator.
func NewLegalConsolidator() *LegalConsolidator {
	return &LegalConsolidator{}
}

// Consolidate merges related memory units into a single summary.
func (c *LegalConsolidator) Consolidate(ctx context.Context, units []domain.MemoryUnit) (*domain.MemoryUnit, error) {
	if len(units) == 0 {
		return nil, nil
	}

	merged := units[0]
	if len(units) > 1 {
		merged.Content = c.mergeContent(units)
		merged.AccessCount = len(units)
	}

	return &merged, nil
}

func (c *LegalConsolidator) mergeContent(units []domain.MemoryUnit) string {
	var parts []string
	seen := make(map[string]bool)
	for _, u := range units {
		if !seen[u.Content] {
			parts = append(parts, u.Content)
			seen[u.Content] = true
		}
	}
	return strings.Join(parts, "\n\n")
}
