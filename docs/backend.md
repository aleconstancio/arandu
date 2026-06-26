# Talos Backend

> Go packages, agent pipeline, LLM gateway, context engineering.

## Go Project

Single Go module (`github.com/aleconstancio/talos`) with packages organized by domain.
No workspace file — tests run per-package via `GOWORK=off`.

## Agent Pipeline

7-stage `agent.Agent` orchestrator with `PipelineState` bag (Ingest → Classify → Retrieve → PersonaSelect → Gate → Generate → Validate). Learning is handled out-of-band by `agent.LearningDispatcher` running a `LearningExecutor` in a background goroutine.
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

Sentinel errors are used for programmatic error handling:

```go
if errors.Is(err, session.ErrSessionNotFound) {
    // handle missing session
}

if errors.Is(err, gateway.ErrToolNotFound) {
    // handle missing tool
}
```

## Testing

- Go: standard `testing` package, each package has `_test.go`
- VCR: `engine/providers/shared/vcr/` for LLM provider tests

## Verification

```bash
go test ./...           # Run all tests
golangci-lint run       # Lint
go vet ./...            # Vet
```
