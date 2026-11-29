# Arandu

> **High-assurance Go runtime for auditable, artifact-producing AI agents in regulated domains.**

[![CI](https://github.com/aleconstancio/arandu/actions/workflows/ci.yml/badge.svg)](https://github.com/aleconstancio/arandu/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/aleconstancio/arandu.svg)](https://pkg.go.dev/github.com/aleconstancio/arandu)
[![Go 1.25+](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Arandu is a pure-Go (`CGO_ENABLED=0`) runtime built for **real-world, high-stakes tasks** (Law, Medicine, Finance) running on **multi-tenant cloud platforms**. Unlike general-purpose orchestration wrappers or chatbot toolkits, Arandu encodes data provenance, tenant isolation, PII sealing, primary-source citation checks, and versioned deliverables directly into its **stdlib-only root contracts** and **PostgreSQL `FORCE ROW LEVEL SECURITY` schemas**.

## Try It in 10 Seconds (Zero API Keys)

```bash
go run ./cmd/arandu demo
```

The demo runs an end-to-end regulated workflow locally:
1. Commits an untrusted external email (`TrustUntrustedExternal`) into epistemic memory with SHA-256 + verbatim byte-span proof.
2. Masks CPF/PII via `guard.LGPDProfile()` while preserving `[clm-...]` citation anchors (and supports AES-256-GCM sealing via `guard.AESGCMTokenVault`).
3. Detects tainted session state and suspends a `PrivilegePrivileged` tool call via `guard.IFCGate` (`StatusBlocked` + non-blocking HITL).
4. Resumes after human approval, re-hydrates PII for the authorized tenant, and records a durable audit log.

## Design Thesis: Regulated Execution Over Chatbot Callbacks

General-purpose agent frameworks treat compliance, taint tracking, and tenancy as optional runtime callbacks. Callbacks fail open when forgotten and cannot enforce provenance across distributed workers or multi-turn human approvals.

Arandu encodes these guarantees directly into its **root types and storage schemas**:

- **Stdlib-only root (`package arandu`):** `Scope` (tenant/space/agent/actor), `TrustLevel` (`MinTrust` monotonic lattice), `Privilege`, `ArtifactRef`, `Event`, `StatePatch`, `UISurface`, and small consumer interfaces with zero external dependencies.
- **Versioned Artifacts (`run/` + `runpg/` + `httpapi/`):** Deliverables (briefs, clinical notes, compliance memos) are stored in a tenant-isolated `run_artifacts` ledger with SHA-256 integrity, version increments, `TrustLevel`, `ArtifactStatus` (`draft`, `reviewed`, `approved`, `rejected`, `superseded`), and `SourceIDs` provenance — never bloated inline in checkpoint JSON.
- **Cloud-Scale Durable Workers (`run.Worker`):** Stateless horizontally scalable worker pool with durable Postgres `Leases`, automatic heartbeats, expired-lease reaping (`ReapTenant`), per-run `AddUsage` micro-cent billing, and clean `StatusBlocked` suspension on `ErrApprovalRequired`.
- **Control-vs-Data IFC (`guard/` + `tool/`):** Untrusted tool/MCP results (`TrustUntrustedExternal`) cannot launder themselves into system instructions or invoke `PrivilegePrivileged` tools without explicit human approval (`IFCGate`).
- **Proof-Carrying Bi-Temporal Memory (`memory/` + `memorypg/`):** Tier 0 `EvidenceRef` (SHA-256) → Tier 1 `Claim` (verbatim byte-span + `AsOf` bi-temporal recall) behind `QuarantineGate` and `CitationVerifier`.
- **Symmetric PII & Distributed `TokenVault` (`guard/` + `flow/`):** Masks PII (CPF, CNPJ, email, phone, address) on egress to LLMs and unmasks only authorized non-privileged tool inputs and final tenant outputs; `AESGCMTokenVault` seals `TokenMap`s with `tenant_id:run_id` AAD for safe cross-pod HITL resumption.
- **Cryptographic Audit Dossier (`httpapi/`):** `GET /v1/runs/{id}/audit` exports a self-contained `AuditBundle` (run state, checkpoints, ordered events, HITL approvals, versioned artifacts, cited claims, and deterministic `BundleSHA256` verified by `httpapi.VerifyAuditBundle`).
- **Minimal footprint:** `tool/` uses stdlib reflection for JSON Schema; `go.mod` has only **3 direct production dependencies** (`yaml.v3`, leaf-isolated `pgx/v5`, and leaf-isolated `tiktoken-go`).

## Quick Start

```bash
go get github.com/aleconstancio/arandu
```

```go
package main

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/flow"
	"github.com/aleconstancio/arandu/guard"
	"github.com/aleconstancio/arandu/prompt"
)

type echoModel struct{}

func (echoModel) Complete(_ context.Context, req arandu.CompletionRequest) (arandu.Completion, error) {
	last := req.Messages[len(req.Messages)-1].Content
	return arandu.Completion{Text: "echo: " + last}, nil
}

func main() {
	eng := prompt.NewEngine(
		prompt.WithSystemPrompt("Be concise."),
		prompt.WithAnonymizer(guard.NewAnonymizer(guard.LGPDProfile())),
	)
	g := flow.StandardPipeline(eng, nil, flow.LLMNodeConfig{Model: echoModel{}})
	res, err := g.Execute(context.Background(), arandu.Scope{TenantID: "demo"}, flow.PipelineState{
		Input: "hello",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(res.State.Output.Text)
}
```

Examples:

```bash
go run ./examples/agent-stream
go run ./examples/durable-graph
go run ./examples/full-agent
```

## Package Map

| Package | Responsibility |
|---|---|
| `arandu` (root) | Stdlib-only contracts, `Scope`, `TrustLevel`, `ArtifactRef`, `Event`, `StatePatch`, `UISurface`, interfaces |
| `flow/` | `Graph[S]`, `RunLLMNode` repair loop, `Generate[Out]`, stateful HITL resume, ephemeral `Baton` subagents, `StandardPipeline` |
| `guard/` | `IFCGate`, `PolicyGate`, `Chain`, `CitationVerifier`, `AESGCMTokenVault`, `AuditObserver` (OTel GenAI), `Catalog` (A2UI), `Anonymizer` (LGPD) |
| `tool/` + `tool/mcp/` | Generic typed tools (`tool.New[In, Out]`, `SchemaFor[T]`), streaming `Runner` with `PIICodec` & JSON repair, `SpillMiddleware`, MCP adapter |
| `llm/` + `llm/{openai,anthropic,gemini,vcr}` | Multimodal `StreamModel` clients (OpenAI/OpenRouter/Kronk/Ollama, Anthropic, Gemini), `Router`, VCR cassettes |
| `prompt/` + `prompt/tiktoken/` | Budgeted `Engine`, nonce-fenced data delimiters, `EpistemicRetriever` (`AsOf` Tier 1 claims), optional `tiktoken` |
| `memory/` + `memory/memorypg/` | Epistemic Tier 0/1 memory kernel + Postgres `FORCE RLS` store (zero `net/http`) |
| `run/` + `run/runpg/` | Durable runs, `Worker`, `Artifact` ledger, `AddUsage`, checkpoints, time-travel `Fork`, HITL approvals, `PatchState` CAS |
| `pack/` | Declarative YAML Domain Packs + `PolicySpec` (`BuildGate`, `BuildAnonymizer`, `BuildVerifiers`) |
| `httpapi/` | Stdlib `net/http` `/v1` Runtime API + `/artifacts` + SSE (`?follow=true`) + `/audit` dossier (`VerifyAuditBundle`) |
| `cmd/arandu` & `cmd/arandud` | Demo/Pack CLI and reference Runtime API daemon |

## Documentation & Verification

- [Project Topology & Invariants](PROJECT.md) · [Architecture ADR](docs/adr/0001-architecture.md)
- [Runtime HTTP/SSE API](docs/specs/runtime-api.md) · [Epistemic Memory](docs/specs/memory.md) · [MCP Integration](docs/specs/mcp.md) · [Testing](docs/specs/testing.md)
- [Contributing](CONTRIBUTING.md) · [Security Policy](SECURITY.md)

```bash
just verify
```

Runs `gofmt -l .`, `CGO_ENABLED=0 golangci-lint run ./...`, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test -count=1 ./...`, and `CGO_ENABLED=0 go build ./...`.

## License

[MIT](LICENSE) © Ale Constancio
