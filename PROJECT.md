# Project Topology: Arandu

## 1. System Metadata & Stack
- **Domain:** High-assurance Go runtime for auditable, artifact-producing AI agents in regulated domains (Law, Medicine, Finance) — deterministic hybrid graph orchestration (`flow/`), context engineering (`prompt/`), epistemic proof-carrying memory (`memory/`), durable cloud workers & versioned artifacts (`run/`), policy/IFC/PII/citation guards (`guard/`), typed tools & MCP (`tool/`), and SSE/audit Runtime API (`httpapi/`).
- **Core Languages & Runtimes:** Go 1.25+ (single module `github.com/aleconstancio/arandu`, `CGO_ENABLED=0`); YAML (Domain Packs).
- **Primary Dependencies:** stdlib-only root (`package arandu`); direct prod deps strictly limited to `gopkg.in/yaml.v3`, leaf-isolated `jackc/pgx/v5` (`memorypg`, `runpg`, `cmd/arandud`), and leaf-isolated `pkoukk/tiktoken-go` (`prompt/tiktoken`).
- **Runtime Topology:** Embeddable Go library (`github.com/aleconstancio/arandu/...`), CLI (`cmd/arandu`), and optional reference daemon (`cmd/arandud`).

## 2. Deterministic Verification Gateways
- **Test Runner:** `CGO_ENABLED=0 go test -count=1 ./...` (includes `boundary` AST architecture & naming laws + offline VCR replay).
- **Lint/Static Analysis:** `CGO_ENABLED=0 golangci-lint run ./...` (19 linters including `revive:exported`, `gosec`, `errorlint`, `govet`) + `go vet ./...`.
- **Build:** `CGO_ENABLED=0 go build ./...`.
- **Definition of Done:** `just verify` (`just verify-core`: format check → lint → vet → test → build).

## 3. Structural Map (Entry Points & Boundaries)
- `.` (`package arandu`): stdlib-only root contracts (`Scope`, `TrustLevel`, `Privilege`, `ArtifactRef`, `Message`, `Event`, `StatePatch`, `UISurface`, `Usage`, consumer interfaces, sentinel errors).
- `llm/` + `llm/{openai,anthropic,gemini,vcr}`: model registry, tier/cost router, fallback, multimodal HTTP/SSE/VCR adapters.
- `tool/` + `tool/mcp`: generic `tool.New[In, Out]` (stdlib reflection JSON Schema), streaming `Runner` (`PIICodec`, JSON arg repair), `SpillMiddleware`, MCP adapter/registry.
- `guard/`: `IFCGate`, `PolicyGate`, `Chain`, `Anonymizer` (LGPD PII + CPF/CNPJ), `AESGCMTokenVault`, `CitationVerifier`, `AuditObserver` (OTel GenAI), `GroundingValidator`, A2UI closed `Catalog`.
- `prompt/` + `prompt/tiktoken`: retrieval, dedup, budgeting, compaction, nonce-fenced Control-vs-Data rendering, `Blueprint` YAML.
- `memory/` + `memory/memorypg`: epistemic Tier 0 (`EvidenceRef`) / Tier 1 (`Claim` + `AsOf`) kernel, Quarantine ETL, Taint IFC (zero `net/http` in `memory/`).
- `run/` + `run/runpg`: durable runs, `Worker` pool + lease heartbeat/reaper, versioned `Artifact` ledger, `AddUsage`, checkpoints, `Fork` (time-travel), non-blocking `Approval`, `PatchState` CAS.
- `pack/`: declarative YAML Domain Packs + `PolicySpec`.
- `httpapi/`: stdlib `net/http` Runtime API + `/artifacts` + SSE (`id:` + `seq`) + `/audit` dossier (`VerifyAuditBundle`) + `ScopeResolver` (zero SaaS auth/DB ownership).
- `migrations/`: `000001_runtime` + `000002_epistemic_memory` (fail-closed PostgreSQL `FORCE ROW LEVEL SECURITY`).
- `cmd/arandu`, `cmd/arandud`: CLI and thin reference daemon.
- `boundary/`: mechanical enforcement of all architecture, dependency allowlist, and naming laws.
- `internal/{httpx,id,jsonx,retry,sqlutil}`: private plumbing, never exported.

## 4. Non-Negotiable Invariants & Negative Space
1. Root `package arandu` imports Go stdlib only; max dependency depth ≤ 2.
2. Global package-name uniqueness, zero stdlib shadowing, `dir == package name`, zero exported stutter.
3. Strict external dependency allowlist in `boundary/`; heavy deps isolated in leaves (`pgx/v5` in `*pg` + `cmd/arandud`; `tiktoken-go` in `prompt/tiktoken`); zero `net/http` or `llm/` in `memory/`.
4. Control-vs-Data separation: untrusted data never merges into `RoleSystem`; tainted sessions gate `PrivilegePrivileged` tools; external MCP results carry `TrustUntrustedExternal`.
5. VCR/fakes only in tests — zero real LLM calls in CI.
6. Secrets never committed; only `.env.example` templates.
