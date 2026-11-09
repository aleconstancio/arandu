# Arandu Backend

> Go packages, agent pipeline, LLM gateway, context engineering.

## Go Project

Single Go module (`github.com/urupedev/arandu/v2`) with packages organized by domain.
Pure Go implementation with `CGO_ENABLED=0` for portable builds and fast test execution.

## Package Layout

| Package | Purpose |
|---------|---------|
| `domain/` | Pure domain types — zero project imports |
| `engine/correspondence/` | Cross-domain structural isomorphism engine and JEV classifier interface |
| `engine/core/agent/` | Pipeline orchestrator with stage composition, learning dispatch, streaming |
| `engine/core/gateway/` | LLM interaction, tool system, MCP adapter, messaging interfaces |
| `engine/core/prompt/` | Context engineering engine: retrieval, dedup, budget, grounding, rendering |
| `engine/core/errors/` | Structured error types with `Op` + `Msg` + `Err` pattern |
| `engine/core/billing/` | Cost tracking interfaces |
| `engine/core/compliance/` | Compliance validation interface |
| `engine/intelligence/` | Content classification: categories, tone, scoring, registry |
| `engine/memory/` | Memory compilation, providers, decay, vector search, structural retrieval |
| `engine/providers/llmiface/` | LLM provider interfaces and runtime registry |
| `engine/providers/gemini/` | Gemini LLM provider |
| `engine/providers/openrouter/` | OpenRouter LLM provider |
| `engine/providers/telegram/` | Telegram social provider |
| `engine/providers/bluesky/` | Bluesky social provider |
| `engine/providers/twitter/` | Twitter social provider |
| `engine/providers/internal/shared/` | HTTP, retry, SSE utilities, VCR testing |
| `behavior/learning/` | Learning executor with observation pipeline |
| `behavior/identity/` | Identity management |
| `behavior/session/` | Session management and storage (Memory & Postgres) |
| `behavior/run/` | Durable runs, events, checkpoints, leases, resume |
| `behavior/goal/` | Bounded goal loop, quiet-window auditor, gates, budgets |
| `behavior/variants/` | Fanout groups, structured comparison, fusion provenance |
| `behavior/walkthrough/` | Anchored revision walkthroughs, cache and staleness |
| `behavior/persona/` | Persona overlay, modulation, resolution |
| `behavior/compact/` | Conversation compaction |
| `behavior/share/` | Conversation sharing |
| `extensions/compliance/` | PII anonymization and grounding validation |
| `extensions/legal/` | Legal document automation extensions |
| `extensions/packs/` | Domain pack schema for declarative agent config |
| `extensions/video/` | Video generation client and tool |
| `infra/` | Infrastructure helpers: auth, DB migrations, middleware, rate limiting |
| `arandu/` | SDK: HTTP server, handlers, middleware, orchestration, streaming |
| `cmd/arandu/` | Main CLI entry point |
| `cmd/arandu-pack/` | Pack management CLI |

## Agent Pipeline

7-stage `agent.Agent` orchestrator with `PipelineState` bag:

```
Ingest → Classify → Retrieve → PersonaSelect → Gate → Generate → Validate
```

Each stage implements the `Stage` interface:

```go
type Stage interface {
    Name() string
    Run(ctx context.Context, state *PipelineState) error
}
```

**Key design rules:**

- Stages are optional — nil implementations are skipped automatically via `nilSafeStage`.
- Each stage declares a state contract: what fields it reads and what it writes.
- Stages must not read fields written by downstream stages or write fields read by upstream stages.
- `maxPipelineIterations = 100` prevents infinite loops.

**Adding a custom stage:**

```go
type myStage struct{}

func (s *myStage) Name() string { return "custom" }

func (s *myStage) Run(ctx context.Context, state *PipelineState) error {
    // read/write PipelineState fields per contract
    return nil
}

a := agent.NewAgent(
    agent.WithIngester(myIngester),
    agent.WithClassifier(myClassifier),
    // ... other stages
)
a.Pipeline().AddStage("custom", &myStage{})
```

**Pipeline construction** uses functional options:

```go
p := agent.NewPipeline(
    agent.WithStage(ingestStage),
    agent.WithStage(classifyStage),
    agent.WithTimeout(30*time.Second),
    agent.WithStageTimeout("generate", 60*time.Second),
)
```

**StageMiddleware** wraps stages with cross-cutting behavior (logging, metrics, error recovery).

**Learning** is out-of-band via `LearningDispatcher` + `LearningExecutor` in a background goroutine.

## Gateway

The gateway handles LLM interaction with structured output and multi-round tool execution.

**Core types:**

- `Gateway` — orchestrates LLM calls with cost tracking
- `Tool` interface — `Name()`, `Description()`, `Schema()`, `Execute(ctx, input)`
- `FuncTool[T]` — type-safe tool with auto-generated JSON Schema from struct tags
- `DefaultToolRegistry` — manages tools, executes tool calls by name

**Tool registration:**

```go
registry := gateway.NewToolRegistry(logger)
registry.Register(myTool)          // implements Tool interface
registry.Unregister("tool-name")   // returns bool
tool, ok := registry.Get("name")   // lookup by name
tools := registry.ListTools()      // returns []domain.ToolDefinition
```

**MCP support** (`engine/core/gateway/mcp/`):

- `MCPAdapter` — connects to MCP servers, discovers and executes tools
- `MCPRegistry` — manages multiple adapters
- Transports: stdio, HTTP, SSE
- Tool auto-discovery with disabled-tools filtering

**Obscura** (recommended — lightweight headless browser, ~30MB memory, no Node.js required):

