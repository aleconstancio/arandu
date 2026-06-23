# Learning System Wiring Plan

**Date:** 2026-06-06
**Status:** IMPLEMENTED
**Depends on:** v0.2.0 (LearningDispatcher extraction)

---

## Problem

Learning is extracted from the pipeline (`LearningDispatcher` runs learners in background goroutines) but the learners themselves are stubs. `DefaultLearner` copies `MemoryOps` from `ResponsePlan` to `LearningResult` and never executes them. No memory is stored, no identity stances are extracted, no persona overlays are adjusted, and no feedback loop feeds learning back into context assembly.

The existing `go-libs/memory` has a full stack (providers, segmenters, compilers, consolidators, decay) that is built but disconnected. Identity and persona have data structures (`StanceEvent`, `AdaptivePersonaMemory`) but nothing writes to them.

## Goal

Wire learning into a real system with these properties:
1. **Background execution** — learning never blocks the response pipeline
2. **Modular tactics** — each learning tactic (memory, stance, persona) is an independent, swappable unit
3. **Observation pipeline** — raw `LearningResult` → Segmenter → Compiler → MemoryProvider
4. **Stance extraction** — observations that express positions become `StanceEvent` writes
5. **Persona adaptation** — behavioral observations update `AdaptivePersonaMemory`
6. **Recall integration** — stored memories are fed back into context assembly (the feedback loop)

## Architecture

```
LearningResult (from LearningDispatcher)
       │
       ▼
  LearningExecutor ──────────────────────────────────┐
       │                                              │
       ├── ObservationPipeline (segment → compile → store)
       │       │
       │       ├── memory.Segmenter (TimeSegmenter)
       │       ├── memory.Compiler (RuleBasedCompiler)
       │       └── memory.MemoryProvider.Store()
       │
       ├── StanceExtractor (observation → StanceEvent)
       │       │
       │       └── StanceEventStore.Append()
       │
       └── PersonaAdapter (observation → AdaptivePersonaMemory)
               │
               └── PersonaMemoryStore.Update()
```

### Module Boundaries

- `agent` defines `LearningExecutor` interface (no dependency on memory/identity/persona)
- `learning` package (new) implements `LearningExecutor` by composing memory, identity, persona
- `learning` package depends on `agent`, `memory`, `identity`, `persona`
- Consumer wires everything together at startup

This keeps agent as the leaf module with no new dependencies.

---

## Task 1: Define LearningExecutor Interface (agent module)

**File:** `go-libs/agent/learning.go`

```go
// LearningExecutor processes learning results in the background.
// Implementations should be non-blocking and idempotent.
type LearningExecutor interface {
    // Execute processes a learning result. Returns immediately;
    // work happens in the background. Context is detached from request.
    Execute(ctx context.Context, result LearningResult)
}
```

**Why no `LearningTactic` interface?** The user explicitly argued against crystallizing tactics. `LearningExecutor` is a single injection point — the caller decides how to compose tactics internally. This preserves flexibility for experimentation.

**File:** `go-libs/agent/dispatch.go` — update `LearningDispatcher` to accept `LearningExecutor` instead of `[]Learner`.

```go
type LearningDispatcher struct {
    executor LearningExecutor
    logger   *slog.Logger
}

func NewLearningDispatcher(executor LearningExecutor, logger *slog.Logger) *LearningDispatcher {
    return &LearningDispatcher{executor: executor, logger: logger}
}

func (d *LearningDispatcher) Dispatch(ctx context.Context, result LearningResult) <-chan struct{} {
    done := make(chan struct{})
    go func() {
        defer close(done)
        detached := context.Background()
        d.executor.Execute(detached, result)
    }()
    return done
}
```

**Tests:** `dispatch_test.go` — mock executor, verify `Execute` called, verify `done` channel closes.

---

## Task 2: Observation Pipeline (new `learning` package)

**Package:** `go-libs/learning/`

### Files

- `learning.go` — `LearningExecutor` implementation (the orchestrator)
- `observation.go` — `Observation` type (what the segmenter processes)
- `pipeline.go` — Segment → Compile → Store pipeline
- `stance.go` — Stance extraction from observations
- `persona.go` — Persona adaptation from observations
- `recall.go` — Recall integration (reading memories back)

### 2a: Observation Type

```go
// Observation is a structured unit derived from a LearningResult.
type Observation struct {
    Source      string         // "conversation", "stance", "behavior"
    ChannelID   string
    Content     string         // The text content
    Topic       string         // Extracted topic
    Metadata    map[string]any // Arbitrary metadata
    CreatedAt   time.Time
}
```

### 2b: LearningExecutor Implementation

