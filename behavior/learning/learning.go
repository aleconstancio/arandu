// Package learning implements the agent learning system.
// It provides a LearningExecutor that processes learning results through
// an observation pipeline (segment → compile → store), stance extraction,
// persona adaptation, and background consolidation. All work is non-blocking
// and error-tolerant.
package learning

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/aleconstancio/talos/engine/core/agent"
	"github.com/aleconstancio/talos/behavior/identity"
	"github.com/aleconstancio/talos/engine/memory"
	"github.com/aleconstancio/talos/behavior/minotaur"
)

// StanceEventStore appends stance events to the identity ledger.
type StanceEventStore interface {
	Append(ctx context.Context, event identity.StanceEvent) error
}

// PersonaMemoryStore updates adaptive persona memory.
type PersonaMemoryStore interface {
	Update(ctx context.Context, mem minotaur.AdaptivePersonaMemory) error
}

var _ agent.LearningExecutor = (*DefaultLearningExecutor)(nil)

// DefaultLearningExecutor implements agent.LearningExecutor by composing
// the memory observation pipeline, stance extraction, persona adaptation,
// background consolidation, and decay-driven eviction.
type DefaultLearningExecutor struct {
	memory       memory.MemoryProvider
	segmenter    memory.Segmenter
	compiler     memory.Compiler
	consolidator memory.Consolidator
	decay        memory.DecayStrategy
	stanceStore  StanceEventStore
	personaStore PersonaMemoryStore
	metrics      agent.LearningMetrics
	logger       *slog.Logger

	consolidateOnce   sync.Once
	cancelConsolidate context.CancelFunc
	evictOnce         sync.Once
	cancelEvict       context.CancelFunc
}

// NewDefaultLearningExecutor creates a learning executor.
func NewDefaultLearningExecutor(
	memory memory.MemoryProvider,
	segmenter memory.Segmenter,
	compiler memory.Compiler,
	stanceStore StanceEventStore,
	personaStore PersonaMemoryStore,
	logger *slog.Logger,
) *DefaultLearningExecutor {
	if logger == nil {
		logger = slog.Default()
	}
	return &DefaultLearningExecutor{
		memory:       memory,
		segmenter:    segmenter,
		compiler:     compiler,
		stanceStore:  stanceStore,
		personaStore: personaStore,
		logger:       logger,
	}
}

// WithConsolidator enables background memory consolidation.
// The consolidator merges related memory units to reduce noise and
// improve recall quality. Call StopConsolidation to halt the background loop.
func (e *DefaultLearningExecutor) WithConsolidator(c memory.Consolidator) *DefaultLearningExecutor {
	e.consolidator = c
	return e
}

// WithDecayStrategy enables decay-driven eviction of old memories.
// Units that fail ShouldEvict() are removed from storage.
func (e *DefaultLearningExecutor) WithDecayStrategy(d memory.DecayStrategy) *DefaultLearningExecutor {
	e.decay = d
	return e
}

// WithMetrics enables metrics collection for learning operations.
func (e *DefaultLearningExecutor) WithMetrics(m agent.LearningMetrics) *DefaultLearningExecutor {
	e.metrics = m
	return e
}

// StartConsolidation begins a background consolidation loop that periodically
// merges related memory units. interval controls how often consolidation runs.
// Safe to call multiple times — only the first call starts the loop.
func (e *DefaultLearningExecutor) StartConsolidation(interval time.Duration) {
	e.consolidateOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		e.cancelConsolidate = cancel
		go e.consolidationLoop(ctx, interval)
	})
}

// StopConsolidation halts the background consolidation loop.
func (e *DefaultLearningExecutor) StopConsolidation() {
	if e.cancelConsolidate != nil {
		e.cancelConsolidate()
	}
}

// StartEviction begins a background eviction loop that periodically removes
// old memories based on the decay strategy. Safe to call multiple times.
func (e *DefaultLearningExecutor) StartEviction(interval time.Duration) {
	e.evictOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		e.cancelEvict = cancel
		go e.evictionLoop(ctx, interval)
	})
}

// StopEviction halts the background eviction loop.
func (e *DefaultLearningExecutor) StopEviction() {
	if e.cancelEvict != nil {
		e.cancelEvict()
	}
}

// evictionLoop periodically evicts decayed memories.
func (e *DefaultLearningExecutor) evictionLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.runEviction(ctx)
		}
	}
}

// runEviction iterates episodic and semantic units, evicting those that
// should be removed according to the decay strategy.
func (e *DefaultLearningExecutor) runEviction(ctx context.Context) {
	if e.decay == nil || e.memory == nil {
		return
	}

	start := time.Now()
	now := time.Now()
	tiers := []memory.MemoryTier{memory.TierEpisodic, memory.TierSemantic}

	evicted := 0
	for _, tier := range tiers {
		units, err := e.memory.GetByTier(ctx, tier, memory.RecallOptions{Limit: 100})
		if err != nil {
			e.log().Warn("learning: eviction fetch failed", "tier", tier, "error", err)
			continue
		}

		for _, u := range units {
			if e.decay.ShouldEvict(u, now) {
				if err := e.memory.DeleteByID(ctx, u.ID); err != nil {
					e.log().Warn("learning: eviction delete failed", "id", u.ID, "error", err)
				} else {
					evicted++
				}
			}
		}
	}

	if e.metrics != nil {
		e.metrics.RecordEviction(evicted, time.Since(start))
	}
}

