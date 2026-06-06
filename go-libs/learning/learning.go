// Package learning implements the agent learning system.
// It provides a LearningExecutor that processes learning results through
// an observation pipeline (segment → compile → store), stance extraction,
// and persona adaptation. All work is non-blocking and error-tolerant.
package learning

import (
	"context"
	"log/slog"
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

// DefaultLearningExecutor implements agent.LearningExecutor by composing
// the memory observation pipeline, stance extraction, and persona adaptation.
type DefaultLearningExecutor struct {
	memory       memory.MemoryProvider
	segmenter    memory.Segmenter
	compiler     memory.Compiler
	stanceStore  StanceEventStore
	personaStore PersonaMemoryStore
	logger       *slog.Logger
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
