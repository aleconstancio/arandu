# Memory System

> **Partially current.** The `memory/` code exists, but this spec predates the Probat rebrand and
> the root `Evidence`/`Claim` seam is not yet unified with it. Prefer [`PROJECT.md`](../../PROJECT.md)
> and [`docs/reassessment.md`](../reassessment.md).

> Proof-carrying epistemic memory kernel (`memory/`) and Postgres store (`memory/memorypg`). See [ADR-0001](../adr/0001-architecture.md).

## Epistemic Kernel

Separates **epistemic guarantee** from **execution lifecycle** across root `arandu` contracts and `memory/`:

1. **Tier 0 (`EvidenceRef`)**: Immutable primary artifacts identified by SHA-256 (`content_sha256`), `TrustLevel`, and `SourcePrecedence`.
2. **Tier 1 (`Claim`)**: Bi-temporal atomic propositions (`valid_from`, `valid_until`, `ingested_at`) carrying a verified `VerbatimSpan` (`ByteStart`, `ByteEnd`, `Quote`). Binding domain claims do not undergo access-based exponential decay.

## Quarantine ETL & Single-Writer Serialization

Every write enters through `QuarantineGate` (`memory/quarantine.go`):
1. **SHA-256 & Verbatim Span Check**: Rejects missing or fabricated quotes not literally present in Tier 0.
2. **Deterministic Canonicalization (Zero-LLM)**: `DeterministicCanonicalizer` normalizes dates, CPF/CNPJ, numbers, emails, and paths.
3. **Monotonic Taint IFC**: `claim.Trust = MinTrust(requested, evidence.Trust)` blocks memory laundering.
4. **Entailment & Contradiction**: Deterministic `HeuristicDecider` or caller-supplied `arandu.Decider` detects conflicts and escalates ties to bounded `HumanArbitrationItem` digests.
5. **Single-Writer Serialization**: `pg_advisory_xact_lock` (`memory/memorypg`) / striped slot mutex (`memory.InMemoryStore`) keyed by `(tenant_id, space_id, subject_canonical, predicate)`.
6. **Grounding & Provenance**: `prompt.EpistemicRetriever` emits `[clm-...]` anchors verified post-generation by `guard.CitationVerifier` / `guard.GroundingValidator`, while `arandu.Scope` flows end-to-end via `arandu.WithScope` (`context.Context`).

## Migrations & Outbox

- `migrations/000001_runtime.up.sql` — Durable runs (`JSONB`), forks, checkpoints, approvals, versioned `run_artifacts`, transactional outbox, and `FORCE ROW LEVEL SECURITY`.
- `migrations/000002_epistemic_memory.up.sql` — Postgres `FORCE ROW LEVEL SECURITY` (`USING` + `WITH CHECK` on `app.current_organization`), immutable evidence trigger, bi-temporal claims, and human review digest; embedded via `migrations.FS` and applied idempotently by `memorypg.PostgresStore.EnsureSchema`.
