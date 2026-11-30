# Probat — First-Principles Reassessment

- **Status:** living
- **Date:** 2026-11-30
- **Audience:** maintainers, design partners, agents contributing to this repo
- **Normative companions:** [`PROJECT.md`](../PROJECT.md), [ADR 0001](adr/0001-architecture.md), [ADR 0002](adr/0002-accountable-decision-runtime.md)

## 0. TL;DR

The rebrand (`d86d663`) is a good **deletion** and an incomplete **construction**. It correctly
removed the commodity agent stack and made the commit boundary the product. It then swapped one
identity error for another: **"agent framework" → "artifact + audit substrate."** That is the
compliance bottom half of an accountable decision runtime, not the whole product.

The honest category remains the one in ADR 0002: **accountable decision runtime for professional
work** — evidence-bound, authority-aware, abstention-first, outcome-linked. The kernel does not
*contain* wisdom. It enforces the *form* of discernment and makes it accountable. Domain packs
supply the *content*. Any deliberation stack supplies the *candidate*.

No open, embeddable, framework-agnostic layer provides this combination today. The closest
analogues are closed (Palantir AIP) or vertical products (Harvey, EvenUp, Avalara, clinical CDS).
The whitespace is real; the demand is unproven.

Current code is a **Plane 2 sketch**: the contracts and the signed ledger exist, but the ledger and
decisions are in memory, `Proposal` cannot carry claims or uncertainty, authority is caller-asserted,
and the ports that make it a runtime (`AuthorityResolver`, `PolicyEngine`, `Executor`, `Notifier`,
replay) are missing.

## 1. What the rebrand changed

The rebrand removed `flow/`, `llm/`, `prompt/` (and `tiktoken-go`), `tool/`, `contracts/ag-ui.md`,
and `guard/catalog.go`. It added `jcs/`, `ledger/`, `engine/`, `mcp/`, and `guard.KeyringVault`.

### Agree, and keep

- Deleting the agent stack. It was commodity and forced the repo to compete with
  LangGraph, tRPC-Agent-Go, ADK, and eino on their terms.
- Framework-agnostic integration at the commit boundary via Go, HTTP/JSON, and MCP.
- Signed, hash-chained `LedgerEntry` with offline `VerifyBundle`. This fixes the old unsigned
  `AuditBundle` defect.
- `ChallengeHash` anti-TOCTOU approval binding and `ErrSelfApproval`.
- Per-subject `KeyringVault` crypto-shredding. The old snapshot-keyed vault defect is gone.
- Stdlib-only root and leaf-isolated heavy dependencies. The supply-chain story is real.

### Disagree, and correct

- **The category was renamed down to its verification features.** "Verifiable artifact, PII
  crypto-shredding, signed audit" is a compliance feature set, not a decision system. Authority,
  abstention, conflict, alternatives, and outcome learning disappeared from the identity.
- **ADR 0002 was declared "accepted (refined and implemented)".** Most of the kernel it specifies
  does not exist. The status is corrected to *proposed, partially implemented*.
- **The substrate is not durable.** `probatd` always constructs `engine.New()` (in-memory) even
  when `DATABASE_URL` is set (`cmd/probatd/main.go:52`). Restart loses evidence, decisions, the
  ledger, and the ephemeral Ed25519 key. That contradicts "audit is the source of truth."
- **The docs were left half-migrated.** `docs/specs/*`, `docs/index.md`, and ADR 0001 still describe
  the former `arandu` layout and removed packages.

## 2. Where discernment actually lives

Discernment for law, medicine, and tax decomposes into three different things. Conflating them is
why the framing keeps wobbling:

1. **Domain authority model** — what counts, in which jurisdiction, at which date, with what
   treatment (binding, persuasive, overruled, superseded), and how conflicts resolve. This is *not*
   generic. It belongs in a **domain pack**.
2. **Epistemic form** — every proposition is a claim anchored to a verbatim evidence span; every
   claim has a trust level, an authority, a validity window, and an explicit unknown/conflict
   status. This *is* generic and belongs in the **kernel**.
3. **Calibrated restraint** — when to abstain, when to escalate, when to reject, and what counts as
   dissent. Thresholds and policies are domain-specific (pack); enforcement and recording are
   generic (kernel).

Therefore:

> **The kernel enforces the *form* of discernment. The packs supply the *content*. The
> deliberation plane supplies the *candidate*. The ledger makes all three accountable.**

A generic `Wisdom` abstraction would be a lie. A generic *accountability* abstraction is real, and
it is the unoccupied layer.

