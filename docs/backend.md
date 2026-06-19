# Thoth Backend

> Go libraries, agent pipeline, LLM gateway, context engineering.

## Go Workspace
43 modules linked via `go.work`. Each library has its own `go.mod`.
Cross-module replaces within workspace (e.g., `gateway` replaces `llmiface`).

## Agent Pipeline
7-stage `agent.Agent` orchestrator with `PipelineState` bag (Ingest → Classify → Retrieve → PersonaSelect → Gate → Generate → Validate). Learning is handled out-of-band by `agent.LearningDispatcher` running a `LearningExecutor` in a background goroutine — see [Learning System Wiring](superpowers/plans/2026-06-06-learning-system-wiring.md) for the executor contract and `go-libs/learning/` for the default implementation.
Stages are optional (nil = skip). Production deployments wire their own via `NewAgent(opts ...AgentOption)`.

## Gateway
`GatewayRepository` split into 7 focused interfaces.
MCP support: stdio, HTTP, SSE transports.
Tool auto-discovery and merge with built-in tools.

## Context Engineering (Maat)
Assembly pipeline: measure tokens → retrieve items → dedup → allocate budgets → compliance gates → render prompt.
Blueprint-based context strategies.

## LLM Providers
`llmiface.RegisterProvider()` / `llmiface.NewProvider()` — runtime provider selection.
VCR testing framework: recorded HTTP cassettes, no real API calls in CI.

## Error Handling
`util/errors` — `Op` + `Msg` + `Err` structured error wrapping.

## Testing
- Go: standard `testing` package, each module has `_test.go`
- JS/TS: Vitest for frontend
- VCR: `go-libs/testing/vcr/` for LLM provider tests

## Verification
```bash
task lint    # golangci-lint + biome (Makefile is a shim to Taskfile)
task test    # Go tests + JS tests
```
