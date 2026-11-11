# ADR 0002 — The façade is the contract; product code leaves the engine

- **Status:** accepted
- **Date:** 2026-11-11
- **Decision-Ref:** REP-03

## Context

`docs/specs/tenant-boundary.md` says hosts may import the façade and documented
domain types only, and that deep imports are removed in v3. Today Vico imports
**26 deep packages**, including `extensions/legal` (~964 LOC of Vico-specific
context, personas and gates) and `extensions/compliance.VicoProfile()`.
`arandu/wire.go` contains a literal `"vico"` switch case.

The façade itself is thinner than it appears. Six options are accepted and
ignored: `WithMemoryStore`, `WithVectorStore`, `WithPersonaResolver`, `WithMCP`,
`WithPack`, `WithCompliance`. Three of those are load-bearing:

- `MemoryProvider()` returns `nil`, even after `WithMemoryStore`.
- The pipeline installs an **empty** `StaticPersonaAdapter` while the host
  passes a resolver.
- `WithCompliance("lgpd")` builds a `PipelineAnonymizer`, logs `"compliance
  enabled"`, stores it in `Server.complianceAnonymizer`, and nothing reads that
  field. `prompt.AnonymizeStep` runs with a nil anonymizer and is a no-op.

That last one is not a live failure — Vico does not call `WithCompliance` and
has its own `internal/compliance` layer — but it is the worst available failure
mode: a legal product enables compliance, reads a log line confirming it, and
ships without redaction.

## Decision

1. **Evict product code.** `extensions/legal`, `VicoProfile()` and the `"vico"`
   case move to Vico's pack and Vico's own compliance layer. The package stays
   for v2.x compatibility as deprecated, with no new logic.
2. **Wire or delete, no silent no-ops.**
   - Wire: `WithCompliance` (must reach `prompt.WithAnonymizer`),
     `WithMemoryStore` (must reach the prompt assembler), `WithPersonaResolver`
     (must reach the pipeline).
   - Delete: `WithVectorStore`, `WithMCP`, `WithPack`. The real paths are
     `engine/memory/vector` used directly and `apps/agentd`. Keeping a second,
     inert entry point duplicates the lie.
3. **Enforce the boundary with a test, not a module split.** An import-boundary
   test mirrors the pattern Mycelium already proves
   (`src/__tests__/import-boundaries.test.ts`): `engine/` and `domain/` may not
   import product packages, and the façade may not be bypassed by `cmd/`.
4. A multi-module split (`domain`/`engine`/`facade`) is **not** adopted. It is
   structurally cleaner and costs import churn across 26 packages plus release
   coordination for a single consumer. Revisit if a third consumer appears.

## Consequences

- A second AI product can adopt Arandu without inheriting legal semantics.
- `WithCompliance` becomes a promise the engine can keep.
- Removing three options is a breaking change for the façade; it ships in a
  minor with a CHANGELOG entry, since no consumer calls them.
- The deep tree remains de facto public until v3; the boundary test is the
  interim guarantee.

## Kill criterion

If the import-boundary test needs more than three allowlists, the boundary is
badly drawn: stop and reconsider the module split. If wiring a dead option turns
out to need new engine capability rather than an existing seam, delete the option
instead of growing the engine.