```go
adapter, err := mcp.NewObscuraAdapter(mcp.ObscuraConfig{
    Stealth: true,                    // anti-detection mode
    Proxy:   "socks5://proxy:1080",   // optional proxy
    Workers: 4,                       // parallel workers
})
adapter.Connect(ctx)
```

Or via server options:

```go
s := arandu.NewServer(
    arandu.WithObscura(mcp.ObscuraConfig{Stealth: true}),
)
```

Requires the `obscura` binary on PATH: download from [releases](https://github.com/h4ckf0r0day/obscura/releases).

**Playwright** (alternative — requires Node.js + Chromium):

```go
adapter, err := mcp.NewMCPAdapter(mcp.ServerConfig{
    Name:    "playwright",
    Type:    "stdio",
    Command: "npx @anthropic-ai/mcp-playwright",
})
adapter.Connect(ctx)
```

## Context Engineering

Assembly pipeline in `engine/core/prompt/`:

```
measure tokens → retrieve items → dedup → allocate budgets → compliance gates → render prompt
```

**Key types:**

- `Engine` — coordinates retrieval, budgeting, gating, and rendering
- `Blueprint` — declarative layer/gate/grounding config (loaded from YAML)
- `Layer` — named context tier with priority, budget, retriever
- `ContextItem` — atomic unit of context with token count and relevance
- `AssembledContext` — final rendered prompt + grounding envelope

**Blueprint DSL** (YAML):

```yaml
name: analysis
preamble:
  role: Expert
  style: precise
layers:
  - name: documents
    priority: 100
    max_tokens: 8000
    query: "SELECT content FROM docs WHERE topic = $1"
    source_table: documents
renderer: xml
grounding:
  enabled: true
  citations: required
```

Blueprints reference retrievers by name — retrievers must be attached programmatically after loading.

**Assembly steps** (`prompt/steps/`):

| Step | Purpose |
|------|---------|
| Token counting | Measure items via tiktoken or word-count heuristic |
| Deduplication | Jaccard similarity, exact match, hash-based |
| Budget allocation | Distribute tokens across layers by priority |
| Compliance gating | Injection detection, PII filtering |
| Grounding | Citation verification |
| Rendering | XML prompt formatting |

**Retrievers:**

- `StaticRetriever` — fixed items (static knowledge, rules)
- `PostgresRetriever` — parameterized SQL queries
- `MemoryRetriever` — bridges `domain.MemoryProvider` into prompt
- `SearchRetriever` — hybrid BM25 + keyword extraction

## Memory

`engine/memory/` provides memory compilation, storage, and recall.

**Memory tiers:** working, episodic, semantic, procedural.

**Key types:**

- `MemoryUnit` — core record with tier, salience, typed facts
- `MemoryProvider` — storage backend interface (Postgres, SQLite, in-memory)
- `Segmenter` — splits observations into compilable segments
- `Compiler` — turns segments into memory units (rule-based or LLM-based)
- `Consolidator` — merges related memories by topic
- `DecayStrategy` — controls memory fading over time

**Decay formula** (exponential):

```
score = salience * exp(-lambda * ageDays) + sigma * log(1 + accessCount) * exp(-mu * daysSinceAccess)
```

**Signal scoring** classifies memory capsules:

- Score ≥ 6 → `KindEpisodeSnapshot`
- Score ≥ 3 → `KindTopicSummary`
- Default → `KindDailySummary` or `KindCaptureSlice`

**Providers** (`engine/memory/providers/`): Postgres, SQLite, in-memory.

**Vector search** (`engine/memory/vector/`): semantic similarity recall via embeddings.

## LLM Providers

**Provider registry** (`engine/providers/llmiface/`):

```go
llmiface.RegisterProvider("gemini", func(cfg ProviderConfig) (LLMClient, error) {
    return gemini.NewClient(cfg), nil
})

client, err := llmiface.NewProvider(domain.ProviderConfig{Type: "gemini", ...})
```

Types are re-exported from `domain/` — `llmiface` aliases exist for backward compatibility.

**VCR testing** (`engine/providers/internal/shared/vcr/`):

Records and replays HTTP interactions as JSON cassettes for deterministic tests.

```go
//go:build vcr

recorder := vcr.NewRecorder(vcr.ModeReplay, "testdata/cassettes")
client := &Client{
    httpClient: &http.Client{Transport: recorder},
}
```

- `Recorder` — `http.RoundTripper` with Record/Replay/Passthrough modes
- `SaveCassette(dir, key, c)` / `LoadCassette(dir, key)` — file I/O helpers
- Cassettes stored in `testdata/cassettes/` per package

## Error Handling

Structured errors in `engine/core/errors/`:

```go
type Error struct {
    Op  Op
    Msg string
    Err error
}
```

- `Op` is a string constant identifying the operation (e.g., `"BlueprintFromYAML"`)
- `Is()` compares by `Op` only — errors with the same Op match regardless of Msg
- Wrap with `errors.E(op, msg, err)`
- Unwrap via standard `errors.Unwrap()`

**Sentinel errors** are defined throughout the codebase:

```go
if errors.Is(err, session.ErrSessionNotFound) { ... }
if errors.Is(err, gateway.ErrToolNotFound) { ... }
if errors.Is(err, agent.ErrStageTimeout) { ... }
```

## Testing

- Standard `testing` package — each package has `_test.go` files
- VCR tests use `//go:build vcr` build tag
- Provider tests in `engine/providers/gemini/` and `engine/providers/openrouter/` use VCR cassettes

## Verification

```bash
# Run all tests (per-package, GOWORK=off)
task test:go

# Run VCR tests (replay mode)
task test:vcr

# Record new VCR cassettes (requires API keys)
task test:vcr:record

# Vet
task vet

# Lint
task lint

# Format
task format

# Build
task build

# Sync workspace
task deps
```
