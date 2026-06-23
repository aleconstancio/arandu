# Talos — Agent Laws

> Formerly "Talos." The intelligence engine of Oficina de Dédalo.

## Architecture
The agent pipeline uses a `Stage` interface with a `Pipeline` struct for composing processing stages. Learning is out-of-band via `LearningDispatcher` + `LearningExecutor`. The worker pattern provides event-driven orchestration for production deployments. Types are concrete (`intelligence.DetailedClassification`, `*persona.ResolvedPersona`, `*maat.AssembledContext`) — not `any`.

## Core Modules
- `agent/` — Pipeline runner with stage composition, learning dispatch, debate
- `maat/` — Budgeted context assembly engine (Maat)
- `memory/` — Memory compilation, providers, decay strategies
- `learning/` — Learning executor with observation pipeline
- `compliance/` — PII anonymization and grounding validation
- `video/` — Video generation client
- `pack/` — Domain pack schema for declarative agent config
- `worker/` — Event-driven worker pattern with routing and backlog
- `gateway/` — Tool system, registry, MCP adapter
- `llmiface/` — LLM provider interfaces and registry
- `llm/` — Gemini and OpenRouter provider implementations

## Laws
- Svelte 5 runes only — no legacy stores, no `export let`
- `createX()` pattern for all reactive utilities
- Go workspace via `go.work` — modules in `core/`, `providers/`, `infra/`, etc.
- Interface-driven design — consumers implement only what they need
- VCR testing for LLM providers — no real API calls in CI
- Structured errors via `util/errors` (`Op` + `Msg` + `Err`)

## Anti-Patterns
- Don't use legacy Svelte stores
- Don't import across Go modules without workspace replace
- Don't make real LLM calls in tests
- Don't bypass the provider registry
- Don't use implicit any in TypeScript

## Routing
- Go library tasks → `docs/backend.md`
- Svelte/component tasks → `docs/frontend.md`
- Architecture decisions → `docs/architecture.md`
