# Arandu Glossary

> Vocabulary of the Arandu agent runtime (`github.com/aleconstancio/arandu`).

| Term | Definition |
|---|---|
| **Root Contract (`arandu`)** | Stdlib-only root package defining `Scope`, `TrustLevel`, `Privilege`, `ArtifactRef`, `Message`, `Event`, `StatePatch`, `UISurface`, `Usage`, and consumer interfaces. |
| **Artifact (`arandu.ArtifactRef` / `run.Artifact`)** | Versioned, SHA-256-verified deliverable or input document stored in a run's ledger with `TrustLevel`, `ArtifactStatus`, and `SourceIDs` provenance. |
| **Graph (`flow.Graph`)** | Deterministic Go control-flow state machine executing bounded probabilistic nodes (`RunLLMNode`), durable per-step checkpoints, and non-blocking HITL suspension. |
| **Verifier** | Deterministic post-generation validator (`arandu.Verifier`, e.g. `guard.CitationVerifier`, `guard.GroundingValidator`, `guard.CatalogVerifier`) driving neuro-symbolic repair loops. |
| **IFC (`guard.IFCGate`)** | Control-vs-Data Information-Flow Control: monotonic `TrustLevel` lattice preventing untrusted external data from invoking privileged tools without human authorization. |
| **TokenVault (`guard.TokenVault`)** | Encrypted seal/unseal seam (`guard.AESGCMTokenVault`) binding reversible PII `TokenMap`s to `tenant_id:run_id` AAD for safe cross-pod HITL resumption. |
| **Spill (`tool.SpillStore`)** | Virtual-memory offload persisting oversized tool outputs as Tier 0 `EvidenceRef` pointers. |
| **Epistemic Memory (`memory`)** | Proof-carrying, bi-temporal, tenant-isolated memory kernel (`EvidenceRef` Tier 0 → `Claim` Tier 1) with `QuarantineGate` and human review digests. |
| **Durable Run & Worker (`run`)** | Idempotent execution ledger with `run.Worker` leases/heartbeats, versioned `Artifact`s, `AddUsage`, checkpoints, `Fork` (time-travel), `Approval` (non-blocking HITL), and `PatchState` (RFC 6902 CAS). |
| **A2UI Catalog (`guard.Catalog`)** | Closed component allowlist validating declarative `arandu.UISurface` payloads against props schemas, depth bounds, and XSS schemes. |
| **Domain Pack (`pack`)** | Declarative YAML bundle of `PolicySpec`, tools, and prompt blueprints. |
| **Edge API (`httpapi`)** | Stdlib `net/http` Runtime API (`/v1/runs`, `/artifacts`, `/audit`, SSE `id:` + `seq` replay, and `/actions`). |
