# ADR 0002 — Accountable Decision Runtime

- **Status:** proposed — partially implemented as `github.com/aleconstancio/probat`
- **Date:** 2026-11-30
- **Refines:** ADR 0001 (the mechanical laws stay; the root contract changes)
- **Reassessment:** [`docs/reassessment.md`](../reassessment.md)

> **Naming note:** this ADR was written before the module rename. `arandu` in the text refers to the
> same module now published as `probat`; MCP tool names are `probat.*`.

## Context

Arandu launched as a "high-assurance Go runtime for auditable, artifact-producing AI agents." The code is better than that framing in one dimension and worse in another:

- The evidence/claim kernel (`memory/`), tenant RLS (`migrations/`), durable runs, approvals, and artifact ledger (`run/`) are real and differentiated.
- The agent surface (`flow/`, `llm/`, `tool/`, `prompt/`) is competent but commodity. It competes with tRPC-Agent-Go, LangGraph, ADK, and CrewAI on features Arandu will not win.
- The root package is an **agent contract** (`Message`, `Tool`, `Model`, `Event`, `UISurface`, `Usage`), so every package sees the agent as the center. That is the architectural root cause of the identity confusion: the product is decision-centric, the code is agent-centric.

The true scope is not "another agent framework." It is **accountable judgment for professional work**: evidence-bound, authority-aware, escalation-first, outcome-linked. Law, medicine, and tax are the same shape:

> evidence → authority → uncertainty/conflict → policy → proposal → decision → approval/execution → outcome → review

General agent frameworks orchestrate the deliberation. None of them make the judgment accountable as a first-class object. Palantir AIP is the closest analogue (ontology + lineage + HITL + audit) and is closed. Domain systems (clinical CDS, legal citators, tax engines) cover slices, not the agentic runtime. The whitespace is real; the distribution is hard, because the layer is usually bought as a domain product or built in-house.

This ADR records the architectural response: **two planes, one seam, one ledger.**

## Decision

Arandu becomes an **accountable decision runtime**.

### Plane 1 — Deliberation (untrusted, replaceable)

Any agent stack may live here: LangGraph, tRPC-Agent-Go, ADK, CrewAI, or the in-repo reference stack (`agent/flow`, `agent/llm`, `agent/tool`, `agent/prompt`). It produces exactly one artifact:

```go
type Proposal struct {
    ID, WorkID, Actor string
    Action            string
    Args              json.RawMessage
    Claims            []string       // claim IDs the agent relies on
    Alternatives      []Alternative
    Unknowns          []string
    Confidence        float64
}
```

The deliberation plane may hallucinate, retry, plan, use tools, or call other agents. It has no write access to the decision ledger.

### Plane 2 — Accountability (trusted, deterministic, durable)

The runtime evaluates the proposal against evidence, authority, temporal validity, conflicts, and policy; then it adjudicates:

```
approve | reject | escalate to human | abstain
```

It records the decision and, optionally, executes it and records the outcome. No LLM call happens in this plane. The probabilistic part proposes; the deterministic part decides; the human is escalated to with a structured reason.

### The seam

`Proposal` is the only contract between the planes. The dependency rule is absolute:

> The accountability plane never imports the deliberation plane. Agents are clients, not citizens.

## Kernel domain model

Nine nouns and one seam.

| Noun | Meaning |
|---|---|
| **Work** | The professional object: matter, case, return. Has scope, roles, tasks, status. |
| **Evidence** | Immutable primary artifact: URI, SHA-256, issuer, captured_at, trust. |
| **Claim** | Proposition anchored to evidence by a verbatim span; carries authority, validity, status. |
| **Authority** | Domain standing: issuer, jurisdiction, level, treatment, effective dates, precedence. |
| **Policy** | Deterministic constraint or requirement evaluated against a proposal. |
| **Proposal** | The agent's request to act, with cited claims, alternatives, unknowns, confidence. |
| **Decision** | Adjudicated outcome: approved, rejected, escalated, abstained, executed. |
| **Outcome** | What happened after execution; links the decision to observed result or reversal. |
| **LedgerEntry** | Immutable, hash-chained record of every transition. |

### Trust and authority are orthogonal

This is the most important correction to the current model. `TrustLevel` says whether the artifact is authentic and how it was obtained. `Authority` says whether the source counts in the domain, at the relevant date. A blog post can be authentic and non-authoritative; a statute can be authoritative and tampered. `SourcePrecedence uint16` collapses both axes and cannot carry law, medicine, or tax.

```go
type Authority struct {
    Issuer, Jurisdiction, Level string
    Treatment                   Treatment // binding, persuasive, overruled, superseded, amended
    EffectiveFrom, EffectiveTo  time.Time
    Precedence                  int
}
```

`Authority` is resolved through a port, not hardcoded. The kernel compares authority and validity; the domain pack knows what a statute, guideline, or ruling is.

### Decision state machine

```
proposed ──► evaluated ──► approved ──► executing ──► executed ──► outcome_recorded ──► reviewed
                    │
                    ├──► rejected
                    ├──► escalated ──► approved | rejected (human)
                    └──► abstained
```

