# Thoth — Agent Laws

## Architecture
Toolkit, not pipeline. 7-stage `agent.Agent` is a convenience; production deployments wire their own orchestration. Learning is out-of-band via `LearningDispatcher` + `LearningExecutor`.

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