```go
type DefaultLearningExecutor struct {
    memory      memory.MemoryProvider
    segmenter   memory.Segmenter
    compiler    memory.Compiler
    stanceStore StanceEventStore
    personaStore PersonaMemoryStore
    logger      *slog.Logger
}

type StanceEventStore interface {
    Append(ctx context.Context, event identity.StanceEvent) error
}

type PersonaMemoryStore interface {
    Update(ctx context.Context, mem persona.AdaptivePersonaMemory) error
}
```

**Execute flow:**
1. Convert `LearningResult` to `[]Observation`
2. Run observations through segmenter → compiler → store
3. Extract stance events from observations → append to stance store
4. Extract persona signals → update persona memory store
5. Log errors, never propagate

### 2c: Observation Pipeline

```go
func (e *DefaultLearningExecutor) runPipeline(ctx context.Context, observations []Observation) error {
    for _, obs := range observations {
        // Segment
        units, err := e.segmenter.Segment(ctx, memory.SegmentInput{
            Content:   obs.Content,
            Source:     obs.Source,
            ChannelID: obs.ChannelID,
            Metadata:  obs.Metadata,
        })
        if err != nil {
            e.logger.Warn("segmentation failed", "error", err)
            continue
        }
        // Compile
        for _, unit := range units {
            compiled, err := e.compiler.Compile(ctx, unit)
            if err != nil {
                e.logger.Warn("compilation failed", "error", err)
                continue
            }
            // Store
            if err := e.memory.Store(ctx, compiled); err != nil {
                e.logger.Warn("storage failed", "error", err)
            }
        }
    }
    return nil
}
```

### 2d: Stance Extraction

```go
func (e *DefaultLearningExecutor) extractStances(ctx context.Context, observations []Observation) {
    for _, obs := range observations {
        if obs.Source != "conversation" {
            continue
        }
        event := identity.StanceEvent{
            ChannelID:     obs.ChannelID,
            Topic:         obs.Topic,
            Position:      obs.Content,
            Action:        identity.ActionAdd,
            EvidenceType:  identity.EvidenceExplicitClaim,
            Confidence:    0.5, // Default, can be refined by LLM later
            CreatedAt:     obs.CreatedAt,
        }
        if err := e.stanceStore.Append(ctx, event); err != nil {
            e.logger.Warn("stance append failed", "error", err)
        }
    }
}
```

### 2e: Persona Adaptation

```go
func (e *DefaultLearningExecutor) adaptPersona(ctx context.Context, observations []Observation) {
    for _, obs := range observations {
        if obs.Source != "behavior" {
            continue
        }
        mem := persona.AdaptivePersonaMemory{
            ChannelID:     obs.ChannelID,
            AdaptiveStyle: obs.Metadata,
            Confidence:    0.5,
            Source:        "learning",
            UpdatedAt:     time.Now(),
        }
        if err := e.personaStore.Update(ctx, mem); err != nil {
            e.logger.Warn("persona update failed", "error", err)
        }
    }
}
```

### 2f: Recall Integration

```go
// RecallContext returns recent memories relevant to the current context.
func (e *DefaultLearningExecutor) RecallContext(ctx context.Context, channelID, query string, limit int) ([]memory.MemoryUnit, error) {
    return e.memory.Recall(ctx, query, memory.RecallOptions{
        Limit: limit,
        Tiers: []memory.MemoryTier{memory.TierEpisodic, memory.TierSemantic},
    })
}
```

This method is called by the context assembly stage (not a pipeline stage — injected into `ContextBuilder` or similar).

**Tests:**
- `observation_test.go` — observation creation, metadata handling
- `pipeline_test.go` — segment → compile → store with mock segmenter/compiler/provider
- `stance_test.go` — stance extraction from observations, source filtering
- `persona_test.go` — persona adaptation, source filtering
- `learning_test.go` — full executor flow with all mocks

---

## Task 3: Recall Integration (Feedback Loop)

**Problem:** Memories stored by learning are never read back. This is the feedback loop.

### Approach

The `ContextBuilder` (or equivalent context assembly in the agent) needs access to recalled memories. This is a consumer-side change, not an agent-lib change.

**Key constraint:** Agent cannot import `memory` package (would break module boundary). So we define a simple `RecallFunc` type in agent that the consumer adapts.

**File:** `go-libs/agent/learning.go` — add alongside `LearningExecutor`:

```go
// RecallFunc retrieves relevant memories for a channel and query.
// Returns string summaries of recalled memories.
// Nil-safe: if not set, recall is skipped.
type RecallFunc func(ctx context.Context, channelID, query string, limit int) ([]string, error)
```

**File:** `go-libs/agent/agent.go` — add `WithRecallFunc` option:

