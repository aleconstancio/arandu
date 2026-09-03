# Talos — Agent Laws

> The Go framework for building production-ready AI agents.

## Architecture

Talos is a modular Go framework built around a 7-stage agent pipeline (`ingest → classify → retrieve → persona → gate → generate → validate`) with context engineering, memory systems, tool integration, and MCP support. Types flow through `domain/` as concrete structs — never `any`. Learning is out-of-band via background dispatch.

## Module Structure

### Domain (`domain/`)
Pure domain types: classification, persona, tool, completion, memory, LLM message, learning. Zero project imports.

### Engine Core (`engine/core/`)
- `agent/` — Pipeline orchestrator with stage composition, learning dispatch, streaming
- `gateway/` — LLM interaction, tool system, MCP adapter, messaging interfaces
- `prompt/` — Context engineering engine: retrieval, dedup, budget allocation, gating, rendering
- `errors/` — Structured error types (`Op` + `Msg` + `Err`)
- `cost/` — Cost tracking interfaces
- `compliance/` — Compliance validation interface

### Engine Intelligence (`engine/intelligence/`)
Content classification: categories, tone, scoring, registry.

### Engine Memory (`engine/memory/`)
Memory compilation, providers, decay strategies, vector search, recall.

### Engine Providers (`engine/providers/`)
- `llmiface/` — LLM provider interfaces and registry
- `gemini/` — Gemini LLM provider
- `openrouter/` — OpenRouter LLM provider
- `telegram/` — Telegram social provider
- `bluesky/` — Bluesky social provider
- `twitter/` — Twitter social provider
- `internal/shared/` — Internal HTTP, retry, SSE utilities, VCR testing

### Behavior (`behavior/`)
- `learning/` — Learning executor with observation pipeline
- `identity/` — Identity management
- `session/` — Session management and storage
- `persona/` — Persona overlay, modulation, resolution
- `compact/` — Conversation compaction
- `share/` — Conversation sharing

### Extensions (`extensions/`)
- `compliance/` — PII anonymization and grounding validation
- `packs/` — Domain pack schema for declarative agent config, eval, CLI
- `video/` — Video generation client and tool

### Applications (`apps/`)
- `talos-agentd/` — Agent daemon: API, config, handlers, service, server

### CLI (`cmd/`)
- `talos/` — Main CLI entry point
- `talos-pack/` — Pack management CLI

### HTTP Server (`arandu/`)
SDK: HTTP server, handlers, middleware, orchestration, streaming, options.

## Laws

- Single `go.mod` at root
- Interface-driven design — consumers implement only what they need
- VCR testing for LLM providers — no real API calls in CI
- Concrete types from `domain/` package
- Version: Talos v1.1.0

## Anti-Patterns

- Don't make real LLM calls in tests
- Don't bypass the provider registry
- Don't import `engine/providers/` from `engine/core/` (use `domain/` types)

## Go Best Practices

### Error Handling

- Return errors, don't panic
- Wrap with context: `fmt.Errorf("get user %s: %w", id, ErrNotFound)`
- Define sentinel errors as package-level vars with `errors.New`
- Use `errors.Is()` and `errors.As()` for checking
- Error strings: lowercase, no trailing punctuation, no leading capitalization

### Interfaces

- Define interfaces at the consumer, not the producer
- Small interfaces (1-3 methods)
- Accept interfaces, return structs
- Interface satisfaction is implicit — no `implements` keyword

### Concurrency

- Use channels for communication, mutexes for protection
- `context.Context` for cancellation and timeouts
- `sync.WaitGroup` for coordinating goroutines
- Never start goroutines without a way to stop them
- Use `atomic.CompareAndSwap` not `Load`+`Store` for flags

### Testing

- Table-driven tests
- `testing.Short()` to skip long tests
- Test interfaces, not implementations
- VCR for LLM providers — no real API calls in CI

### Code Organization

- One file per concern
- Package names are lowercase, single-word
- Unexported functions/methods by default
- Export only what's needed by consumers
- `internal/` for private packages

### Functional Options

- Configure structs with option functions: `WithX(val) Option`
- Constructor: `NewThing(opts ...Option) *Thing`

## Routing

- Go library tasks → `docs/backend.md`
- Architecture decisions → `docs/architecture.md`
