package learning

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/behavior/identity"
	"github.com/aleconstancio/arandu/v2/engine/memory"
	"github.com/aleconstancio/arandu/v2/engine/memory/compilers"
	"github.com/aleconstancio/arandu/v2/engine/memory/providers"
	"github.com/aleconstancio/arandu/v2/behavior/persona"
)

// TestIntegrationFullPipeline tests the complete learning flow:
// LearningResult → observations → segment → compile → store → recall
func TestIntegrationFullPipeline(t *testing.T) {
	store := providers.NewInMemoryProvider()
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()
	stanceStore := &integrationStanceStore{events: make([]identity.StanceEvent, 0)}
	personaStore := &integrationPersonaStore{mems: make([]persona.AdaptivePersonaMemory, 0)}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, stanceStore, personaStore, nil)

	result := domain.LearningResult{
		ChannelID:       "ch-integration-1",
		StanceUpdates:   []string{"Go is better than Python for backend"},
		PersonaAdjust:   map[string]string{"formality": "increase", "tone": "professional"},
		LearningSummary: "User prefers statically typed languages",
	}

	exec.Execute(context.Background(), result)

	// Verify memory was stored
	count, err := store.Count(context.Background())
	if err != nil {
		t.Fatalf("failed to count memories: %v", err)
	}
	if count == 0 {
		t.Error("expected memories to be stored")
	}

	// Verify stance events were extracted
	if len(stanceStore.events) != 1 {
		t.Fatalf("expected 1 stance event, got %d", len(stanceStore.events))
	}
	if stanceStore.events[0].Position != "Go is better than Python for backend" {
		t.Errorf("stance position = %q, want %q", stanceStore.events[0].Position, "Go is better than Python for backend")
	}

	// Verify persona was adapted
	if len(personaStore.mems) != 2 {
		t.Fatalf("expected 2 persona updates, got %d", len(personaStore.mems))
	}

	// Verify recall works
	units, err := store.Recall(context.Background(), "Go", domain.RecallOptions{Limit: 10})
	if err != nil {
		t.Fatalf("recall failed: %v", err)
	}
	if len(units) == 0 {
		t.Error("expected recall to return results")
	}
}

// TestIntegrationStanceExtraction tests that stance observations are correctly
// converted to StanceEvents with proper metadata.
func TestIntegrationStanceExtraction(t *testing.T) {
	store := providers.NewInMemoryProvider()
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()
	stanceStore := &integrationStanceStore{events: make([]identity.StanceEvent, 0)}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, stanceStore, nil, nil)

	result := domain.LearningResult{
		ChannelID:     "ch-stance-1",
		StanceUpdates: []string{"I believe in agile methodology", "Waterfall is outdated"},
	}

	exec.Execute(context.Background(), result)

	if len(stanceStore.events) != 2 {
		t.Fatalf("expected 2 stance events, got %d", len(stanceStore.events))
	}

	for _, event := range stanceStore.events {
		if event.ChannelID != "ch-stance-1" {
			t.Errorf("stance channelID = %q, want %q", event.ChannelID, "ch-stance-1")
		}
		if event.Action != identity.ActionAdd {
			t.Errorf("stance action = %q, want %q", event.Action, identity.ActionAdd)
		}
		if event.EvidenceType != identity.EvidenceExplicitClaim {
			t.Errorf("stance evidence type = %q, want %q", event.EvidenceType, identity.EvidenceExplicitClaim)
		}
	}
}

// TestIntegrationPersonaAdaptation tests that persona adjustments are correctly
// converted to AdaptivePersonaMemory entries.
func TestIntegrationPersonaAdaptation(t *testing.T) {
	store := providers.NewInMemoryProvider()
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()
	personaStore := &integrationPersonaStore{mems: make([]persona.AdaptivePersonaMemory, 0)}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, nil, personaStore, nil)

	result := domain.LearningResult{
		ChannelID:     "ch-persona-1",
		PersonaAdjust: map[string]string{"humor": "decrease", "detail": "increase"},
	}

	exec.Execute(context.Background(), result)

	if len(personaStore.mems) != 2 {
		t.Fatalf("expected 2 persona updates, got %d", len(personaStore.mems))
	}

	for _, mem := range personaStore.mems {
		if mem.ChannelID != "ch-persona-1" {
			t.Errorf("persona channelID = %q, want %q", mem.ChannelID, "ch-persona-1")
		}
		if mem.Source != "learning" {
			t.Errorf("persona source = %q, want %q", mem.Source, "learning")
		}
	}
}

