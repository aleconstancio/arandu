# Learning Pipeline

> Background learning system that processes observations, extracts stances, adapts personas, and consolidates memory.

## Overview

The learning system processes `LearningResult` objects through a non-blocking, error-tolerant pipeline. It segments observations, compiles them into memory units, extracts stance events, adapts persona memory, and runs background consolidation and eviction loops.

## Architecture

```
LearningResult
    ↓
convertToObservations()
    ↓
┌───────────────┐  ┌──────────────────┐  ┌────────────────┐
│  runPipeline  │  │ extractStances   │  │ adaptPersona   │
│  (memory)     │  │ (identity ledger)│  │ (persona store)│
└───────┬───────┘  └────────┬─────────┘  └───────┬────────┘
        ↓                   ↓                     ↓
   MemoryStore         StanceStore          PersonaStore
```

## DefaultLearningExecutor

The main executor composes all learning tactics:

```go
executor := learning.NewDefaultLearningExecutor(
    memoryProvider,      // domain.MemoryProvider
    segmenter,           // domain.Segmenter
    compiler,            // domain.Compiler
    stanceStore,         // StanceEventStore
    personaStore,        // PersonaMemoryStore
    logger,
)

// Enable consolidation (background memory merging)
executor.WithConsolidator(&memory.SalienceConsolidator{})

// Enable decay-driven eviction
executor.WithDecayStrategy(&memory.ExponentialDecay{})

// Start background loops
executor.StartConsolidation(6 * time.Hour)
executor.StartEviction(24 * time.Hour)
```

## Pipeline Stages

### 1. Observation Conversion

`convertToObservations` transforms a `LearningResult` into typed `Observation` objects:

| Source Field | Observation Kind | Metadata |
|-------------|-----------------|----------|
| `StanceUpdates` | `ObsStance` | `source: stance_update` |
| `PersonaAdjust` | `ObsFeedback` | `source: persona_adjust`, `key: <adjustment key>` |
| `LearningSummary` | `ObsDecision` | `source: learning_summary` |

### 2. Memory Pipeline (runPipeline)

Observations flow through **segment → compile → store**:

```go
func (e *DefaultLearningExecutor) runPipeline(ctx context.Context, observations []domain.Observation) {
    segments, err := e.segmenter.Segment(ctx, observations)
    for _, seg := range segments {
        unit, err := e.compiler.Compile(ctx, seg)
        e.memory.Store(ctx, *unit)
    }
}
```

### 3. Stance Extraction (extractStances)

Derives `StanceEvent`s from stance observations and appends them to the identity ledger:

```go
event := identity.StanceEvent{
    Topic:        extractTopic(obs),      // from metadata or content prefix
    Position:     obs.Content,
    Action:       identity.ActionAdd,
    EvidenceType: identity.EvidenceExplicitClaim,
    Confidence:   0.5,
}
stanceStore.Append(ctx, event)
```

Topic extraction uses `metadata["topic"]` if present, otherwise takes the first 50 characters of content.

### 4. Persona Adaptation (adaptPersona)

Updates adaptive persona memory from feedback observations:

```go
mem := persona.AdaptivePersonaMemory{
    AdaptiveStyle: obs.Metadata,
    Confidence:    0.5,
    Source:        "learning",
    ChannelID:     channelID,
    IdentityID:    identityID,
    PersonaID:     personaID,
}
personaStore.Update(ctx, mem)
```

## Background Loops

### Consolidation

Periodically groups episodic memories by topic and merges related ones:

```go
executor.StartConsolidation(6 * time.Hour)
```

- Fetches up to 50 episodic units
- Groups by `MainTopic`
- Consolidates groups of 2+ units using the configured consolidator
- Stores the merged unit and deletes originals

### Eviction

Periodically removes decayed memories:

```go
executor.StartEviction(24 * time.Hour)
```

- Iterates episodic and semantic tiers (100 units each)
- Evicts units where `decay.ShouldEvict(unit, now)` returns true
- Logs eviction metrics if configured

### Stopping Loops

```go
executor.StopConsolidation()
executor.StopEviction()
```

Safe to call multiple times — uses `sync.Once` for startup and `context.CancelFunc` for shutdown.

## SetupExecutor

Convenience function that wires everything with sensible defaults:

```go
executor, dispatcher := learning.SetupExecutor(memoryStore, logger)
```

This creates:
- `TimeSegmenter` with default 30-minute window
- `RuleBasedCompiler` (no LLM calls)
- In-memory stance and persona stores
- `SalienceConsolidator` (rule-based, no LLM)
- `ExponentialDecay` with default parameters
- Consolidation every 6 hours
- Eviction every 24 hours
- Worker pool: 5 workers, 100 queue capacity, 30s timeout

## LearningDispatcher

The dispatcher submits learning work to a background worker pool:

```go
dispatcher.Submit(result) // non-blocking, queues for background processing
```

The pool adapter bridges `arandu/infra/worker.Pool` to `domain.WorkerPool`.

## Configuration

| Setting | Default | Description |
|---------|---------|-------------|
| Consolidation interval | 6 hours | How often to merge related memories |
| Eviction interval | 24 hours | How often to evict decayed memories |
| Worker pool size | 5 | Concurrent background workers |
| Worker queue capacity | 100 | Max queued learning tasks |
| Worker timeout | 30 seconds | Per-task timeout |

## Key Types

| Type | Package | Description |
|------|---------|-------------|
| `DefaultLearningExecutor` | `learning` | Main learning pipeline executor |
| `LearningResult` | `domain` | Input to the learning system |
| `LearningDispatcher` | `domain` | Submits work to background pool |
| `StanceEventStore` | `learning` | Interface for stance event persistence |
| `PersonaMemoryStore` | `learning` | Interface for persona memory updates |
| `InMemoryStanceStore` | `learning` | In-memory stance store for dev/testing |
| `InMemoryPersonaStore` | `learning` | In-memory persona store for dev/testing |

## Key Interfaces

| Interface | Methods | Description |
|-----------|---------|-------------|
| `StanceEventStore` | `Append(ctx, event)` | Persists stance events to identity ledger |
| `PersonaMemoryStore` | `Update(ctx, mem)` | Updates adaptive persona memory |
| `domain.LearningExecutor` | `Execute(ctx, result)` | Processes a learning result |
| `domain.LearningMetrics` | `RecordStanceExtraction`, `RecordPersonaUpdate`, `RecordConsolidation`, `RecordEviction` | Metrics collection |
