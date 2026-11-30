# Changelog

All notable changes to Probat will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- **Rebrand & Architecture Pivot (`github.com/aleconstancio/probat`)**: Re-centered the module from an agent framework (`arandu`) into a pluggable, pure-Go (`CGO_ENABLED=0`) verifiable artifact, anti-TOCTOU human confirmation, PII crypto-shredding, and Ed25519/JCS signed audit substrate.
- **Removed commodity agent stack**: Removed `flow/`, `llm/`, `prompt/` (and `tiktoken-go`), `tool/`, `contracts/ag-ui.md`, and `guard/catalog.go`.
- **Added `jcs/` (RFC 8785)**, **`ledger/` (Ed25519 hash-chained ledger + offline `VerifyBundle`)**, **`engine/` (`RegisterEvidence`, `CommitArtifact`, `Propose`, `Approve`, `WrapTool`, `ExportBundle`)**, **`mcp/` (stdio JSON-RPC 2.0 server)**, and **`guard.KeyringVault` (LGPD/GDPR crypto-shredding)**.
- **Refactored `pack/`**: Removed `prompt.Blueprint` and `ToolDefinition` coupling; added `pack/reference/legal-br`.
- **Updated CLIs (`cmd/probat`, `cmd/probatd`)**: Added `probat verify` and `probat mcp` alongside `probat demo` and `probat pack`.
