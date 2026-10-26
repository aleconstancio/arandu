# Memory System

> A multi-tier memory architecture for AI agents with compilation, consolidation, decay, and vector recall.

## Overview

The memory system provides episodic and semantic memory with a structured compilation pipeline. Observations flow through segmentation, compilation, and consolidation stages before being stored for recall. Memory units decay over time and can be evicted automatically.

## Architecture

```
Observations → Segmenter → Compiler → Storage → Recall
                                                    ↓
                                             Decay Strategy
                                                    ↓
                                               Eviction
```

### Memory Tiers

| Tier | Purpose | Lifetime |
|------|---------|----------|
| `working` | Short-lived context from current session | Ephemeral |
| `episodic` | Compiled conversation segments | Minutes to hours |
| `semantic` | Consolidated knowledge from episodes | Hours to days |
| `procedural` | Learned behaviors and patterns | Permanent |

### Memory Capsule Kinds

| Kind | Signal Score | Description |
|------|-------------|-------------|
| `episode_snapshot` | >= 6 | High-signal conversation segment |
| `topic_summary` | >= 3 | Summary of a topic cluster |
| `daily_summary` | N/A | Daily aggregation |
| `category_summary` | N/A | Cross-topic category summary |
| `capture_slice` | < 3 | Low-signal raw capture |

## Consolidation Pipeline

The pipeline orchestrates three stages: **Segmenter → Compiler → Consolidator**.

### Segmenter

Groups raw observations into compilable segments based on time gaps.

```go
segmenter := &memory.TimeSegmenter{
    Window:          30 * time.Minute,  // max gap between observations
    MinObservations: 1,                 // minimum observations per segment
}
segments, err := segmenter.Segment(ctx, observations)
```

### Compiler

Turns a segment into a `MemoryUnit`. Two implementations:

- **`LLMCompiler`** — Uses an LLM with structured output (`CapsuleSchema`) to extract facts, participants, mood, and open loops.
- **`RuleBasedCompiler`** — Extracts key facts using heuristics (no LLM calls).

```go
// LLM-backed compiler
compiler := compilers.NewLLMCompiler(client, "gemini-2.5-flash", "")

// Rule-based compiler (zero LLM calls)
compiler := compilers.NewRuleBasedCompiler()
```

### Consolidator

Merges multiple `MemoryUnit`s into a single summary. `SalienceConsolidator` picks the highest-salience unit and fills gaps from others — no LLM required.

```go
consolidator := &memory.SalienceConsolidator{}
merged, err := consolidator.Consolidate(ctx, units)
```

### Full Pipeline

```go
pipeline := &memory.CompilationPipeline{
    Segmenter:    segmenter,
    Compilers:    []memory.Compiler{ruleCompiler, llmCompiler},
    Consolidator: consolidator,
}
units, err := pipeline.Process(ctx, observations)
```

Compilers are tried in order — the first successful compilation wins.

## Decay Strategy

`ExponentialDecay` scores memory units based on age and access history:

```
score = salience * exp(-λ * age_days) + σ * log(1 + access_count) * exp(-μ * days_since_access)
```

### Default Parameters

| Parameter | Value | Meaning |
|-----------|-------|---------|
| `Lambda` | 0.02 | Age decay rate |
| `Sigma` | 0.6 | Access frequency weight |
| `Mu` | 0.04 | Recency decay rate |
| `ColdThreshold` | 0.20 | Score below which eviction occurs |
| `HardDeleteDays` | 180 | Force-evict after this many days with zero access |

```go
decay := memory.DefaultExponentialDecay()
if decay.ShouldEvict(unit, time.Now()) {
    provider.DeleteByID(ctx, unit.ID)
}
```

## Compression

When memory units accumulate beyond thresholds, compression reduces token volume:

