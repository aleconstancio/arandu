# ADR 0001 — Arandu Architecture

- **Status:** accepted (mechanical laws); superseded in part by ADR 0002
- **Date:** 2026-11-29

> **Naming note:** Arandu is the former module name; the module is now
> `github.com/aleconstancio/probat`. The mechanical laws in this ADR remain in force. The root
> contract described here (agent-centric `Message`, `Tool`, `Model`, `Event`, `UISurface`) is
> superseded by [ADR 0002](0002-accountable-decision-runtime.md) (proposed). See
> [`docs/reassessment.md`](../reassessment.md).

## Context

Regulated AI agents (Law, Medicine, Finance) require multi-tenant isolation, verifiable deliverable provenance, distributed HITL resumability, and prompt-injection containment. General-purpose frameworks suffer from cyclic dependencies, chatbot-era callbacks that fail open, and mixing untrusted tool data directly into privileged system prompts.

## Decision

Arandu is structured as a single, pure-Go (`CGO_ENABLED=0`) module (`github.com/aleconstancio/arandu`) governed by six architectural invariants enforced mechanically in `boundary/boundary_test.go`:

1. **Root-Contract Inversion (`package arandu`):** The module root imports only the Go standard library and defines universal primitives (`Scope`, `TrustLevel`, `Privilege`, `ArtifactRef`, `ArtifactStatus`, `Message`, `Part`, `Event`, `StatePatch`, `UISurface`, `Usage`) and small consumer interfaces (`Model`, `StreamModel`, `Decider`, `Tool`, `Gate`, `Verifier`, `ContextBuilder`, `Observer`).
2. **Deterministic Graph, Workers & Versioned Artifacts (`flow/` + `run/`):** Control flow, checkpoints, time-travel `Fork`, horizontally scalable `run.Worker` leases, versioned `Artifact` ledgers (`run_artifacts`), and non-blocking HITL (`StatusBlocked`) live in `flow/` and `run/`. LLMs execute inside bounded `RunLLMNode` repair loops enforced by `arandu.Verifier` (`CitationVerifier`, `GroundingValidator`, `CatalogVerifier`).
3. **Control-vs-Data IFC & Encrypted PII Vault (`guard/` + `prompt/` + `tool/`):** Monotonic `TrustLevel` propagates from retrieved memories and external tools (`TrustUntrustedExternal`), gating `PrivilegePrivileged` tools behind `guard.IFCGate`. LGPD/HIPAA PII is symmetrically masked on LLM egress (`PIICodec`) and sealed cross-pod via `AESGCMTokenVault` (`tenant_id:run_id` AAD).
4. **Proof-Carrying Bi-Temporal Memory (`memory/`):** Tier 0 `EvidenceRef` (SHA-256) → Tier 1 `Claim` (verbatim span proof, bi-temporal `AsOf` recall), gated by `QuarantineGate` with zero HTTP/network coupling in the core kernel.
5. **Host-Injected Tenancy & Audit Dossiers (`httpapi/`):** `httpapi` uses stdlib `net/http` `ServeMux`, delegates identity to fail-closed `ScopeResolver`, exposes `/v1/runs/{id}/artifacts`, and exports SHA-256-verified `AuditBundle`s at `GET /v1/runs/{id}/audit`.
6. **Leaf-Isolated Heavy Dependencies:** `pgx/v5` lives exclusively in `*pg` adapters (`memory/memorypg`, `run/runpg`, `cmd/arandud`); `tiktoken-go` lives exclusively in `prompt/tiktoken`.
