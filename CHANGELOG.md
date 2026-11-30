# Changelog

All notable changes to Probat will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Durable Postgres Ledger & Engine Store (`migrations/000003_decision_ledger`, `ledger/ledgerpg`, `engine/enginepg`)**: Append-only hash-chained `work_ledger` with immutability trigger and `FORCE ROW LEVEL SECURITY` across `work_ledger`, `probat_works`, `probat_evidences`, `probat_claims`, `probat_artifacts`, `probat_subject_keys`, `probat_proposals`, and `probat_decisions`.
- **Complete Sidecar HTTP & MCP Surface (`httpapi/`, `mcp/`, `cmd/probat`, `cmd/probatd`)**: Added `Work` CRUD, `GET /v1/decisions` pending review queue, `POST /v1/decisions/{id}/outcome`, `POST /v1/works/{id}/evidence/{evidence_id}/revoke`, `POST /v1/artifacts/{id}/unseal`, `DELETE /v1/subjects/{id}`, `GET /v1/works/{id}/ledger`, `PROBAT_PACK_DIR` compliance pack loading, `PROBAT_VAULT_MASTER_KEY_HEX` envelope encryption for `KeyringVault`, and `PROBAT_URL` remote MCP proxy mode.
- **Widened Kernel Contracts (`decision.go`, `interfaces.go`)**: Added `Work`, lightweight span-anchored `Claim`, `Alternative`, `Proposal` fields (`ClaimIDs`, `Alternatives`, `Assumptions`, `Dissent`), `AuthorityResolver`, and `PolicyEngine`.
- **Persistent Signing in `probatd`**: `PROBAT_SIGNING_KEY_HEX` is required when `DATABASE_URL` is configured, wiring `ledgerpg` and `enginepg`.

### Fixed

- **MCP `probat.approve` Scope Binding**: Removed caller-supplied `actor_id` override in `mcp.Server` so approvals are strictly bound to the authenticated MCP session scope.
- **Explicit Trust Anchor in `ledger.VerifyBundle`**: `VerifyBundle(bundle, pub)` now fails closed with `probat.ErrUnsigned` when `pub` is absent; added `VerifyBundleWithEmbeddedKey` and `VerifyChainOnly` for explicit modes.
- **Widened `ChallengeHash` & Delegation Separation**: `ComputeChallengeHash` binds `ArtifactVersion`, `ClaimIDs`, resolved `Authorities`, and `Unknowns`; `Approve` enforces separation across `ActorID`, `DelegatedBy`, and `MandateID`.

### Changed

- **Rebrand & Architecture Pivot (`github.com/aleconstancio/probat`)**: Re-centered the module from an agent framework (`arandu`) into a pluggable, pure-Go (`CGO_ENABLED=0`) verifiable artifact, anti-TOCTOU human confirmation, PII crypto-shredding, and Ed25519/JCS signed audit substrate.
- **Removed commodity agent stack**: Removed `flow/`, `llm/`, `prompt/` (and `tiktoken-go`), `tool/`, `contracts/ag-ui.md`, and `guard/catalog.go`.
- **Added `jcs/` (RFC 8785)**, **`ledger/` (Ed25519 hash-chained ledger + offline `VerifyBundle`)**, **`engine/` (`RegisterEvidence`, `CommitArtifact`, `Propose`, `Approve`, `WrapTool`, `ExportBundle`)**, **`mcp/` (stdio JSON-RPC 2.0 server)**, and **`guard.KeyringVault` (LGPD/GDPR crypto-shredding)**.
- **Refactored `pack/`**: Removed `prompt.Blueprint` and `ToolDefinition` coupling; added `pack/reference/legal-br`.
- **Updated CLIs (`cmd/probat`, `cmd/probatd`)**: Added `probat verify` and `probat mcp` alongside `probat demo` and `probat pack`.
