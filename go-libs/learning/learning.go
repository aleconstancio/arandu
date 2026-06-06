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

	"github.com/aleconstancio/thoth/go-libs/agent"
	"github.com/aleconstancio/thoth/go-libs/identity"
	"github.com/aleconstancio/thoth/go-libs/memory"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

// StanceEventStore appends stance events to the identity ledger.
type StanceEventStore interface {
	Append(ctx context.Context, event identity.StanceEvent) error
}

// PersonaMemoryStore updates adaptive persona memory.
type PersonaMemoryStore interface {
	Update(ctx context.Context, mem persona.AdaptivePersonaMemory) error
}

var _ agent.LearningExecutor = (*DefaultLearningExecutor)(nil)

// DefaultLearningExecutor implements agent.LearningExecutor by composing
// the memory observation pipeline, stance extraction, persona adaptation,
// and background consolidation.
type DefaultLearningExecutor struct {
	memory       memory.MemoryProvider
	segmenter    memory.Segmenter
	compiler     memory.Compiler
	consolidator memory.Consolidator
	stanceStore  StanceEventStore
	personaStore PersonaMemoryStore
	logger       *slog.Logger

	consolidateOnce sync.Once
	cancelConsolidate context.CancelFunc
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
	}
}

// forgetUnit marks a memory unit for eviction by setting its accessed time far in the past.
func (e *DefaultLearningExecutor) forgetUnit(ctx context.Context, unit memory.MemoryUnit) error {
	// Use Forget with a high threshold to remove low-salience units
	_, err := e.memory.Forget(ctx, unit.Salience+0.1)
	return err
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
	e.extractStances(ctx, observations)
	e.adaptPersona(ctx, observations)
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