Every transition appends a `LedgerEntry`. `Decision` and `Work` are projections of the ledger, not independently mutable rows. This is the one place where event sourcing is not over-engineering: accountability *is* the domain.

### Ports

```go
type Store             interface { /* works, evidence, claims, decisions, ledger */ }
type AuthorityResolver interface { Resolve(ctx, Evidence) (Authority, error) }
type PolicyEngine      interface { Evaluate(ctx, Proposal, EvalContext) ([]PolicyResult, error) }
type Executor          interface { Execute(ctx, Decision) (Outcome, error) }
type Signer            interface { Sign(ctx, [32]byte) ([]byte, error) }
type Clock             interface { Now() time.Time }
type IDGen             interface { New(prefix string) string }
type Notifier          interface { Escalated(ctx, Decision) error }
```

### The `Propose` pipeline

1. Validate scope and work.
2. Resolve cited claims → evidence → authority.
3. Check temporal validity (`AsOf`).
4. Detect conflicts and dissent.
5. Evaluate deterministic policies.
6. Compare confidence against abstention/escalation thresholds.
7. Adjudicate.
8. Append a hash-chained ledger entry.
9. Notify the review queue when escalated.
10. Return the decision.

## The ledger is the product

The audit trail is not an export; it is the source of truth.

- Every transition is an append-only `LedgerEntry` with `PrevHash` and `Hash`.
- `AuditBundle` is a signed checkpoint of the chain head, not a hash recomputed over mutable tables.
- Projections serve queries; replay serves disputes, time-travel, and schema evolution.
- Sensitive payloads are sealed or referenced, never written to the ledger in plaintext.

The current `AuditBundle` is an integrity checksum: an operator with database write access can rewrite rows and recompute it. A signed hash chain fixes that structurally.

## Dependency law and package layout

Target layout (directory names are secondary; the dependency direction is the architecture):

| Current | Target | Role |
|---|---|---|
| root `Message`, `Tool`, `Model`, `Event`, `UISurface`, `Usage` | `agent/` | Deliberation contract |
| `flow/` | `agent/flow/` | Reference orchestration, explicitly optional |
| `llm/`, `tool/`, `prompt/` | `agent/...` | Reference deliberation stack |
| root `Scope`, `TrustLevel` + `memory` domain types | root `arandu` | Kernel: Work, Evidence, Claim, Authority, Policy, Proposal, Decision, Outcome, Ledger |
| `memory/` | `memory/` (service) + `memorypg/` (adapter) | Evidence/claim domain service |
| `run/` | `run/` (execution) + decision projection | Durable execution, approvals, artifacts |
| `guard/IFCGate`, `PolicyGate` | `policy/` | Deterministic policy implementations |
| `guard/anonymizer`, `vault` | adapters | Cross-cutting I/O |
| `httpapi/` | `httpapi/` | Proposals, decisions, approvals, ledger, SSE |
| `pack/` | `packs/law/`, `packs/medicine/`, `packs/tax/` | Authority + policy + prompts + tools + evals |
| `boundary/` | `boundary/` | Enforce the two-plane dependency law |

New mechanical laws for `boundary/`:

1. Kernel root imports stdlib only and never imports `agent/`, adapters, or packs.
2. `agent/` may import the kernel; the kernel may never import `agent/`.
3. Domain packs implement ports and never import adapters.
4. Only adapters import `net/http`, `pgx`, `yaml`, or vendor SDKs.
5. Every decision transition appends a ledger entry; no direct mutation of decision state.
6. Every mutating API requires a `Scope` and a `WorkID`.
7. No LLM call inside the accountability plane.
8. Every claim resolves to an `EvidenceRef` and an `Authority`, or is explicitly marked unknown.
9. Audit verification checks a signed chain head, not a recomputed hash.
10. PII never appears in plaintext in the ledger.

## Integration: usable inside other frameworks

Yes — this is the primary distribution mode, not a compromise. Framework churn is high; the accountability layer is stable. Being the substrate that other frameworks call is more durable than being another framework they compete with.

Three deployment modes, one domain model:

1. **Embedded Go** — kernel + Postgres adapters for Go services.
2. **HTTP/JSON service** — the primary contract for Python/TypeScript legal, clinical, and tax stacks:
   - `POST /v1/works/{id}/proposals`
   - `GET /v1/decisions/{id}`
   - `POST /v1/decisions/{id}/approve`
   - `GET /v1/works/{id}/ledger`
   - SSE for the review queue
3. **MCP server** — the lowest-friction path for agent frameworks:
   - `arandu.propose`
   - `arandu.get_decision`
   - `arandu.list_pending_approvals`
   - `arandu.search_evidence`
   - `arandu.assert_claim`
   - `arandu.record_outcome`

Thin adapters, never core: a LangGraph node that calls `propose`, a tRPC-Agent-Go tool that wraps the MCP server, an ADK tool, a Python/TS SDK generated from OpenAPI.

The runtime never imports an agent framework. Agent frameworks import the runtime via HTTP, MCP, or SDK.

## Domain packs

A pack is the domain's authority and policy implementation, plus prompts, tools, and evals:

