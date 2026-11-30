# Probat

> **Pure-Go (`CGO_ENABLED=0`) verifiable artifact, anti-TOCTOU human confirmation, and signed audit substrate for regulated AI workflows.**

[![CI](https://github.com/aleconstancio/probat/actions/workflows/ci.yml/badge.svg)](https://github.com/aleconstancio/probat/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/aleconstancio/probat.svg)](https://pkg.go.dev/github.com/aleconstancio/probat)
[![Go 1.25+](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Probat is **not** an agent framework. Bring any deliberation stack (`eino`, `adk-go`, `LangGraph`, `Claude Code`, or plain Go) and plug Probat at the commit boundary: **evidence provenance, deliverable verification, PII crypto-shredding, human sign-off, and an offline-verifiable Ed25519/JCS audit ledger**.

## Try It in 10 Seconds (Zero API Keys)

```bash
go run ./cmd/probat demo
```

The demo runs an end-to-end regulated legal workflow locally:
1. Registers untrusted external evidence (`TrustUntrustedExternal`) anchored by SHA-256.
2. Verifies citations (`CitationVerifier`), masks & seals LGPD PII under a subject key (`KeyringVault`), and versions a deliverable `ArtifactRef`.
3. Adjudicates a privileged action via `IFCGate` (`escalated`), blocking self-approval (`ErrSelfApproval`).
4. Confirms via a second actor bound to the exact `ChallengeHash` (anti-TOCTOU), exports an **RFC 8785 JCS + Ed25519** `AuditBundle`, verifies it offline, and crypto-shreds the subject key while keeping the ledger chain intact.

## Why Probat Exists

Agent frameworks compete on prompts, tool loops, and model routing. Regulated production systems fail on the **commit boundary**:

- **Stdlib-only kernel (`package probat` + `jcs/` + `ledger/`):** `Scope` (with delegation), `TrustLevel` (`MinTrust`), `Authority` (effective windows + `Treatment`), `Evidence`, `ArtifactRef`, `Proposal`, `Decision`, `Outcome`, and `LedgerEntry`.
- **Anti-TOCTOU & Separation of Duties (`engine/`):** Approvals bind to `ChallengeHash = JCS(ArtifactSHA256 + CanonicalArgs + EvidenceHashes + PolicyDigest)`. Revoking cited evidence or mutating payloads invalidates pending approvals (`ErrStaleApproval`); proposers cannot approve their own proposals (`ErrSelfApproval`).
- **LGPD/GDPR Crypto-Shredding (`guard.KeyringVault`):** PII is masked before model egress and sealed per `(tenant_id, subject_id)`. Shredding a subject's key honors erasure requests without breaking the immutable hash-chained ledger.
- **Offline Cryptographic Verification (`probat verify`):** `ledger.VerifyBundle` and `probat verify bundle.json` verify hash-chain linkage and Ed25519 signatures 100% offline with zero database access.
- **Multi-Tenant PostgreSQL `FORCE ROW LEVEL SECURITY` (`migrations/` + `*pg`):** Fail-closed tenant isolation via `current_org_id()`, durable runs, leases, and versioned artifacts.
- **Zero-Lock-In Integration:** Embed as a Go library (`engine.WrapTool`, `CommitArtifact`, `Propose`, `Approve`), run as a stdio MCP server (`probat mcp`), or deploy as an HTTP/SSE daemon (`cmd/probatd`).

## Quick Start (Embed in Any Go App)

```bash
go get github.com/aleconstancio/probat
```

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
	"github.com/aleconstancio/probat/ledger"
)

func main() {
	ctx := context.Background()
	eng, _ := engine.New()
	agent := probat.Scope{TenantID: "acme", ActorID: "eino-agent"}
	human := probat.Scope{TenantID: "acme", ActorID: "reviewer-1"}

	ev, _ := eng.RegisterEvidence(ctx, probat.Evidence{
		Scope:      agent,
		SourceURI:  "statute://lgpd/art7",
		RawContent: "Processing requires legal basis.",
		Trust:      probat.TrustUntrustedExternal,
	})

	fileDoc := engine.WrapTool(eng, "file_notice", probat.PrivilegePrivileged, func(_ context.Context, doc string) (string, error) {
		return "filed:" + doc, nil
	})

	_, dec, err := fileDoc(ctx, agent, "work-1", []string{ev.ID}, "notice.pdf")
	if errors.Is(err, probat.ErrApprovalRequired) {
		fmt.Printf("escalated: decision=%s\n", dec.ID)
	}

	_, _ = eng.Approve(ctx, human, engine.ApprovalInput{
		DecisionID:            dec.ID,
		Approved:              true,
		ExpectedChallengeHash: dec.ChallengeHash,
	})
	bundle, _ := eng.ExportBundle(ctx, human, "work-1")
	_ = ledger.VerifyBundle(bundle, nil)
}
```

## Package Map

| Package | Responsibility |
|---|---|
| `probat` (root) | Stdlib-only contracts: `Scope`, `TrustLevel`, `Privilege`, `ArtifactRef`, `Authority`, `Evidence`, `Proposal`, `Decision`, `Outcome`, `LedgerEntry` |
| `jcs/` | Stdlib-only RFC 8785 JSON Canonicalization Scheme + `SHA256` |
| `ledger/` | Stdlib-only Ed25519 signer, hash-chained `MemoryStore`, `ComputeChallengeHash`, offline `VerifyBundle` |
| `guard/` | `IFCGate`, `PolicyGate`, `Chain`, `CitationVerifier`, `GroundingValidator`, `Anonymizer` (LGPD), `AESGCMTokenVault`, `KeyringVault` (crypto-shredding) |
| `engine/` | Pluggable 3-point Go API: `RegisterEvidence`, `CommitArtifact`, `Propose`, `Approve`, `RecordOutcome`, `ExportBundle`, `WrapTool` |
| `mcp/` | Stdlib-only JSON-RPC 2.0 MCP server (`probat.propose`, `probat.approve`, `probat.commit_artifact`, `probat.export_bundle`) |
| `httpapi/` | Stdlib `net/http` `/v1` API (`/v1/works/...`, `/v1/decisions/...`, `/v1/runs/...`, SSE, `/audit`) |
| `run/` + `run/runpg/` | Durable runs, `Worker` leases, versioned `Artifact` ledger, checkpoints, time-travel `Fork`, HITL approvals |
| `memory/` + `memory/memorypg/` | Optional bi-temporal Tier 0/1 epistemic store (`EvidenceRef`, `Claim`, `AsOf`, `QuarantineGate`) |
| `pack/` | Declarative YAML Compliance Packs (`PolicySpec`, `reference/legal-br`) |
| `cmd/probat` & `cmd/probatd` | CLI (`demo`, `verify`, `mcp`, `pack`) and reference HTTP/Postgres daemon |

## Verification

```bash
just verify
```

Runs `gofmt -l .`, `CGO_ENABLED=0 golangci-lint run ./...`, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test -count=1 ./...`, and `CGO_ENABLED=0 go build ./...`.

## License

[MIT](LICENSE) © Ale Constancio
