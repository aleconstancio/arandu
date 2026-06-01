# Thoth Agentic Runtime — Design Spec

Date: 2026-06-01
Status: Approved
Scope: P0-P3 (all tiers)

## Overview

Transform Thoth from a CRUD API with AI libraries into a production agentic runtime capable of hosting VICO's legal automation workloads. Inspired by charmbracelet/crush patterns for Go tooling and agentic architecture.

## Architecture

```
thoth-agentd (NEW)              thoth-api (existing)
├── agent.Pipeline              ├── Auth (JWT + RBAC)
├── maat.Engine                 ├── Events CRUD
├── gateway.Gateway             ├── Dossiers CRUD
├── MCP Adapter                 ├── Ingestion CRUD
├── LLM Providers               ├── Audit Logs
│   ├── OpenRouter              └── SSE Broker
│   └── Google Gemini
└── HTTP/SSE endpoints
```

thoth-agentd is the AI workload service. thoth-api remains the data/CRUD layer. Both share go-libs/ and auth middleware.

## Tracks

### Track A: LLM Provider Implementations

**Deliverables:**
- `go-libs/llm/openrouter/` — Implements `llmiface.LLMClient` via OpenRouter's OpenAI-compatible API
- `go-libs/llm/gemini/` — Implements `llmiface.LLMClient` via Google Gemini native API
- `go-libs/llm/shared/` — HTTP retry, SSE parser, rate limit handling
- `go-libs/llmiface/registry.go` — Provider factory registry with `RegisterProvider()` + `NewProvider()`

**Dependencies:** None (only depends on existing llmiface types)

### Track B: thoth-agentd Service

**Deliverables:**
- `apps/thoth-agentd/` — New Go module with chi router
- Agent endpoints: POST /api/v1/agent/chat, SSE stream, sessions list, tool registration
- Session store (in-memory, later DB-backed)
- Service layer wiring agent.Pipeline → maat.Engine → gateway.Gateway → LLM providers
- AgentConfig loading with JSON file hierarchy
- Multi-tenant JWT auth (reuses go-libs/util/middleware/auth)

**Dependencies:** Track A (LLM providers exist), Track C (MCP available)

### Track C: MCP + OpenTelemetry

**Deliverables:**
- `go-libs/gateway/mcp/` — MCPAdapter (stdio, SSE, HTTP transports) using modelcontextprotocol/go-sdk
- `go-libs/util/tracing/exporter.go` — OTLP gRPC exporter configuration
- Wired into both thoth-api and thoth-agentd

**Dependencies:** None (gateway types exist, MCP SDK is external)

### Track D: Dev Tooling Overhaul

**Deliverables:**
- Root `Taskfile.yaml` replacing Makefile (build, lint, test, format, check, dev, generate)
- `apps/thoth-api/sqlc.yaml` + generated code in `db/gen/`
- Root `.goreleaser.yml` for multi-platform binary releases
- Update `.golangci.yml` to v2 config with expanded linters

**Dependencies:** None (tooling-only changes)

### Track E: CI Expansion + Config + VCR Testing

**Deliverables:**
- Expanded CI matrix: add agent, gateway, identity, intelligence, persona, memory, worker, llm modules
- JSON Schema config generation for AgentConfig (using invopop/jsonschema)
- VCR test infrastructure for LLM provider tests (go-vcr)
- `thoth-agentd schema` CLI command

**Dependencies:** Track A (VCR tests need providers), Track B (schema command needs agentd)
- Can start CI expansion independently; VCR and schema work waits for Track A/B completion

> **Implementation note (2026-06-01):** The CI workflow has been fully expanded to test all 22 Go modules with `-race` detection. Updates are reflected in `.github/workflows/ci.yml`.

## Interface Contracts

### llmiface Registry (Track A provides, Tracks B/C consume)
```go
func RegisterProvider(type string, factory ProviderFactory)
func NewProvider(cfg ProviderConfig) (LLMClient, error)
```

### Agent API Contract (Track B provides, Vico consumes)
| Method | Path | Purpose |
|--------|------|---------|
| GET | /health | Health check |
| POST | /api/v1/agent/chat | Start agent conversation |
| GET | /api/v1/agent/chat/{id}/stream | SSE response stream |
| GET | /api/v1/agent/sessions | List sessions |
| POST | /api/v1/agent/tools/register | Dynamic tool registration |

### MCP ToolAdapter (Track C provides, Track B consumes)
```go
type MCPAdapter struct { ... }
func (a *MCPAdapter) ExecuteTool(ctx, ToolCall) (ToolResult, error)
func (a *MCPAdapter) ListTools() []ToolDefinition
```

## Parallel Execution Order

```
Phase 0 (now): All 5 tracks dispatched simultaneously
  Track A: LLM Providers ─────────────┐
  Track B: thoth-agentd ──────────────┤
  Track C: MCP + OTel ────────────────┤ → Phase 1: Integration
  Track D: Dev Tooling ───────────────┤
  Track E: CI + Config + VCR ────────────────────────────────────────────────────────────────────────────┐
                                                                                                        │
  Phase 1: Track A + C complete → Track B wires providers + MCP ─────────────────────────────────────┐   │
  Phase 2: Track B complete → Track D tooling applied to agentd ─────────────────────────────────────┤   │
  Phase 3: All complete → Track E VCR tests + config schema against finished code ───────────────────┘   │
```

## Verification

Each track's completion criteria:
- Track A: `go test ./go-libs/llm/...` passes with VCR cassettes
- Track B: `curl -X POST localhost:8080/api/v1/agent/chat` returns session_id
- Track C: `go test ./go-libs/gateway/mcp/...` passes; OTel spans visible in exporter
- Track D: `task lint && task test && task build` succeeds
- Track E: `go test -race ./...` passes for all 22 modules; `thoth-agentd schema > schema.json` works
