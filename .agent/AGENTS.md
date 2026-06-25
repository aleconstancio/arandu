# Talos — Agent Laws

> The intelligence engine of Oficina de Dédalo.

## Architecture
The agent pipeline uses a `Stage` interface with a `Pipeline` struct for composing processing stages. Learning is out-of-band via `LearningDispatcher` + `LearningExecutor`. The worker pattern provides event-driven orchestration for production deployments. Types are concrete (`intelligence.DetailedClassification`, `*persona.ResolvedPersona`, `*maat.AssembledContext`) — not `any`.

## Module Structure

### Engine Core (`engine/core/`)
- `agent/` — Pipeline runner with stage composition, learning dispatch, debate, orchestration, streaming
- `maat/` — Budgeted context assembly engine (Maat): allocator, blueprint, grounding, retrieval, renderer
- `gateway/` — Tool system, registry, MCP adapter, repository, stream
- `compliance/` — Interfaces for compliance validation
- `persona/` — Interfaces for persona resolution
- `tool/` — Tool adapter and types

### Engine Intelligence (`engine/intelligence/`)
- Classification engine: categories, pillars, tone, scoring, registry

### Engine Memory (`engine/memory/`)
- Memory compilation, providers, decay strategies, vector search, recall, compilers

### Engine Providers (`engine/providers/`)
- `llmiface/` — LLM provider interfaces and registry
- `gemini/` — Gemini LLM provider implementation
- `openrouter/` — OpenRouter LLM provider implementation
- `socialiface/` — Social platform interfaces and registry
- `telegram/` — Telegram social provider
- `bluesky/` — Bluesky social provider
- `twitter/` — Twitter social provider
- `shared/` — Shared HTTP, retry, SSE utilities, VCR testing

### Behavior (`behavior/`)
- `learning/` — Learning executor with observation pipeline, persona, stance, store
- `identity/` — Identity management
- `session/` — Session management and storage
- `minotaur/` — Persona overlay, modulation, resolution, seeds

### Extensions (`extensions/`)
- `compliance/` — PII anonymization and grounding validation pipeline
- `video/` — Video generation client and tool
- `packs/` — Domain pack schema for declarative agent config, eval, CLI

### Applications (`apps/`)
- `talos-agentd/` — Agent daemon: API, config, handlers, service, server
- `talos-api/` — API server: handlers, repositories, seed, service, SQLC

### CLI (`cmd/`)
- `talos/` — Main CLI entry point
- `talos-pack/` — Pack management CLI

### HTTP Server (`talos/`)
- HTTP server, handlers, middleware, orchestration, streaming, options

### Infrastructure
- `docs/` — Architecture, backend, frontend, getting-started docs, OpenAPI spec
- `templates/` — Code templates
- `examples/` — Example configurations

## Laws
- Go workspace via `go.work` — modules in `engine/`, `behavior/`, `extensions/`, `apps/`, etc.
- Interface-driven design — consumers implement only what they need
- VCR testing for LLM providers — no real API calls in CI
- Structured errors via `util/errors` (`Op` + `Msg` + `Err`)
- Concrete types — `intelligence.DetailedClassification`, `*persona.ResolvedPersona`, `*maat.AssembledContext`

## Anti-Patterns
- Don't import across Go modules without workspace replace
- Don't make real LLM calls in tests
- Don't bypass the provider registry
- Don't use implicit any in TypeScript

## Routing
- Go library tasks → `docs/backend.md`
- Architecture decisions → `docs/architecture.md`
