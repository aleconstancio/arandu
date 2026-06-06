# agent — Unified Agentic Intelligence Handler

Package `agent` (github.com/aleconstancio/thoth/go-libs/agent) orchestrates the
full LLM agent pipeline with pluggable interfaces at every step.

**Pipeline**: ingest → classify → retrieve → select persona → gate → generate → validate

Learning is handled separately via `LearningDispatcher` as a post-pipeline background process.

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/agent"

// Using NewAgent with options:
a := agent.NewAgent(
    agent.WithIngester(myIngester),
    agent.WithClassifier(myClassifier),
    agent.WithContextAssembler(myAssembler),
    agent.WithPersonaSelector(myPersonaSelector),
    agent.WithGater(myGater),
    agent.WithGenerator(myGenerator),
    agent.WithValidator(myValidator),
    agent.WithRecallFunc(myRecallFunc),
)

result, err := a.Run(ctx, rawEvent)

// Or via pipeline for advanced features (router, checkpointing, retry):
p := agent.NewPipeline(
    agent.WithStage(agent.IngestStage(myIngester)),
    agent.WithStage(agent.ClassifyStage(myClassifier)),
    agent.WithStage(agent.RetrieveStage(myAssembler)),
    agent.WithStage(agent.PersonaStage(myPersonaSelector)),
    agent.WithStage(agent.GateStage(myGater)),
    agent.WithStage(agent.GenerateStage(myGenerator)),
    agent.WithStage(agent.ValidateStage(myValidator)),
)
result, err := p.Run(ctx, rawEvent)

// Dispatch learning in background (non-blocking)
dispatcher := agent.NewLearningDispatcher(executor, logger)
dispatcher.Dispatch(ctx, result)
```

Each stage is optional — pass nil implementations or omit stages.

## Pipeline steps

| Step | Interface | What it does |
|---|---|---|
| Ingest | Ingester | Raw event → PipelineInput |
| Classify | Classifier | Content → categories + tone |
| Retrieve | ContextAssembler | Gather + budget context (wraps maat) |
| Select persona | PersonaSelector | Pick identity + overlay (wraps persona) |
| Gate | Gater | Should I speak? (social or preflight) |
| Generate | Generator | LLM call → reply (wraps gateway) |
| Validate | Validator | Post-flight grounding check |

Learning is handled separately via `LearningDispatcher` + `LearningExecutor` as a post-pipeline background process.

## Advanced Pipeline Features

### Conditional Branching

Use a `Router` to skip or reorder stages based on pipeline state:

```go
router := agent.NewStaticRouter(map[string]string{
    "classify": "generate",   // skip retrieve + persona for simple queries
    "validate": "end",        // stop after validation, skip learn
})

p := agent.NewPipeline(
    agent.WithStage(agent.IngestStage(ing)),
    agent.WithStage(agent.ClassifyStage(cls)),
    agent.WithStage(agent.RetrieveStage(assembler)),
    agent.WithStage(agent.PersonaStage(sel)),
    agent.WithStage(agent.GateStage(gater)),
    agent.WithStage(agent.GenerateStage(gen)),
    agent.WithStage(agent.ValidateStage(val)),
    agent.WithRouter(router),
)
```

### Checkpointing

Save pipeline state after each stage for crash recovery:

```go
checkpointer := myPostgresCheckpointer()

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

Or use a channel for direct consumption:

```go
ce := agent.NewChannelEmitter(64)
p := agent.NewPipeline(
    agent.WithStage(...),
    agent.WithEmitter(ce),
)

go func() {
    for event := range ce.Events() {
        fmt.Printf("stage %s: %s\n", event.Stage, event.Type)
    }
}()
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
dispatcher.Dispatch(ctx, result)
```

### Memory Recall

Feed stored memories back into context assembly:

```go
agent := &agent.Agent{
    // ...stages...
    RecallFn: func(ctx context.Context, channelID, query string, limit int) ([]string, error) {
        units, err := memoryStore.Recall(ctx, query, memory.RecallOptions{Limit: limit})
        if err != nil {
            return nil, err
        }
        summaries := make([]string, len(units))
        for i, u := range units {
            summaries[i] = u.Content
        }
        return summaries, nil
    },
}
```

Recalled memories are available in `TurnResult.RecalledMemories` after the pipeline runs.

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
)
```
