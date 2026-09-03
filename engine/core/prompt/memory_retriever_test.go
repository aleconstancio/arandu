package prompt

import (
	"context"
	"testing"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/memory"
)

func TestMemoryRetrieverNilProvider(t *testing.T) {
	r := &MemoryRetriever{}
	items, err := r.Retrieve(context.Background(), nil, 1000)
	if err != nil {
		t.Fatalf("expected no error for nil provider, got %v", err)
	}
	if items != nil {
		t.Errorf("expected nil items for nil provider, got %d", len(items))
	}
}

func TestMemoryRetrieverRecall(t *testing.T) {
	provider := &mockMemoryProvider{
		units: []memory.MemoryUnit{
			{
				ID:        "mem-1",
				Tier:      memory.TierSemantic,
				Kind:      memory.KindTopicSummary,
				Content:   "The court rejected the appeal based on Art. 5.",
				MainTopic: "Legal appeal",
				Category:  "legal_doctrine",
				Salience:  0.9,
				TypedFacts: memory.TypedFacts{
					Events:   []string{"Appeal filed", "Rejection issued"},
					Traits:   []string{"Precedent upheld"},
					Tensions: []string{"Appellant disagreement"},
				},
				Source:     "channel-1",
				CreatedAt:  time.Now(),
				AccessedAt: time.Now(),
			},
			{
				ID:        "mem-2",
				Tier:      memory.TierEpisodic,
				Kind:      memory.KindEpisodeSnapshot,
				Content:   "Discussion about legal precedents.",
				MainTopic: "Legal discussion",
				Category:  "case_law",
				Salience:  0.5,
				Source:    "channel-2",
				CreatedAt: time.Now(),
			},
		},
	}

	r := &MemoryRetriever{
		Provider:  provider,
		MaxItems:  10,
	}

	items, err := r.Retrieve(context.Background(), map[string]string{"query": "legal appeal"}, 5000)
	if err != nil {
		t.Fatalf("Retrieve() error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	// Most relevant first.
	if items[0].Relevance < items[1].Relevance {
		t.Errorf("expected items sorted by relevance descending")
	}
	if items[0].ID != "mem-1" {
		t.Errorf("expected most relevant item first, got %s", items[0].ID)
	}

	// Check content formatting.
	if items[0].Metadata["tier"] != string(memory.TierSemantic) {
		t.Errorf("tier metadata = %q, want %q", items[0].Metadata["tier"], memory.TierSemantic)
	}
	if items[0].Metadata["kind"] != string(memory.KindTopicSummary) {
		t.Errorf("kind metadata = %q, want %q", items[0].Metadata["kind"], memory.KindTopicSummary)
	}
}

func TestMemoryRetrieverTierFilter(t *testing.T) {
	provider := &mockMemoryProvider{
		units: []memory.MemoryUnit{
			{ID: "mem-1", Tier: memory.TierSemantic, Content: "Semantic memory", Salience: 0.9, CreatedAt: time.Now()},
			{ID: "mem-2", Tier: memory.TierEpisodic, Content: "Episodic memory", Salience: 0.5, CreatedAt: time.Now()},
		},
	}

	r := &MemoryRetriever{
		Provider:   provider,
		TierFilter: []memory.MemoryTier{memory.TierSemantic},
		MaxItems:   10,
	}

	items, err := r.Retrieve(context.Background(), map[string]string{"query": "memory"}, 5000)
	if err != nil {
		t.Fatalf("Retrieve() error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item with tier filter, got %d", len(items))
	}
	if items[0].ID != "mem-1" {
		t.Errorf("expected semantic tier item, got %s", items[0].ID)
	}
}

func TestMemoryRetrieverQueryParams(t *testing.T) {
	provider := &mockMemoryProvider{
		units: []memory.MemoryUnit{
			{ID: "mem-1", Content: "test", Salience: 0.5, CreatedAt: time.Now()},
		},
	}

	tests := []struct {
		name   string
		params map[string]string
	}{
		{"query key", map[string]string{"query": "search term"}},
		{"trigger_text key", map[string]string{"trigger_text": "search term"}},
		{"text key", map[string]string{"text": "search term"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &MemoryRetriever{Provider: provider, MaxItems: 10}
			items, err := r.Retrieve(context.Background(), tt.params, 5000)
			if err != nil {
				t.Fatalf("Retrieve() error: %v", err)
			}
			if len(items) == 0 {
				t.Error("expected at least 1 item")
			}
		})
	}
}

func TestMemoryRetrieverEmptyResult(t *testing.T) {
	provider := &mockMemoryProvider{}

	r := &MemoryRetriever{Provider: provider, MaxItems: 10}
	items, err := r.Retrieve(context.Background(), nil, 1000)
	if err != nil {
		t.Fatalf("Retrieve() error: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 items for empty provider, got %d", len(items))
	}
}

// mockMemoryProvider implements memory.MemoryProvider for testing.
type mockMemoryProvider struct {
	units []memory.MemoryUnit
	err   error
}

func (m *mockMemoryProvider) Store(_ context.Context, unit memory.MemoryUnit) error {
	return m.err
}

func (m *mockMemoryProvider) Recall(_ context.Context, query string, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	if m.err != nil {
		return nil, m.err
	}
	if len(opts.Tiers) == 0 {
		return m.units, nil
	}
	tierSet := make(map[memory.MemoryTier]bool)
	for _, t := range opts.Tiers {
		tierSet[t] = true
	}
	var filtered []memory.MemoryUnit
	for _, u := range m.units {
		if tierSet[u.Tier] {
			filtered = append(filtered, u)
		}
	}
	return filtered, nil
}

func (m *mockMemoryProvider) GetByTier(_ context.Context, tier memory.MemoryTier, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	return nil, nil
}

func (m *mockMemoryProvider) Forget(_ context.Context, threshold float64) (int, error) {
	return 0, nil
}

func (m *mockMemoryProvider) DeleteByID(_ context.Context, id string) error {
	return nil
}

func (m *mockMemoryProvider) Count(_ context.Context) (int64, error) {
	return int64(len(m.units)), nil
}
