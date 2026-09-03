# learning - Agent Learning System

Package `learning` implements the agent learning executor for memory compilation, stance extraction, and persona adaptation.

## Key Types

- `DefaultLearningExecutor` - Processes learning results through observation pipeline
- `StanceEventStore` - Interface for stance event persistence
- `PersonaMemoryStore` - Interface for adaptive persona memory

## Quick Usage

```go
import "github.com/aleconstancio/arandu/behavior/learning"

executor := learning.NewDefaultLearningExecutor(
    memoryProvider, segmenter, compiler,
    stanceStore, personaStore, logger,
).WithConsolidator(&memory.SalienceConsolidator{}).
  WithDecayStrategy(&memory.ExponentialDecay{})

// Start background processes
executor.StartConsolidation(6 * time.Hour)
executor.StartEviction(24 * time.Hour)

// Process learning results (non-blocking)
executor.Execute(ctx, learningResult)
```

## Features

- Observation pipeline: segment → compile → store
- Background memory consolidation and decay-driven eviction
- Stance extraction from observations
- Persona adaptation from behavioral signals
- Metrics collection for learning operations
