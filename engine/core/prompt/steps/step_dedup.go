package steps

import (
	"context"
	"sort"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/dedup"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// DedupStep deduplicates context items across layers by priority.
type DedupStep struct {
	Deduplicator *dedup.Deduplicator
}

func (s *DedupStep) Name() string { return "dedup" }

func (s *DedupStep) Run(_ context.Context, state *AssemblyState) error {
	sortedLayers := make([]promptcore.Layer, len(state.Blueprint.Layers))
	copy(sortedLayers, state.Blueprint.Layers)
	sort.Slice(sortedLayers, func(i, j int) bool {
		return sortedLayers[i].Priority > sortedLayers[j].Priority
	})
	state.Deduped = s.Deduplicator.Deduplicate(sortedLayers, state.Retrieved)
	return nil
}