```go
observer := memory.DefaultObserver()
if observer.ShouldCompress(units) {
    batch := observer.SelectCompressionBatch(units, 10)
    // LLM-backed compression
    compressor := memory.NewLLMCompressor(client, "gemini-2.5-flash")
    merged, err := compressor.Compress(ctx, batch)

    // OR rule-based compression (no LLM)
    reflector := memory.DefaultReflector()
    merged, err := reflector.MergeUnits(batch)
}
```

### Compression Strategies

| Strategy | LLM Required | Description |
|----------|-------------|-------------|
| `LLMCompressor` | Yes | Summarizes multiple units via LLM structured output |
| `Reflector` | No | Deduplicates facts using Jaccard similarity |

## Vector Recall

The `vector` package provides semantic search backed by pgvector:

```go
// pgvector-backed store
vectorStore := vector.NewPostgresProvider(db)
vectorStore.CreateTables(ctx) // creates extension + tables

// Store documents with embeddings
vectorStore.Store(ctx, []vector.VectorDocument{{
    ID:        "doc-1",
    Content:   "The capital of France is Paris",
    Embedding: embedding, // []float32
    Metadata:  map[string]any{"source": "geography"},
}})

// Keyword search
results, _ := vectorStore.Search(ctx, "France", vector.SearchOptions{TopK: 5})

// Embedding search (cosine similarity)
results, _ = vectorStore.SearchByEmbedding(ctx, embedding, vector.SearchOptions{TopK: 5})
```

## Providers

| Provider | Backend | Use Case |
|----------|---------|----------|
| `InMemoryProvider` | In-process slice | Development, testing |
| `PostgresProvider` | PostgreSQL + tsvector | Production with full-text search |
| `SQLiteProvider` | SQLite | Local development, single-org |

### PostgresProvider

Uses PostgreSQL `tsvector` for full-text search with language-aware ranking:

```go
provider := &providers.PostgresProvider{
    DB:             db,
    TableName:      "memory_units",
    SearchLanguage: "english", // default: "portuguese"
}
provider.EnsureSchema(ctx) // creates table, GIN index, trigger
```

### SQLiteProvider

```go
provider := &providers.SQLiteProvider{
    DB:        db,
    TableName: "memory_units",
}
provider.EnsureSchema(ctx)
```

## Configuration

### RecallOptions

```go
opts := memory.RecallOptions{
    Limit:       20,                          // max results
    MinSalience: 0.5,                         // minimum salience threshold
    Tags:        []string{"important"},       // filter by tags
    Tiers:       []memory.MemoryTier{memory.TierEpisodic, memory.TierSemantic},
    Before:      &timeLimit,                  // created before
    After:       &startTime,                  // created after
}
```

### SparsifyEnforcer

Hard field limits on memory units to prevent unbounded growth:

```go
enforcer := memory.DefaultSparsifyEnforcer()
// MaxEvents: 3, MaxTraits: 2, MaxTensions: 2, MaxCallbacks: 1, MaxOpenLoops: 3
enforcer.Enforce(unit)
```

## Key Types

| Type | Package | Description |
|------|---------|-------------|
| `MemoryUnit` | `domain` | Core memory record with tier, kind, content, facts, salience |
| `Observation` | `domain` | Raw observation to be compiled |
| `Segment` | `domain` | Group of observations ready for compilation |
| `MemoryProvider` | `domain` | Storage backend interface |
| `Segmenter` | `domain` | Splits observations into segments |
| `Compiler` | `domain` | Turns a segment into a MemoryUnit |
| `Consolidator` | `domain` | Merges multiple MemoryUnits |
| `DecayStrategy` | `domain` | Controls how memory fades |
| `VectorProvider` | `vector` | Vector storage and retrieval interface |

## Key Functions

| Function | Package | Description |
|----------|---------|-------------|
| `ExtractKeywords(text)` | `memory` | Extracts up to 6 keywords from text |
| `DetermineCapsuleKind(unit, dayDate)` | `memory` | Classifies a unit by signal score |
| `CapsuleSignalScore(unit)` | `memory` | Computes event/trait/tension score |
| `GetObservationsAsOf(ctx, provider, t)` | `memory` | Temporal replay — all units created before `t` |