```go
func WithRecallFunc(fn RecallFunc) AgentOption {
    return func(a *Agent) { a.recallFunc = fn }
}
```

**Consumer adaptation:**
```go
agent.WithRecallFunc(func(ctx context.Context, channelID, query string, limit int) ([]string, error) {
    units, err := store.Recall(ctx, query, memory.RecallOptions{Limit: limit})
    if err != nil {
        return nil, err
    }
    summaries := make([]string, len(units))
    for i, u := range units {
        summaries[i] = u.Content
    }
    return summaries, nil
})
```

In `Agent.Run`, after building context, call `recallFunc` if set and merge string summaries into context as additional background information.

**Tests:** Agent test with mock recall function.

---

## Task 4: Wire Everything Together (Consumer-Side)

**File:** `cmd/talos-agent/main.go` or equivalent consumer code.

```go
// Create memory stack
store := providers.NewInMemoryProvider() // or postgres.NewProvider(...)
segmenter := memory.NewTimeSegmenter()
compiler := memory.NewRuleBasedCompiler()

// Create learning executor
executor := learning.NewDefaultLearningExecutor(
    store, segmenter, compiler,
    stanceStore, // identity store impl
    personaStore, // persona store impl
    logger,
)

// Create dispatcher
dispatcher := agent.NewLearningDispatcher(executor, logger)

// Create agent with recall
agent := agent.NewAgent(
    llmClient,
    agent.WithLearningDispatcher(dispatcher),
    agent.WithRecallFunc(func(ctx context.Context, channelID, query string) ([]memory.MemoryUnit, error) {
        return store.Recall(ctx, query, memory.RecallOptions{Limit: 5})
    }),
)
```

This is documentation/planning — actual consumer wiring depends on the deployment target.

---

## Task 5: Integration Tests

**File:** `go-libs/learning/integration_test.go`

End-to-end test with real `InMemoryProvider`:
1. Create executor with in-memory stores
2. Dispatch a `LearningResult` with observations
3. Wait for dispatch to complete
4. Verify memories stored via `Recall`
5. Verify stance events appended
6. Verify persona memory updated

---

## Task 6: Documentation

- Update `go-libs/agent/README.md` — LearningExecutor section
- Update `go-libs/agent/CHANGELOG.md` — v0.3.0 entry
- Bump `VERSION` to v0.3.0
- Update `docs/architecture.md` — learning system section

---

## File Summary

| Package | File | Action |
|---------|------|--------|
| `agent` | `learning.go` | Create — `LearningExecutor` interface + `RecallFunc` type |
| `agent` | `dispatch.go` | Modify — use `LearningExecutor` instead of `[]Learner` |
| `agent` | `dispatch_test.go` | Modify — test with mock executor |
| `agent` | `agent.go` | Modify — add `WithRecallFunc`, recall in `Run` |
| `agent` | `agent_test.go` | Modify — recall integration test |
| `learning` | `learning.go` | Create — `DefaultLearningExecutor` |
| `learning` | `observation.go` | Create — `Observation` type |
| `learning` | `pipeline.go` | Create — segment → compile → store |
| `learning` | `stance.go` | Create — stance extraction |
| `learning` | `persona.go` | Create — persona adaptation |
| `learning` | `recall.go` | Create — recall helpers |
| `learning` | `*_test.go` | Create — unit tests |
| `learning` | `integration_test.go` | Create — end-to-end test |

## Open Questions

1. **Observation creation from LearningResult** — `LearningResult` has `MemoryOps` (dead-end `{Op, Key, Value}`) and `Observations []string`. The observation converter needs to parse observations into structured `Observation` objects. Should we add topic extraction here (simple keyword matching) or leave it to the compiler?

2. **Stance confidence** — Currently hardcoded to 0.5. Should we add an LLM-based stance classifier as a future tactic, or keep it deterministic?

3. **Memory tier assignment** — `RuleBasedCompiler` assigns tiers. Should the learning system override tier assignment for certain observation types?

4. **Consolidation scheduling** — `SalienceConsolidation` exists but is never called. Should we add a background consolidation loop (timer-based) to the executor, or leave it to the consumer?

---

## Execution Order

1. Task 1 (LearningExecutor interface) — foundation
2. Task 2a-2c (Observation type + pipeline) — core learning
3. Task 2d-2e (Stance + persona) — parallelizable with 2c
4. Task 3 (Recall) — depends on Task 2c storing memories
5. Task 4 (Consumer wiring) — depends on all above
6. Task 5 (Integration tests) — depends on Task 4
7. Task 6 (Docs) — last

Tasks 2d, 2e are independent of each other and can be done in parallel.
