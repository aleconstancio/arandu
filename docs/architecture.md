# Thoth Architecture

> Go workspace structure, shared libraries, applications.

## Top-Level

```
thoth/
├── go.work                    # Go workspace (30 modules)
├── go-libs/                   # Shared Go libraries
│   ├── agent/                 # 7-stage pipeline orchestrator + LearningDispatcher
│   ├── auth/                  # JWT + bcrypt
│   ├── db/                    # Database + migrations
│   ├── gateway/               # LLM gateway + tool system + MCP
│   │   └── mcp/               # Model Context Protocol adapter
│   ├── identity/              # Event-sourced participant identity
│   ├── intelligence/          # Content classifier (27 categories)
│   ├── llm/
│   │   ├── gemini/            # Google Gemini client
│   │   ├── openrouter/        # OpenRouter (OpenAI-compat) client
│   │   └── shared/            # Shared HTTP utils + retry + error sentinels
│   ├── llmiface/              # Platform-agnostic LLM interface + provider registry
│   ├── maat/                  # MMU / context engineering engine
│   ├── memory/                # Episodic/semantic memory
│   │   ├── compilers/
│   │   ├── providers/
│   │   └── recall/
│   ├── persona/               # Identity profiles + style overlays
│   ├── testing/
│   │   ├── dbtest/            # Test helpers
│   │   └── vcr/               # VCR test framework
│   ├── util/
│   │   ├── brformat/
│   │   ├── ctxutil/
│   │   ├── env/
│   │   ├── errors/            # Op + Msg + Err structured errors
│   │   ├── httperror/
│   │   ├── idgen/
│   │   ├── middleware/
│   │   ├── sse/
│   │   ├── timeutil/
│   │   └── tracing/
│   └── worker/                # Event-driven worker pattern
├── apps/
│   ├── thoth-agentd/          # Agentic runtime daemon
│   ├── thoth-api/             # REST API server
│   ├── thoth-docs/            # Component documentation site
│   └── thoth-web/             # Svelte 5 dashboard
├── cmd/
│   └── thoth-pack/            # Domain Pack CLI (validate, dump, schema)
├── domains/                   # Reference Domain Packs (discord, support, sales, marketing)
├── go-libs/pack/              # Domain Pack loader + validation
├── templates/starter/         # Starter project template
├── docs/superpowers/          # Design specs + implementation plans
├── Taskfile.yaml              # Canonical build system
├── docker-compose.yml         # 4 services
├── biome.json                 # JS/TS linting
└── flake.nix                  # Nix dev shell
```

## Module Dependency Chain

```
llmiface (foundation types)
  ↑
gateway (uses llmiface, adds tool system + MCP)
  ↑
agent (uses gateway, orchestrates pipeline)
  ↑
maat (context engineering, independent but used by agent)
  ↑
pack (Domain Pack loader — composes persona, tool, blueprint, eval YAML)

intelligence (independent classifier)
persona (independent identity)
identity (independent event sourcing)
memory (independent memory)
worker (independent event processing)
learning (DefaultLearningExecutor — composes memory, identity, persona)
auth (JWT + password hashing)
db (database + migrations)
util/* (foundation utilities)
llm/* (provider implementations implementing llmiface)
```

## Cross-Project Consumers

| Consumer | Imports |
|----------|---------|
| vico | auth, db, llmiface, maat, worker, util/middleware, llm/gemini, llm/openrouter |
| maze | db, gateway, identity, intelligence, persona, util/timeutil |
| thoth-web | bindrunes (npm) |

## Learning System & Feedback Loop

The learning system enables adaptive behavior by processing conversation outcomes into stored memories, stance events, and persona adjustments that feed back into future context assembly.

### Architecture

```
Agent Pipeline (Run)
  │
  ├──→ TurnResult.LearningResult
  │         │
  │         ▼
  │    LearningDispatcher.Dispatch()
  │         │
  │         ▼ (background goroutine)
  │    LearningExecutor.Execute()
  │         │
  │         ├──→ ObservationPipeline
  │         │         │
  │         │         ├── Segmenter.Segment()  → []Segment
  │         │         ├── Compiler.Compile()   → MemoryUnit
  │         │         └── MemoryProvider.Store()
  │         │
  │         ├──→ StanceExtractor
  │         │         │
  │         │         └── StanceEventStore.Append()
  │         │
  │         └──→ PersonaAdapter
  │                   │
  │                   └── PersonaMemoryStore.Update()
  │
  └──→ RecallFunc (feedback loop)
            │
            └── MemoryProvider.Recall() → context assembly
```

### Key Components

| Component | Package | Purpose |
|-----------|---------|---------|
| `LearningExecutor` | `agent` | Interface for processing learning results |
| `DefaultLearningExecutor` | `learning` | Orchestrates memory, stance, persona adaptation |
| `LearningDispatcher` | `agent` | Background goroutine launcher for learning |
| `RecallFunc` | `agent` | Function type for retrieving memories |
| `SalienceConsolidator` | `memory` | Merges related memory units |
| `TimeSegmenter` | `memory` | Groups observations by time windows |

### Data Flow

1. **Pipeline produces `LearningResult`** — After generation, the agent captures stance updates, persona adjustments, and learning summary
2. **Dispatcher sends to background** — `LearningDispatcher.Dispatch()` spawns a goroutine with detached context
3. **Executor processes observations** — Converts `LearningResult` to `[]Observation`, runs through segment → compile → store pipeline
4. **Stance extraction** — Observations with source "stance_update" become `StanceEvent` writes
5. **Persona adaptation** — Observations with source "persona_adjust" update `AdaptivePersonaMemory`
6. **Consolidation** — Background loop periodically merges related episodic memories by topic
7. **Recall integration** — `RecallFunc` retrieves stored memories for context assembly (the feedback loop)

### Consumer Wiring

```go
// Create memory stack
store := providers.NewInMemoryProvider() // or postgres.NewProvider(...)
segmenter := &memory.TimeSegmenter{}
compiler := compilers.NewRuleBasedCompiler()
consolidator := &memory.SalienceConsolidator{}

// Create learning executor with consolidation
executor := learning.NewDefaultLearningExecutor(
    store, segmenter, compiler,
    stanceStore, personaStore, logger,
).WithConsolidator(consolidator)
executor.StartConsolidation(1 * time.Hour)

// Create dispatcher
dispatcher := agent.NewLearningDispatcher(executor, logger)

// Create agent with recall
agent := agent.NewAgent(
    llmClient,
    agent.WithLearningDispatcher(dispatcher),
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
    }),
)
```

### Module Boundaries

- `agent` defines `LearningExecutor` interface and `RecallFunc` type (no dependency on memory/identity/persona)
- `learning` package implements `LearningExecutor` by composing memory, identity, persona
- Consumer wires everything together at startup
- This keeps `agent` as the leaf module with no new dependencies
