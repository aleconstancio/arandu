# Arandu Backend

> **Legacy (pre-Probat rebrand).** This spec still describes the former `arandu` layout and removed
> packages. Prefer [`PROJECT.md`](../../PROJECT.md) and [`docs/reassessment.md`](../reassessment.md).

> Go packages, deterministic flow graphs, LLM gateway, context engineering (`github.com/aleconstancio/arandu`).
> Canonical package map lives in [PROJECT.md](../../PROJECT.md) and [ADR-0001](../adr/0001-architecture.md).

## Go Project

Single Go module (`github.com/aleconstancio/arandu`) with 25 consolidated packages and `CGO_ENABLED=0`.

## Package Layout

| Package | Purpose |
|---------|---------|
| `arandu` (root) | Pure stdlib contracts: `Scope`, `TrustLevel`, `Privilege`, `ArtifactRef`, `Event`, `StatePatch`, `UISurface`, `Model`, `Tool`, `Gate`, `Verifier` |
| `flow/` | `Graph[S]`, `RunLLMNode` (neuro-symbolic repair loop), `Generate[Out]`, non-blocking HITL, ephemeral `Baton` subagents, `StandardPipeline` |
| `llm/` + `llm/{openai,anthropic,gemini,vcr}` | Multimodal `StreamModel` clients, capability/cost `Router`, VCR test cassettes |
| `tool/` + `tool/mcp/` | Generic typed tools (`tool.New[In, Out]`), streaming `Runner` (`PIICodec`), `SpillMiddleware`, `GateMiddleware`, MCP client |
| `guard/` | `IFCGate`, `PolicyGate`, `CitationVerifier`, `AESGCMTokenVault`, `AuditObserver`, closed-catalog A2UI `Catalog`, `GroundingValidator`, LGPD PII `Anonymizer` |
| `prompt/` + `prompt/tiktoken/` | Budgeted `Engine`, nonce-fenced delimiters, `EpistemicRetriever`, optional `tiktoken` counter |
| `memory/` + `memory/memorypg/` | Epistemic memory kernel (`EvidenceRef`, `Claim`) + Postgres `FORCE RLS` store |
| `run/` + `run/runpg/` | Durable runs, `Worker` pool, versioned `Artifact`s, `AddUsage`, checkpoints, time-travel `Fork`, HITL approvals |
| `pack/` | Declarative YAML Domain Packs + `PolicySpec` |
| `httpapi/` | Stdlib `net/http` Runtime API + `/artifacts` + `/audit` + SSE (`ScopeResolver`) |
| `migrations/` | Embedded SQL schemas (`000001_runtime`, `000002_epistemic_memory`) |
| `boundary/` | Architectural, dependency, and naming invariant tests |
| `cmd/{arandu,arandud}` | Pack CLI and reference Runtime API daemon |