## 3. Does any framework already provide this?

No open, embeddable, framework-agnostic layer provides the full combination. The landscape splits:

| Layer | Examples | What it does | What it lacks |
|---|---|---|---|
| Deliberation | LangGraph, CrewAI, AutoGen, eino, ADK, tRPC-Agent-Go, Mastra | Plan, tools, memory, multi-agent | No authority model, no decision record, no abstention semantics |
| Guardrails / observability | NeMo Guardrails, Guardrails AI, LangSmith, Langfuse, Arize | Filter, trace, evaluate | No adjudication, no signed decision ledger |
| HITL / workflow | Temporal, Inngest, HumanLayer, LangGraph interrupts | Pause/resume, approvals | Approvals not bound to evidence/authority; no verifiable record |
| Policy | OPA/Rego, Cedar | Deterministic policy | No evidence/claim/authority/ledger semantics |
| Supply-chain proof | Sigstore, in-toto, SLSA | Provenance of artifacts | Not professional judgment |
| Vertical products | Harvey, EvenUp, Hebbia, Abridge, Avalara, Vertex | Domain workflow + review | Closed, product-shaped, not a substrate |
| Closest analogue | Palantir AIP | Ontology + lineage + HITL + audit | Closed, heavy, enterprise-only |

The specific combination — **open, lib/service/MCP, evidence- and authority-bound proposals,
deterministic adjudication, calibrated escalation, signed replayable ledger, outcome loop** — is
unoccupied. That is the whitespace. It is also unproven demand: "no one built it" can mean
opportunity or market absence. That tension is the real risk, not the architecture.

## 4. The elegant architecture

One seam, two planes, three surfaces, nine nouns, one ledger.

```text
        any deliberation plane (LangGraph, ADK, eino, Claude Code, plain Go)
                              │  Proposal { claims, unknowns, alternatives, confidence }
                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│  ACCOUNTABILITY KERNEL (deterministic, no LLM, no domain semantics) │
│                                                                     │
│  Work ─ Evidence ─ Claim ─ Authority ─ Policy ─ Proposal            │
│                              │                                      │
│                              ▼                                      │
│  adjudicate → approve | reject | escalate | abstain                 │
│                              │                                      │
│                              ▼                                      │
│  Decision → Executor → Outcome → LedgerEntry (signed hash chain)    │
└─────────────────────────────────────────────────────────────────────┘
                              ▲
        domain packs: authority hierarchy, policies, claim schema,
        escalation thresholds, retrieval contract, eval fixtures
```

### The seam

`Proposal` is the only contract between the planes. The dependency rule is absolute:

> **The accountability plane never imports the deliberation plane. Agents are clients, not
> citizens.**

### Nine nouns

| Noun | Meaning |
|---|---|
| **Work** | The professional object: matter, case, return. Scope, roles, tasks, status. |
| **Evidence** | Immutable primary artifact: URI, SHA-256, issuer, captured_at, trust. |
| **Claim** | Proposition anchored to evidence by a verbatim span; authority, validity, status. |
| **Authority** | Domain standing: issuer, jurisdiction, level, treatment, effective dates, precedence. |
| **Policy** | Deterministic constraint or requirement evaluated against a proposal. |
| **Proposal** | The agent's request to act: cited claims, alternatives, unknowns, confidence. |
| **Decision** | Adjudicated outcome: approved, rejected, escalated, abstained, executed. |
| **Outcome** | What happened after execution; links the decision to observed result or reversal. |
| **LedgerEntry** | Immutable, hash-chained, signed record of every transition. |

### Ports, not hardcoding

`Store`, `AuthorityResolver`, `PolicyEngine`, `Executor`, `Signer`, `Clock`, `IDGen`, `Notifier`.

### The ledger is the product

`Decision` and `Work` are projections of the ledger, not independently mutable rows. Every
transition appends a signed entry. Replay reconstructs state and detects divergence. An audit
export is a signed checkpoint of the chain head, not a hash recomputed over mutable tables.

This is the one place where event sourcing is not over-engineering: accountability *is* the domain.

### Three deployment modes, one model

1. **Embedded Go** — kernel plus Postgres adapters for Go services.
2. **HTTP/JSON + SSE** — the primary contract for Python/TypeScript legal, clinical, and tax stacks.
3. **MCP server** — the lowest-friction path for agent frameworks.

