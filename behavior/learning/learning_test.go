package learning

import (
	"context"
	"sync"
	"testing"

	"github.com/aleconstancio/talos/engine/core/agent"
	"github.com/aleconstancio/talos/behavior/identity"
	"github.com/aleconstancio/talos/engine/memory"
	"github.com/aleconstancio/talos/behavior/minotaur"
)

func TestExecuteProcessesStanceUpdates(t *testing.T) {
	store := &mockMemoryProvider{}
	segmenter := &mockSegmenter{}
	compiler := &mockCompiler{}
	stanceStore := &mockStanceStore{}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, stanceStore, nil, nil)

	result := agent.LearningResult{
		ChannelID:     "ch-42",
		StanceUpdates: []string{"I believe Go is superior to Rust"},
	}

	exec.Execute(context.Background(), result)

	if stanceStore.count != 1 {
		t.Fatalf("expected 1 stance event, got %d", stanceStore.count)
	}
	event := stanceStore.events[0]
	if event.Position != "I believe Go is superior to Rust" {
		t.Errorf("stance position = %q, want %q", event.Position, "I believe Go is superior to Rust")
	}
	if event.ChannelID != "ch-42" {
		t.Errorf("stance channelID = %q, want %q", event.ChannelID, "ch-42")
	}
	if event.Action != identity.ActionAdd {
		t.Errorf("stance action = %q, want %q", event.Action, identity.ActionAdd)
	}
	if event.Confidence != 0.5 {
		t.Errorf("stance confidence = %f, want 0.5", event.Confidence)
	}
	if store.count == 0 {
		t.Error("expected memory to be stored")
	}
}

func TestExecuteProcessesPersonaAdjust(t *testing.T) {
	store := &mockMemoryProvider{}
	segmenter := &mockSegmenter{}
	compiler := &mockCompiler{}
	personaStore := &mockPersonaStore{}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, nil, personaStore, nil)

	result := agent.LearningResult{
		ChannelID:     "ch-99",
		PersonaAdjust: map[string]string{"formality": "increase"},
	}

	exec.Execute(context.Background(), result)

	if personaStore.count != 1 {
		t.Fatalf("expected 1 persona update, got %d", personaStore.count)
	}
	mem := personaStore.mems[0]
	if mem.ChannelID != "ch-99" {
		t.Errorf("persona channelID = %q, want %q", mem.ChannelID, "ch-99")
	}
	if mem.Source != "learning" {
		t.Errorf("persona source = %q, want %q", mem.Source, "learning")
	}
	if mem.AdaptiveStyle["key"] != "formality" {
		t.Errorf("persona adaptive style key = %q, want %q", mem.AdaptiveStyle["key"], "formality")
	}
}

func TestExecuteSkipsEmptyResult(t *testing.T) {
	store := &mockMemoryProvider{}
	segmenter := &mockSegmenter{}

	exec := NewDefaultLearningExecutor(store, segmenter, nil, nil, nil, nil)

	exec.Execute(context.Background(), agent.LearningResult{})

	if store.count != 0 {
		t.Error("expected no storage for empty result")
	}
}

func TestExecuteNilStores(t *testing.T) {
	segmenter := &mockSegmenter{}

	exec := NewDefaultLearningExecutor(nil, segmenter, nil, nil, nil, nil)

	result := agent.LearningResult{
		StanceUpdates:  []string{"test"},
		PersonaAdjust:  map[string]string{"a": "b"},
		LearningSummary: "summary",
	}

	exec.Execute(context.Background(), result)
}

func TestExecuteErrorTolerance(t *testing.T) {
	store := &failingMemoryProvider{err: storageError{}}
	segmenter := &mockSegmenter{}
	compiler := &mockCompiler{}
	stanceStore := &failingStanceStore{err: storageError{}}
	personaStore := &failingPersonaStore{err: storageError{}}

	exec := NewDefaultLearningExecutor(store, segmenter, compiler, stanceStore, personaStore, nil)

	result := agent.LearningResult{
		StanceUpdates:  []string{"test"},
		PersonaAdjust:  map[string]string{"a": "b"},
		LearningSummary: "summary",
	}

	exec.Execute(context.Background(), result)
}

func TestConvertToObservations(t *testing.T) {
	result := agent.LearningResult{
		ChannelID:       "ch-1",
		StanceUpdates:   []string{"stance1", "stance2"},
		PersonaAdjust:   map[string]string{"key": "value"},
		LearningSummary: "summary",
	}

	obs := convertToObservations(result)

	if len(obs) != 4 {
		t.Errorf("expected 4 observations, got %d", len(obs))
	}

	stanceCount := 0
	for _, o := range obs {
		if o.Kind == memory.ObsStance {
			stanceCount++
			if o.Metadata["channel_id"] != "ch-1" {
				t.Errorf("stance observation missing channel_id, got metadata: %v", o.Metadata)
			}
		}
	}
	if stanceCount != 2 {
		t.Errorf("expected 2 stance observations, got %d", stanceCount)
	}
}

func TestConvertToObservationsSkipsEmpty(t *testing.T) {
	result := agent.LearningResult{
		StanceUpdates: []string{"", "valid"},
		PersonaAdjust: map[string]string{"": "val", "key": ""},
	}

	obs := convertToObservations(result)

	if len(obs) != 1 {
		t.Errorf("expected 1 observation, got %d", len(obs))
	}
}

