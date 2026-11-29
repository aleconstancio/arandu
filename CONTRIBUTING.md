# Contributing to Arandu

## Prerequisites

- Go 1.25+
- `just` (task runner) and `golangci-lint`
- PostgreSQL (optional, for Postgres integration tests)
- Nix (`nix develop` provides the reproducible dev shell)

## Getting Started

1. Clone the repo
2. Run verification: `just verify`

## Development Workflow

1. Create a branch from `main`
2. Make changes following [PROJECT.md](PROJECT.md) and [docs/specs/agent-guide.md](docs/specs/agent-guide.md)
3. Run `just verify` (`gofmt`, `CGO_ENABLED=0 golangci-lint`, `go vet`, `go test -count=1`, `go build`)
4. Commit with Conventional Commits (`type(scope): description`)

## Project Structure

- `arandu` (root): stdlib-only shared types, scopes, trust levels, `ArtifactRef`, AG-UI events, JSON patches, A2UI descriptors, interfaces, and sentinel errors
- `flow/`: deterministic `Graph[S]`, `RunLLMNode`, `Generate[Out]`, non-blocking HITL, ephemeral `Baton` handoff, `StandardPipeline`
- `guard/`: `IFCGate`, `PolicyGate`, `CitationVerifier`, `AESGCMTokenVault`, `AuditObserver`, closed-catalog A2UI `Catalog`, `GroundingValidator`, LGPD PII `Anonymizer`
- `tool/` + `tool/mcp/`: generic typed tools, streaming `Runner` (`PIICodec`), `SpillMiddleware`, `GateMiddleware`, MCP client
- `llm/` + `llm/{openai,anthropic,gemini,vcr}`: multimodal `StreamModel` clients, `Router`, VCR test cassettes
- `prompt/` + `prompt/tiktoken/`: context assembly, token budgeting, nonce-fenced provenance delimiters, `EpistemicRetriever`
- `memory/` + `memory/memorypg/`: epistemic memory kernel (`EvidenceRef`, `Claim`) + Postgres `FORCE RLS` store
- `run/` + `run/runpg/`: durable runs, `Worker` pool, versioned `Artifact`s, `AddUsage`, checkpoints, time-travel `Fork`, HITL approvals
- `pack/`: declarative YAML Domain Packs + `PolicySpec`
- `httpapi/`: stdlib `net/http` `/v1` Runtime API + `/artifacts` + `/audit` + SSE (`ScopeResolver`)
- `migrations/`: embedded SQL schemas (`000001_runtime`, `000002_epistemic_memory`)
- `boundary/`: architectural and naming invariant tests
- `cmd/{arandu,arandud}` & `examples/{agent-stream,durable-graph,full-agent}`: CLIs and runnable examples