Thin adapters, never core: a LangGraph node that calls `propose`, a tRPC-Agent-Go tool that wraps
the MCP server, an ADK tool, a generated SDK. The runtime never imports an agent framework; agent
frameworks import the runtime.

### Domain packs

A pack is the domain's authority and policy implementation plus claim schema, escalation
thresholds, retrieval contract, prompts, tools, and evals. It is reviewable, versioned domain
knowledge — not a prompt bundle.

## 5. Implementation status (2026-11-30)

### What exists

| Area | State | Where |
|---|---|---|
| Root contracts: `Scope`, `TrustLevel`, `Authority`, `Evidence`, `Proposal`, `Decision`, `Outcome`, `LedgerEntry` | Exists; `Proposal` is thin | `decision.go`, `scope.go`, `trust.go` |
| RFC 8785 JCS + SHA-256 | Exists | `jcs/` |
| Ed25519 signer, hash chain, `ChallengeHash`, offline `VerifyBundle` | Exists | `ledger/` |
| `CommitArtifact`: citation verifier, LGPD masking, keyring vault, versioned artifact | Exists | `engine/engine.go:213` |
| `Propose`: evidence validity, authority window, gate, ledger entry | Partial | `engine/engine.go:332` |
| `Approve`: self-approval rejection, anti-TOCTOU hash, revocation re-check | Exists | `engine/engine.go:479` |
| `RecordOutcome`, `ExportBundle` | Exists (in-memory) | `engine/engine.go:575`, `:606` |
| MCP stdio server with `probat.*` tools | Exists | `mcp/server.go` |
| HTTP `/v1` proposals, decisions, approvals, audit | Exists | `httpapi/` |
| Durable runs, leases, artifacts, HITL, FORCE RLS | Exists | `run/`, `run/runpg/`, `migrations/` |
| Epistemic memory (`EvidenceRef`, `Claim`, `AsOf`, quarantine) | Exists, disconnected | `memory/`, `memory/memorypg/` |
| `Work` noun | Missing | — |
| `Claim` in the root seam / `Proposal.ClaimIDs` | Missing | — |
| `AuthorityResolver`, `PolicyEngine`, `Executor`, `Notifier` | Missing | — |
| Durable decision + ledger store | Missing | — |
| Decision projections / replay | Missing | — |
| Authority-bearing domain pack | Stub only | `pack/reference/legal-br/` |

### Gap audit

#### P0 — the substrate does not yet exist as a substrate

1. **No durable ledger or decision store.** `ledger.Store` has only `MemoryStore`
   (`ledger/ledger.go:140-160`). `Engine` holds `evidences`, `artifacts`, `decisions`, and
   `proposals` in maps (`engine/engine.go:93-96`). `probatd` ignores `DATABASE_URL` for the engine
   (`cmd/probatd/main.go:52-72`). Add a `work_ledger` table with `FORCE RLS` (or a `ledgerpg`
   adapter), persist evidence/claims/decisions, and load a stable signer from configuration.
2. **`Proposal` cannot express discernment.** `decision.go:62-73` carries `EvidenceIDs` and
   `Unknowns` only. Add `ClaimIDs`, `Alternatives`, `Confidence`, `Assumptions`, and `Dissent`.
   Without them the kernel cannot detect conflict, compare alternatives, or apply abstention
   thresholds.
3. **Authority is caller-asserted, not resolved.** `Authority` is a field on `Evidence`
   (`decision.go:48`), and there is no `AuthorityResolver`. A caller can claim "binding." Add the
   port and record resolution provenance in the decision.
4. **The epistemic model is forked.** Root `probat.Evidence.Authority` coexists with
   `memory.EvidenceRef`/`Claim`, which still uses `SourcePrecedence uint16`
   (`memory/types.go:23`, `:68`) — the exact trust/authority collapse ADR 0002 rejects. The engine
   and the `memory` store are wired in parallel in `probatd` and never compose. Unify, or define a
   mandatory mapping at the seam.
5. **No `Work`, `PolicyEngine`, `Executor`, `Notifier`, projections, or replay.** Only a single
   `Gate` (`engine/engine.go:87`) and inline `WrapTool`. This is what separates "substrate" from
   "runtime."
6. **Docs contradict the code.** Rewrite or delete `docs/specs/*`, `docs/index.md`, and ADR 0001's
   Arandu identity. `PROJECT.md` is the only live brief today.

#### P1 — correctness and trust

