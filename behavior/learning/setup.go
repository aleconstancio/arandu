package learning

import (
	"log/slog"
	"time"

	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/memory"
	"github.com/aleconstancio/talos/engine/memory/compilers"
)

// SetupExecutor creates a learning executor with consolidation and eviction,
// and returns a dispatcher ready for use.
func SetupExecutor(
	memStore domain.MemoryProvider,
	logger *slog.Logger,
) (*DefaultLearningExecutor, *domain.LearningDispatcher) {
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()

	stanceStore := NewInMemoryStanceStore()
	personaStore := NewInMemoryPersonaStore()

	executor := NewDefaultLearningExecutor(
		memStore, segmenter, compiler,
		stanceStore, personaStore,
		logger,
	).WithConsolidator(&memory.SalienceConsolidator{}).
		WithDecayStrategy(&memory.ExponentialDecay{})

	executor.StartConsolidation(6 * time.Hour)
	executor.StartEviction(24 * time.Hour)

	return executor, domain.NewLearningDispatcher(executor, logger)
}
