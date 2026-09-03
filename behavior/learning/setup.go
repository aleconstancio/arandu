package learning

import (
	"context"
	"log/slog"
	"time"

	"github.com/aleconstancio/jatai/worker"
	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/memory"
	"github.com/aleconstancio/arandu/v2/engine/memory/compilers"
)

// poolAdapter adapts minos worker.Pool to domain.WorkerPool.
type poolAdapter struct {
	pool *worker.Pool
}

func (a *poolAdapter) Submit(fn func(ctx context.Context) error) bool {
	return a.pool.Submit(fn)
}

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

	pool := worker.NewPool("learning", 5, 100,
		worker.PoolTimeout(30*time.Second),
		worker.PoolLogger(logger),
	)

	return executor, domain.NewLearningDispatcher(executor, &poolAdapter{pool: pool}, logger)
}