func TestExtractTopicFromMetadata(t *testing.T) {
	obs := memory.Observation{
		Content:  "some content",
		Metadata: map[string]any{"topic": "my_topic"},
	}
	got := extractTopic(obs)
	if got != "my_topic" {
		t.Errorf("extractTopic = %q, want %q", got, "my_topic")
	}
}

func TestExtractTopicFallbackShort(t *testing.T) {
	obs := memory.Observation{
		Content:  "short",
		Metadata: map[string]any{},
	}
	got := extractTopic(obs)
	if got != "short" {
		t.Errorf("extractTopic = %q, want %q", got, "short")
	}
}

func TestExtractTopicFallbackLong(t *testing.T) {
	long := "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	obs := memory.Observation{
		Content:  long,
		Metadata: map[string]any{},
	}
	got := extractTopic(obs)
	if len(got) != 50 {
		t.Errorf("extractTopic length = %d, want 50", len(got))
	}
	if got != long[:50] {
		t.Errorf("extractTopic = %q, want prefix of content", got)
	}
}

func TestRecallContext(t *testing.T) {
	store := &mockMemoryProvider{
		units: []memory.MemoryUnit{
			{Content: "memory1", Tier: memory.TierEpisodic},
			{Content: "memory2", Tier: memory.TierSemantic},
		},
	}

	exec := NewDefaultLearningExecutor(store, nil, nil, nil, nil, nil)

	units, err := exec.RecallContext(context.Background(), "query", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(units) != 2 {
		t.Errorf("expected 2 units, got %d", len(units))
	}
}

func TestConvertToObservationsNoChannelID(t *testing.T) {
	result := agent.LearningResult{
		StanceUpdates: []string{"test"},
	}

	obs := convertToObservations(result)

	if len(obs) != 1 {
		t.Fatalf("expected 1 observation, got %d", len(obs))
	}
	if _, ok := obs[0].Metadata["channel_id"]; ok {
		t.Error("expected no channel_id in metadata when ChannelID is empty")
	}
}

// Mock implementations

type mockMemoryProvider struct {
	mu    sync.Mutex
	units []memory.MemoryUnit
	count int
}

func (m *mockMemoryProvider) Store(_ context.Context, unit memory.MemoryUnit) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.units = append(m.units, unit)
	m.count++
	return nil
}

func (m *mockMemoryProvider) Recall(_ context.Context, _ string, _ memory.RecallOptions) ([]memory.MemoryUnit, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.units, nil
}

func (m *mockMemoryProvider) GetByTier(_ context.Context, _ memory.MemoryTier, _ memory.RecallOptions) ([]memory.MemoryUnit, error) {
	return nil, nil
}

func (m *mockMemoryProvider) DeleteByID(_ context.Context, _ string) error { return nil }
func (m *mockMemoryProvider) Forget(_ context.Context, _ float64) (int, error) { return 0, nil }
func (m *mockMemoryProvider) Count(_ context.Context) (int64, error)          { return 0, nil }

type mockSegmenter struct{}

func (m *mockSegmenter) Segment(_ context.Context, observations []memory.Observation) ([]memory.Segment, error) {
	if len(observations) == 0 {
		return nil, nil
	}
	return []memory.Segment{
		{
			ID:           "seg-1",
			Observations: observations,
			Reason:       "test",
		},
	}, nil
}

type mockCompiler struct{}

func (m *mockCompiler) Compile(_ context.Context, segment memory.Segment) (*memory.MemoryUnit, error) {
	return &memory.MemoryUnit{
		ID:       segment.ID,
		Tier:     memory.TierEpisodic,
		Kind:     memory.KindEpisodeSnapshot,
		Content:  "compiled",
		Salience: 0.7,
	}, nil
}

type mockStanceStore struct {
	mu     sync.Mutex
	count  int
	events []identity.StanceEvent
}

func (m *mockStanceStore) Append(_ context.Context, event identity.StanceEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.count++
	m.events = append(m.events, event)
	return nil
}

type mockPersonaStore struct {
	mu    sync.Mutex
	count int
	mems  []minotaur.AdaptivePersonaMemory
}

func (m *mockPersonaStore) Update(_ context.Context, mem minotaur.AdaptivePersonaMemory) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.count++
	m.mems = append(m.mems, mem)
	return nil
}

type failingMemoryProvider struct{ err error }

func (f *failingMemoryProvider) Store(_ context.Context, _ memory.MemoryUnit) error {
	return f.err
}
func (f *failingMemoryProvider) Recall(_ context.Context, _ string, _ memory.RecallOptions) ([]memory.MemoryUnit, error) {
	return nil, f.err
}
func (f *failingMemoryProvider) GetByTier(_ context.Context, _ memory.MemoryTier, _ memory.RecallOptions) ([]memory.MemoryUnit, error) {
	return nil, f.err
}
func (f *failingMemoryProvider) DeleteByID(_ context.Context, _ string) error { return f.err }
func (f *failingMemoryProvider) Forget(_ context.Context, _ float64) (int, error) { return 0, f.err }
func (f *failingMemoryProvider) Count(_ context.Context) (int64, error)          { return 0, f.err }

type failingStanceStore struct{ err error }

func (f *failingStanceStore) Append(_ context.Context, _ identity.StanceEvent) error {
	return f.err
}

type failingPersonaStore struct{ err error }

func (f *failingPersonaStore) Update(_ context.Context, _ minotaur.AdaptivePersonaMemory) error {
	return f.err
}

type storageError struct{}

func (e storageError) Error() string { return "storage error" }
