# Changelog

All notable changes to Arandu will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.1] - 2026-11-30

### Fixed

- **Security & dependencies (`go.mod`, `go.sum`)**: Upgraded `golang.org/x/text` to `v0.41.0` to resolve `GO-2026-6629` (`govulncheck`).
- **CI/CD & `gosec` (`.github/workflows/ci.yml`, `internal/sqlutil/`, `guard/vault.go`)**: Built `gosec` on Go 1.26 in CI and resolved `G115` / `G407` findings.
- **PostgreSQL integration tests (`memory/memorypg/`, `run/runpg/`)**: Applied `000001_runtime.up.sql` before `EnsureSchema` for `outbox_events` and normalized `JSONB` formatting in checkpoint assertions.

### Added

- **Versioning & Release Law**: Documented SemVer 2.0.0 and immutable `v*` tag rules in `AGENTS.md`, `CONTRIBUTING.md`, and `docs/specs/agent-guide.md`.

## [1.0.0] - 2026-11-29

### Added

- **Stdlib-only root contracts (`package arandu`)**: `Scope`, `TrustLevel`, `Privilege`, `ArtifactRef`, `ArtifactStatus`, `Message`, `Part`, `Event`, `StatePatch`, `UISurface`, `Usage`, consumer interfaces (`Model`, `StreamModel`, `Tool`, `Gate`, `Verifier`, `ContextBuilder`, `Observer`), and sentinel errors.
- **Deterministic graph orchestration (`flow/`)**: `Graph[S]`, `RunLLMNode` neuro-symbolic repair loop, `Generate[Out]` typed extraction, stateful HITL approvals with resume propagation, ephemeral `Baton` sub-agent handoffs, and `StandardPipeline`.
- **Durable run store & cloud worker (`run/` + `run/runpg/`)**: PostgreSQL `FORCE ROW LEVEL SECURITY` runs, `run.Worker` pool (durable `Leases`, heartbeats, `ReapTenant`), versioned `Artifact` ledger, `AddUsage`, checkpoints, time-travel `Fork`, HITL `Approval`s, and `PatchState` CAS.
- **Proof-carrying epistemic memory (`memory/` + `memory/memorypg/`)**: Tier 0 `EvidenceRef` (SHA-256) and Tier 1 `Claim` (verbatim byte-span proof, `AsOf` bi-temporal recall), `QuarantineGate`, and Postgres `FORCE RLS` store (zero `net/http`).
- **Control-vs-Data guards & regulated compliance (`guard/` + `tool/` + `prompt/`)**: `IFCGate`, `PolicyGate`, `Chain`, `CitationVerifier`, `AESGCMTokenVault`, `AuditObserver` (OTel GenAI SemConv), closed-catalog A2UI `Catalog`, `GroundingValidator`, symmetric LGPD/HIPAA PII `Anonymizer` (`PIICodec` across tool calls + `TokenVault` across HITL), generic stdlib-reflected `tool.New[In, Out]`, streaming `Runner`, `SpillMiddleware`, and MCP client (`tool/mcp`) enforcing `TrustUntrustedExternal`.
- **Bi-temporal context & verifiable audit dossier (`prompt/` + `httpapi/`)**: `ContextRequest.AsOf` bi-temporal recall, `GET /v1/runs/{id}/artifacts`, and `GET /v1/runs/{id}/audit` (`AuditBundle` verified via `VerifyAuditBundle`).
- **Zero-key CLI demo (`cmd/arandu demo`)**: Interactive demonstration of epistemic proof, LGPD masking, IFC suspension, HITL resume, and audit trail.
- **LLM providers (`llm/` + `llm/{openai,anthropic,gemini,vcr}`)**: Registry, tier/cost `Router`, native multimodal `StreamModel` clients for OpenAI/OpenRouter/Kronk/Ollama, Anthropic, and Gemini, plus offline VCR cassettes.
- **AG-UI HTTP/SSE Runtime API (`httpapi/`)**: Stdlib `net/http` server with fail-closed `ScopeResolver`, SSE replay & live tailing (`?follow=true`), `/artifacts`, `/audit`, and bidirectional `/actions`.
- **CLIs & Domain Packs (`cmd/arandu`, `cmd/arandud`, `pack/`)**: Declarative YAML Domain Packs with `PolicySpec` and reference Runtime API daemon.