// consolidationLoop periodically consolidates memories by tier.
func (e *DefaultLearningExecutor) consolidationLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.runConsolidation(ctx)
		}
	}
}

// runConsolidation fetches episodic memories and consolidates related ones.
func (e *DefaultLearningExecutor) runConsolidation(ctx context.Context) {
	if e.consolidator == nil || e.memory == nil {
		return
	}

	start := time.Now()

	units, err := e.memory.GetByTier(ctx, memory.TierEpisodic, memory.RecallOptions{
		Limit: 50,
	})
	if err != nil {
		e.log().Warn("learning: consolidation fetch failed", "error", err)
		return
	}
	if len(units) < 2 {
		return
	}

	consolidated := 0
	// Group by main topic for consolidation candidates
	groups := groupByTopic(units)
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		merged, err := e.consolidator.Consolidate(ctx, group)
		if err != nil {
			e.log().Warn("learning: consolidation failed", "error", err)
			continue
		}
		if merged == nil {
			continue
		}
		// Store the consolidated unit
		if err := e.memory.Store(ctx, *merged); err != nil {
			e.log().Warn("learning: consolidated store failed", "error", err)
		}
		// Forget the original units (they've been merged)
		for _, u := range group {
			_ = e.forgetUnit(ctx, u)
		}
		consolidated++
	}

	if e.metrics != nil {
		e.metrics.RecordConsolidation(consolidated, time.Since(start))
	}
}

// forgetUnit removes a specific memory unit by ID.
func (e *DefaultLearningExecutor) forgetUnit(ctx context.Context, unit memory.MemoryUnit) error {
	return e.memory.DeleteByID(ctx, unit.ID)
}

// groupByTopic groups memory units by their MainTopic field.
func groupByTopic(units []memory.MemoryUnit) map[string][]memory.MemoryUnit {
	groups := make(map[string][]memory.MemoryUnit)
	for _, u := range units {
		topic := u.MainTopic
		if topic == "" {
			topic = "__unsorted__"
		}
		groups[topic] = append(groups[topic], u)
	}
	return groups
}

// Execute processes a learning result through all learning tactics.
// It is non-blocking and never returns errors — failures are logged.
func (e *DefaultLearningExecutor) Execute(ctx context.Context, result agent.LearningResult) {
	observations := convertToObservations(result)
	if len(observations) == 0 {
		return
	}

	e.runPipeline(ctx, observations)

	stanceCount := e.extractStances(ctx, observations)
	if e.metrics != nil {
		e.metrics.RecordStanceExtraction(stanceCount)
	}

	personaCount := e.adaptPersona(ctx, observations)
	if e.metrics != nil {
		e.metrics.RecordPersonaUpdate(personaCount)
	}
}

func (e *DefaultLearningExecutor) log() *slog.Logger {
	if e.logger != nil {
		return e.logger
	}
	return slog.Default()
}

// RecallContext returns recent memories relevant to the given query.
func (e *DefaultLearningExecutor) RecallContext(ctx context.Context, query string, limit int) ([]memory.MemoryUnit, error) {
	return e.memory.Recall(ctx, query, memory.RecallOptions{
		Limit: limit,
		Tiers: []memory.MemoryTier{memory.TierEpisodic, memory.TierSemantic},
	})
}

// convertToObservations transforms a LearningResult into memory Observations.
func convertToObservations(result agent.LearningResult) []memory.Observation {
	var observations []memory.Observation
	now := time.Now()

	// Base metadata shared by all observations from this result
	baseMeta := func() map[string]any {
		m := map[string]any{"source": "learning"}
		if result.ChannelID != "" {
			m["channel_id"] = result.ChannelID
		}
		return m
	}

	// Convert stance updates into observations
	for _, update := range result.StanceUpdates {
		if update == "" {
			continue
		}
		meta := baseMeta()
		meta["source"] = "stance_update"
		observations = append(observations, memory.Observation{
			Kind:      memory.ObsStance,
			Content:   update,
			Metadata:  meta,
			Timestamp: now,
		})
	}

	// Convert persona adjustments into observations
	for key, value := range result.PersonaAdjust {
		if key == "" || value == "" {
			continue
		}
		meta := baseMeta()
		meta["source"] = "persona_adjust"
		meta["key"] = key
		observations = append(observations, memory.Observation{
			Kind:      memory.ObsFeedback,
			Content:   key + ": " + value,
			Metadata:  meta,
			Timestamp: now,
		})
	}

	// Convert learning summary into an observation
	if result.LearningSummary != "" {
		meta := baseMeta()
		meta["source"] = "learning_summary"
		observations = append(observations, memory.Observation{
			Kind:      memory.ObsDecision,
			Content:   result.LearningSummary,
			Metadata:  meta,
			Timestamp: now,
		})
	}

	return observations
}