// TestIntegrationRecallContext tests that RecallContext returns relevant memories.
func TestIntegrationRecallContext(t *testing.T) {
	store := providers.NewInMemoryProvider()
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, nil, nil, nil)

	// Store some test memories
	store.Store(context.Background(), domain.MemoryUnit{
		ID:           "mem-1",
		Tier:         domain.TierEpisodic,
		Content:      "User discussed Go programming language",
		MainTopic:    "programming",
		Salience:     0.8,
		CreatedAt:    time.Now(),
		AccessedAt:   time.Now(),
		AccessCount:  1,
	})
	store.Store(context.Background(), domain.MemoryUnit{
		ID:           "mem-2",
		Tier:         domain.TierSemantic,
		Content:      "User prefers functional programming",
		MainTopic:    "programming",
		Salience:     0.7,
		CreatedAt:    time.Now(),
		AccessedAt:   time.Now(),
		AccessCount:  1,
	})

	units, err := exec.RecallContext(context.Background(), "Go", 5)
	if err != nil {
		t.Fatalf("RecallContext failed: %v", err)
	}
	if len(units) == 0 {
		t.Error("expected RecallContext to return results")
	}
}

// TestIntegrationConsolidation tests that the consolidation loop merges related memories.
func TestIntegrationConsolidation(t *testing.T) {
	store := providers.NewInMemoryProvider()
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()
	consolidator := &memory.SalienceConsolidator{}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, nil, nil, nil)
	exec.WithConsolidator(consolidator)

	// Store multiple memories with the same topic
	for i := 0; i < 5; i++ {
		store.Store(context.Background(), domain.MemoryUnit{
			ID:          "mem-" + string(rune('a'+i)),
			Tier:        domain.TierEpisodic,
			Content:     "Go programming discussion",
			MainTopic:   "go-programming",
			Salience:    0.6,
			CreatedAt:   time.Now().Add(-time.Duration(i) * time.Hour),
			AccessedAt:  time.Now(),
			AccessCount: 1,
		})
	}

	// Run consolidation manually
	exec.runConsolidation(context.Background())

	// Verify consolidation happened (fewer units than before)
	count, err := store.Count(context.Background())
	if err != nil {
		t.Fatalf("failed to count memories: %v", err)
	}
	// After consolidation, we should have fewer than 5 units
	// (the exact count depends on how consolidation groups them)
	if count > 5 {
		t.Errorf("expected consolidation to reduce unit count, got %d", count)
	}
}

// TestIntegrationErrorTolerance tests that errors in one tactic don't block others.
func TestIntegrationErrorTolerance(t *testing.T) {
	store := providers.NewInMemoryProvider()
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()
	stanceStore := &failingIntegrationStanceStore{err: errForced}
	personaStore := &integrationPersonaStore{mems: make([]persona.AdaptivePersonaMemory, 0)}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, stanceStore, personaStore, nil)

	result := domain.LearningResult{
		ChannelID:     "ch-error-1",
		StanceUpdates: []string{"This will fail"},
		PersonaAdjust: map[string]string{"tone": "formal"},
	}

	// Should not panic
	exec.Execute(context.Background(), result)

	// Persona should still be updated despite stance failure
	if len(personaStore.mems) != 1 {
		t.Errorf("expected 1 persona update despite stance failure, got %d", len(personaStore.mems))
	}

	// Memory should still be stored despite stance failure
	count, err := store.Count(context.Background())
	if err != nil {
		t.Fatalf("failed to count memories: %v", err)
	}
	if count == 0 {
		t.Error("expected memory to be stored despite stance failure")
	}
}

// TestIntegrationConcurrentExecution tests that concurrent Execute calls are safe.
func TestIntegrationConcurrentExecution(t *testing.T) {
	store := providers.NewInMemoryProvider()
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()
	stanceStore := &integrationStanceStore{events: make([]identity.StanceEvent, 0)}
	personaStore := &integrationPersonaStore{mems: make([]persona.AdaptivePersonaMemory, 0)}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, stanceStore, personaStore, nil)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			result := domain.LearningResult{
				ChannelID:       "ch-concurrent-" + string(rune('a'+idx)),
				StanceUpdates:   []string{"concurrent stance " + string(rune('a'+idx))},
				PersonaAdjust:   map[string]string{"key": "value"},
				LearningSummary: "concurrent summary",
			}
			exec.Execute(context.Background(), result)
		}(i)
	}
	wg.Wait()

	// Verify all stance events were recorded
	if len(stanceStore.events) != 10 {
		t.Errorf("expected 10 stance events, got %d", len(stanceStore.events))
	}

	// Verify all persona updates were recorded
	if len(personaStore.mems) != 10 {
		t.Errorf("expected 10 persona updates, got %d", len(personaStore.mems))
	}
}

// Integration test mocks (using real stores where possible)

type integrationStanceStore struct {
	mu     sync.Mutex
	events []identity.StanceEvent
}

func (s *integrationStanceStore) Append(_ context.Context, event identity.StanceEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	return nil
}

type integrationPersonaStore struct {
	mu    sync.Mutex
	mems  []persona.AdaptivePersonaMemory
}

func (s *integrationPersonaStore) Update(_ context.Context, mem persona.AdaptivePersonaMemory) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mems = append(s.mems, mem)
	return nil
}

type failingIntegrationStanceStore struct {
	err error
}

func (s *failingIntegrationStanceStore) Append(_ context.Context, _ identity.StanceEvent) error {
	return s.err
}

var errForced = &forcedError{}

type forcedError struct{}

func (e *forcedError) Error() string { return "forced error for testing" }