7. **`ChallengeHash` binding is incomplete.** `ComputeChallengeHash(artSHA, args, evHashes,
   policyDigest)` (`ledger/ledger.go:78`) omits claim IDs, authority digests, unknowns, and artifact
   version. An agent can swap the claim set without invalidating the approval.
8. **Self-approval is actor equality only.** `Scope.DelegatedBy`/`MandateID` exist (`scope.go`) but
   `Approve` does not use them; a delegated actor can approve. Enforce separation over roles and
   mandates, not just IDs.
9. **`VerifyBundle` is easy to misread.** With no embedded key and `pub == nil`, it validates only
   the hash chain, not signatures (`ledger/ledger.go:263-331`). README says "verifies ... Ed25519
   signatures 100% offline." Require a trust anchor or label unsigned bundles honestly.
10. **The pack is a stub.** `pack/reference/legal-br/pack.yaml` is a short action policy; there is
    no authority hierarchy, citator treatment, or claim schema. No medicine or tax pack exists.
    Build one real pack end-to-end before generalizing.
11. **No replay.** Decision state is a mutable map. The ledger records kinds but cannot reconstruct
    decisions. Add `Replay(workID)` and use it in tests to prove projection equality.
12. **Surface lags the model.** No `GET /v1/works/{id}/ledger`, no pending-approvals or SSE review
    queue; MCP lacks `search_evidence`, `assert_claim`, and `list_pending_approvals`.

#### P2 — hygiene that signals drift

13. `event.go` retains run/AG-UI event types with no flow plane; wire them to `run/` or remove.
14. README calls it a "3-point Go API" and lists seven methods.
15. `ExportBundle` reads artifacts from the engine map, not the run artifact store; with Postgres
    runs the bundle can be incomplete.
16. `boundary/` does not encode the two-plane law (kernel never imports `agent/` or packs; only
    adapters import `net/http`, `pgx`, `yaml`). Add it so the architecture cannot silently regress.

## 6. Recommendation

### P0

Adopt ADR 0002's category while keeping the rebrand's substrate. Position Probat as the
**accountable decision substrate for professional agent workflows**: any deliberation stack
proposes; Probat binds evidence and authority, adjudicates, escalates, executes, and records a
signed, replayable decision ledger. Discernment is delivered by domain packs, not by a kernel
abstraction.

Then execute in order:

1. **Make it durable.** `work_ledger` + decision projections + stable signer + tenant isolation.
2. **Widen the seam.** `Proposal` carries claims, alternatives, confidence, assumptions, dissent;
   add `AuthorityResolver` and `PolicyEngine`.
3. **Prove one domain.** Ship a real law pack with an authority hierarchy, citator treatment, and
   escalation thresholds; measure false-support and escalation rates.
4. **Prove the seam.** Add a second domain (medicine or tax); extract only what both need.
5. **Earn the name.** Only after adoption and external review call it a runtime.

### P1 — trade-off

This is infrastructure, not a vertical product: lower visibility, slower distribution, and it only
wins if a design partner agrees that **accountability** — not retrieval quality, corpus coverage, or
raw model accuracy — is the bottleneck. If buyers consistently want a finished legal, clinical, or
tax product, the substrate is a feature inside someone else's product, and the correct move is to
narrow further, not broaden.

### Falsifiers

Abandon or narrow the direction if:

- A design partner says provenance/accountability is not the bottleneck; evidence quality or corpus
  coverage is.
- The generic kernel proves too thin to encode any domain's authority model.
- Buyers consistently want a finished domain product.
- The service boundary is unacceptable for data residency, latency, or procurement.
- LLM accuracy dominates so completely that a decision ledger does not change outcomes.
- Outcome data is unavailable, making the learning loop stillborn.

## 7. Handoff

Probat's rebrand correctly killed the commodity agent stack, but it renamed the product down to its
compliance features ("verifiable artifact + audit substrate") and declared ADR 0002 implemented when
the kernel is mostly absent and the ledger is in memory. The correct scope is an **accountable
decision substrate for professional agent workflows**: any deliberation stack proposes; Probat
binds evidence and authority, adjudicates, escalates, executes, and records a signed, replayable
ledger. Discernment is not a kernel primitive — the kernel enforces its *form* (claims, authority,
validity, unknowns, conflict, abstention), domain packs supply its *content*, and the deliberation
plane supplies the *candidate*. Next: make the ledger and decisions durable under tenant RLS; widen
`Proposal` to carry claims/alternatives/confidence and add `AuthorityResolver` + `PolicyEngine`;
then ship one real law pack with an authority hierarchy and measure it before generalizing.
