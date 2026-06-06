# Thoth — Agent Laws

## Architecture
The 7-stage `agent.Agent` pipeline is the canonical runtime. All AI workloads flow through it. Recall lives in maat via `MemoryRetriever`. Learning is out-of-band via `LearningDispatcher` + `LearningExecutor`. Types are concrete (`intelligence.DetailedClassification`, `*persona.ResolvedPersona`, `*maat.AssembledContext`) — not `any`.

## Laws
- Svelte 5 runes only — no legacy stores, no `export let`
- `createX()` pattern for all reactive utilities
- Go workspace via `go.work` — shared modules in `go-libs/`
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
