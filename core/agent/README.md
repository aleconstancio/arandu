# agent — Unified Agentic Intelligence Handler

Package `agent` (github.com/aleconstancio/thoth/go-libs/agent) orchestrates the
full LLM agent pipeline with pluggable stages and concrete types.

**Pipeline**: ingest → classify → retrieve → select persona → gate → generate → validate

Learning is handled separately via `LearningDispatcher` as a post-pipeline background process.
Recall is handled by maat's `MemoryRetriever` as a context assembly layer.

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/agent"

// Using NewAgent with options:
a := agent.NewAgent(
    agent.WithIngester(myIngester),
    agent.WithClassifier(myClassifier),      // returns intelligence.DetailedClassification
    agent.WithContextAssembler(myAssembler),  // returns *maat.AssembledContext
    agent.WithPersonaSelector(mySelector),   // returns *persona.ResolvedPersona
    agent.WithGater(myGater),
    agent.WithGenerator(myGenerator),
    agent.WithValidator(myValidator),
)

result, err := a.Run(ctx, rawEvent)

// Or via pipeline for advanced features (router, checkpointing, retry, per-stage timeouts):
p := agent.NewPipeline(
    agent.WithStage(agent.IngestStage(myIngester)),
    agent.WithStage(agent.ClassifyStage(myClassifier)),
    agent.WithStage(agent.RetrieveStage(myAssembler)),
    agent.WithStage(agent.PersonaStage(mySelector)),
    agent.WithStage(agent.GateStage(myGater)),
    agent.WithStage(agent.GenerateStage(myGenerator)),
    agent.WithStage(agent.ValidateStage(myValidator)),
    agent.WithStageTimeout("generate", 60*time.Second),
    agent.WithStageTimeout("retrieve", 5*time.Second),
)
result, err := p.Run(ctx, rawEvent)

// Dispatch learning in background (non-blocking)
dispatcher := agent.NewLearningDispatcher(executor, logger)
dispatcher.Dispatch(ctx, *result.Learning)
```

Each stage is optional — pass nil implementations or omit stages.

## Pipeline steps

| Step | Interface | Input | Output |
|---|---|---|---|
| Ingest | `Ingester` | `any` (raw event) | `*PipelineInput` |
| Classify | `Classifier` | `*PipelineInput` | `intelligence.DetailedClassification` |
| Retrieve | `ContextAssembler` | `*PipelineInput` | `*maat.AssembledContext` |
| Select persona | `PersonaSelector` | `*PipelineInput` | `*persona.ResolvedPersona` |
| Gate | `Gater` | input + context + persona | `*GaterResult` |
| Generate | `Generator` | input + context + persona + gate | `*GatewayTurnResult` |
| Validate | `Validator` | output + context | `*maat.GroundingResult` |

## Memory Recall

Recall is a maat concern, not a pipeline stage. Use `maat.MemoryRetriever` as a
Blueprint layer in your context assembly strategy:

```go
import (
    "github.com/aleconstancio/thoth/go-libs/maat"
    "github.com/aleconstancio/thoth/go-libs/memory"
)

// Add memory as a retriever layer in your Blueprint
bp.Layers = append(bp.Layers, maat.Layer{
    Name:     "memory",
    Priority: 50,
    MaxTokens: 2000,
    Retriever: &maat.MemoryRetriever{
        Provider: memoryStore,
        MaxItems: 10,
    },
})

// Assemble context — memories are budgeted and deduplicated like any other context
assembled, err := engine.Assemble(ctx, bp, params, opts)
```

Memories flow through maat's retrieval → dedup → allocate → gate → render pipeline
alongside all other context sources.

## Advanced Pipeline Features

### Per-Stage Timeouts

Override the global 30s timeout for specific stages:

```go
p := agent.NewPipeline(
    agent.WithStage(...),
    agent.WithStageTimeout("generate", 60*time.Second),  // LLM calls need more time
    agent.WithStageTimeout("retrieve", 5*time.Second),   // context assembly
    agent.WithStageTimeout("classify", 500*time.Millisecond), // keyword matching
)
```

### Conditional Branching

Use a `Router` to skip or reorder stages based on pipeline state:

```go
router := agent.NewStaticRouter(map[string]string{
    "classify": "generate",   // skip retrieve + persona for simple queries
    "validate": "end",        // stop after validation
})

p := agent.NewPipeline(
    agent.WithStage(...),
    agent.WithRouter(router),
)
```

### Checkpointing

Save pipeline state after each stage for crash recovery:

```go
p := agent.NewPipeline(
    agent.WithStage(...),
    agent.WithCheckpointer(checkpointer),
)
```

### Retry Policies

Retry transient failures (e.g., LLM timeouts) on specific stages:

```go
p := agent.NewPipeline(
    agent.WithStage(...),
    agent.WithRetryStages(agent.RetryStages{
        "generate": &agent.RetryPolicy{
            MaxAttempts: 3,
            BaseDelay:   200 * time.Millisecond,
            Multiplier:  2.0,
        },
    }),
)
```

### Per-Stage Streaming

Emit progress events to SSE or any other sink:

```go
emitter := agent.StageEmitterFunc(func(e agent.StageEvent) {
    sseBroker.Broadcast(tenantID, string(e.Type), e)
})

p := agent.NewPipeline(
    agent.WithStage(...),
    agent.WithEmitter(emitter),
)
```

### Learning Dispatcher

Dispatch learning asynchronously after the pipeline completes:

```go
import "github.com/aleconstancio/thoth/go-libs/learning"

executor := learning.NewDefaultLearningExecutor(
    memoryStore, segmenter, compiler,
    stanceStore, personaStore, logger,
)

dispatcher := agent.NewLearningDispatcher(executor, logger)

result, err := p.Run(ctx, raw)
if err != nil {
    return err
}

// Non-blocking — learning runs in background
// result.Learning is populated automatically by the pipeline
dispatcher.Dispatch(ctx, *result.Learning)
```

### Combining Features

All features compose cleanly:

```go
p := agent.NewPipeline(
    agent.WithStage(agent.IngestStage(ing)),
    agent.WithStage(agent.ClassifyStage(cls)),
    agent.WithStage(agent.RetrieveStage(assembler)),
    agent.WithStage(agent.GateStage(gater)),
    agent.WithStage(agent.GenerateStage(gen)),
    agent.WithStage(agent.ValidateStage(val)),
    agent.WithRouter(router),
    agent.WithCheckpointer(checkpointer),
    agent.WithRetryStages(agent.RetryStages{
        "generate": &agent.RetryPolicy{MaxAttempts: 3},
    }),
    agent.WithEmitter(emitter),
    agent.WithStageTimeout("generate", 60*time.Second),
)
```