- **Law:** jurisdiction, court hierarchy, binding vs persuasive, citator treatment, effective dates.
- **Medicine:** guideline levels, contraindications, patient-state constraints, attending sign-off.
- **Tax:** statute/ruling hierarchy, jurisdiction, elections, filing deadlines, reviewer approval.

A pack is not a prompt bundle. It is the domain semantics behind `AuthorityResolver` and `PolicyEngine`. Build one pack end-to-end before generalizing; the kernel's extension points should be discovered from two real domains, not designed in the abstract.

## What not to build

- No planner, sessions, RAG, skills, A2A, or chat API in the kernel. Those belong to the deliberation plane.
- No LLM-generated rationale inside `Decision`. The rationale is structured: evidence IDs, policy results, dissent, unknowns. An LLM may draft prose *from* the record; it may not *be* the record.
- No domain semantics in the kernel. Law, medicine, and tax live in packs behind ports.
- No generic "wisdom" abstraction. Model the artifacts of judgment, not judgment itself.
- No direct mutation of decision state. Everything goes through the ledger.
- No unsigned audit bundle presented as cryptographic proof.

## Implementation status (2026-11-30)

The rebrand implemented the **accountability substrate** — contracts, JCS, Ed25519 hash chain,
`ChallengeHash`, offline bundle verification, PII crypto-shredding, artifact commitment, proposal
gating, self-approval prevention, MCP, and HTTP. It did **not** implement the runtime described
above. Missing or partial: `Work`, root-level `Claim` in the seam, `AuthorityResolver`,
`PolicyEngine`, `Executor`, `Notifier`, durable ledger/decision storage, projections, and replay.
`Proposal` carries evidence IDs and unknowns but not claims, alternatives, or confidence.

The full gap audit, priorities, and handoff live in [`docs/reassessment.md`](../reassessment.md).
Treat this ADR as the target; treat the current code as Plane 2 in progress.

## Consequences

### Positive

- A clear, defensible category: accountable decision runtime, not another agent framework.
- Framework-agnostic integration; durable across agent-framework churn.
- Audit is intrinsic, not an export.
- Domain extensibility without kernel changes.
- A small, reviewable kernel with a strong supply-chain story.

### Negative / costs

- The re-centering is a breaking change. It is cheapest now, before adoption.
- Event sourcing adds projections, replay, and schema-evolution work.
- Service-first deployment adds auth, migrations, SLOs, and operational burden.
- Being infrastructure lowers visibility and depends on partners for distribution.
- Authority data is licensed or hard to obtain; outcome data is delayed and confounded.
- The generic kernel risks being too thin for any domain until two packs prove the seam.

## Migration path

0. **Declare direction.** Freeze agent-surface expansion. Retract the `v1.0.0` compatibility claim (go to `v0.x`, or accept an imminent `v2.0.0`).
1. **Re-center the root.** Move `Message`, `Tool`, `Model`, `Event`, `UISurface`, `Usage` to `agent/`; make the root the decision kernel with types, invariants, and ports.
2. **Implement the core.** `Proposal`, `Decision`, `Outcome`, `LedgerEntry`, the state machine, the hash chain, and the `Propose` pipeline.
3. **Adapt the existing packages.** `memory` becomes the evidence/claim service; `run` the execution/approval substrate; `guard` policy implementations; `httpapi` exposes proposals, decisions, approvals, and the ledger; add an MCP server.
4. **Ship one domain end-to-end.** A law (or medicine, or tax) pack with a real workflow, real evidence, and measured false-support and escalation rates.
5. **Prove the seam.** Add a second domain; extract only what both need.
6. **Earn the claim.** Only after adoption and external review call it a runtime/framework.

## Falsifiers

The direction should be abandoned or narrowed if:

- A design partner says provenance is not the bottleneck; retrieval quality or corpus coverage is.
- The generic kernel proves too thin to encode any domain's authority model well.
- Buyers consistently want a finished domain product, not infrastructure.
- The service boundary is unacceptable for data residency, latency, or procurement.
- LLM accuracy dominates so completely that a decision ledger does not change outcomes.
- Outcome data is unavailable, making the learning loop stillborn.

## Open questions

- `Work` vs `Matter` vs `Case` as the generic noun.
- Event sourcing vs an append-only audit table with projections.
- Policy engine: Go interfaces, CEL, or OPA/Rego.
- Authority source: licensed citator, public corpora, or customer-supplied.
- One kernel schema with domain extensions, or per-domain kernels behind one contract.
- Library-first vs service-first as the primary deployment.
- Positioning and pricing: infrastructure substrate vs vertical application.

## Relationship to ADR 0001

ADR 0001's mechanical laws remain: stdlib-only root, dependency allowlist, leaf isolation, global package uniqueness, naming laws, and the single `just verify` gate. This ADR changes **what the root contains** (a decision contract, not an agent contract), **where the agent lives** (an optional client above the seam), and **how audit works** (a signed hash-chained ledger, not a recomputed bundle). ADR 0001 described the runtime Arandu built; ADR 0002 describes the runtime it should become.
