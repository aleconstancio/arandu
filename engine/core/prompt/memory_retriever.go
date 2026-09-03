package prompt

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/errors"
)

// MemoryRetriever bridges the memory module into prompt's context assembly pipeline.
// It implements the Retriever interface and recalls historical capsules from a
// MemoryProvider, converting them to ContextItem for budgeted assembly.
type MemoryRetriever struct {
	Provider  domain.MemoryProvider
	RecallOpts domain.RecallOptions
	// TierFilter restricts recall to specific memory tiers (e.g., semantic, procedural).
	// If empty, all tiers are included.
	TierFilter []domain.MemoryTier
	// MaxItems caps the number of capsules returned (pre-budget truncation).
	MaxItems int
}

// Retrieve implements the prompt.Retriever interface.
// It queries the memory provider for relevant capsules, converts them to ContextItem,
// and returns them sorted by salience (highest first).
func (r *MemoryRetriever) Retrieve(ctx context.Context, params map[string]string, budgetHint int) ([]ContextItem, error) {
	if r.Provider == nil {
		return nil, nil
	}

	opts := r.RecallOpts
	if r.MaxItems > 0 {
		opts.Limit = r.MaxItems
	}
	if opts.Limit == 0 {
		opts.Limit = 20
	}

	// Apply tier filter if configured.
	if len(r.TierFilter) > 0 {
		opts.Tiers = r.TierFilter
	}

	// Extract query from params (Vico convention: trigger_publication text).
	query := params["query"]
	if query == "" {
		query = params["trigger_text"]
	}
	if query == "" {
		query = params["text"]
	}

	units, err := r.Provider.Recall(ctx, query, opts)
	if err != nil {
		return nil, errors.E("MemoryRetriever.Retrieve", "recall failed", err)
	}

	items := make([]ContextItem, 0, len(units))
	for _, u := range units {
		content := formatMemoryUnit(u)
		tokenCount := int(float64(len(strings.Fields(content))) * DefaultTokenRatio)
		item := ContextItem{
			ID:         u.ID,
			Content:    content,
			Relevance:  u.Salience,
			TokenCount: tokenCount,
			Metadata: map[string]string{
				"tier":     string(u.Tier),
				"kind":     string(u.Kind),
				"category": u.Category,
				"source":   u.Source,
			},
		}
		items = append(items, item)
	}

	// Sort by salience descending (most relevant first).
	sort.Slice(items, func(i, j int) bool {
		return items[i].Relevance > items[j].Relevance
	})

	return items, nil
}

func formatMemoryUnit(u domain.MemoryUnit) string {
	result := fmt.Sprintf("Subject: %s\nCategory: %s", u.MainTopic, u.Category)

	if len(u.TypedFacts.Events) > 0 {
		result += "\nEvents:"
		for _, e := range u.TypedFacts.Events {
			result += fmt.Sprintf("\n  - %s", e)
		}
	}
	if len(u.TypedFacts.Traits) > 0 {
		result += "\nTraits:"
		for _, t := range u.TypedFacts.Traits {
			result += fmt.Sprintf("\n  - %s", t)
		}
	}
	if len(u.TypedFacts.Tensions) > 0 {
		result += "\nTensions:"
		for _, t := range u.TypedFacts.Tensions {
			result += fmt.Sprintf("\n  - %s", t)
		}
	}

	result += fmt.Sprintf("\nContent: %s", u.Content)
	return result
}
