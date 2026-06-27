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

### HTTP Server (`talos/`)
SDK: HTTP server, handlers, middleware, orchestration, streaming, options.

### Infrastructure
- `docs/` — Architecture, backend, OpenAPI spec
- `templates/` — Code templates
- `examples/` — Example configurations

## Laws

- Single `go.mod` at root
- Interface-driven design — consumers implement only what they need
- VCR testing for LLM providers — no real API calls in CI
- Concrete types from `domain/` package
- Version: Talos v1.0.0 (unified version, no per-module versions)

## Anti-Patterns

- Don't make real LLM calls in tests
- Don't bypass the provider registry
- Don't import `engine/providers/` from `engine/core/` (use `domain/` types)

## Routing

- Go library tasks → `docs/backend.md`
- Architecture decisions → `docs/architecture.md`
