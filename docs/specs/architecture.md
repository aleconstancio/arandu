# Arandu Architecture

> **Legacy (pre-Probat rebrand).** This spec still describes the former `arandu` layout and removed
> packages (`flow/`, `llm/`, `prompt/`, `tool/`). Prefer [`PROJECT.md`](../../PROJECT.md) and
> [`docs/reassessment.md`](../reassessment.md).

> High-assurance Go runtime for auditable, artifact-producing AI agents (`github.com/aleconstancio/arandu`).
> Canonical topology and dependency rules live in [PROJECT.md](../../PROJECT.md) and [ADR-0001](../adr/0001-architecture.md).

## Design Principles

1. **stdlib root contracts**: Shared types, scopes, trust levels, artifact refs, AG-UI events, JSON patches, and A2UI descriptors live in root `package arandu` with zero external or sibling imports.
2. **deterministic graph + probabilistic nodes**: Control flow, retries, checkpoints, `run.Worker` leases, versioned `Artifact` ledgers, and HITL suspensions live in `flow/` and `run/`; LLMs run inside scoped `RunLLMNode` steps with deterministic `arandu.Verifier` repair loops (`CitationVerifier`, `GroundingValidator`, `CatalogVerifier`).
3. **data-plane vs. control-plane isolation**: `tool.SpillMiddleware`, `tool.Runner` (`PIICodec`), `guard.IFCGate`, `guard.AESGCMTokenVault`, and `guard.CatalogVerifier` isolate untrusted inputs and sensitive PII from privileged instructions and UI rendering.
4. **leaf-isolated heavy deps**: `pgx/v5` lives only in `memory/memorypg`, `run/runpg`, and `cmd/arandud`; `tiktoken-go` lives only in `prompt/tiktoken`.

## Dependency Graph

```text
cmd/arandu, cmd/arandud
        │
     httpapi/ (net/http Runtime API, /artifacts, /audit, AG-UI SSE, actions, fork)
        │
      flow/ (Graph[S], RunLLMNode, Generate[Out], ephemeral Baton, HITL, TokenVault)
     /   |    \     \
  llm/  tool/  prompt/ guard/    run/      memory/    pack/
                                  |          |
                                runpg/    memorypg/  (pgx/v5 leaves)
        \   |     |     /        /          /
         package arandu (root, stdlib-only)
```
