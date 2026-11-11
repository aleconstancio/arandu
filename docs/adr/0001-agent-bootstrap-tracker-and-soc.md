# Agent bootstrap, tracker and domain docs

**Status:** Aceito — 2026-11-11

## Context

Arandu is the shared AI engine for Vico and Jataí, but it had no `.archon/`, no
repo-local tracker or domain docs, and a 155-line `AGENTS.md` that mixed
bootloader, module map, laws, Go style and routing. The global charter and the
`archon` skill now own policy and procedure; Arandu needs a bootloader and a
single repo truth.

## Decision

- `AGENTS.md` becomes a ≤10-line bootloader pointing to `PROJECT.md`,
  `docs/specs/agent-guide.md` and `docs/adr/`.
- `PROJECT.md` keeps topology and invariants; the module map, anti-patterns and
  Go conventions move to `docs/specs/agent-guide.md`.
- Issue tracker: GitHub (`urupedev/arandu`), via `gh`; triage labels are the five
  canonical defaults.
- Domain docs: single-context; root `GLOSSARY.md`; ADRs in `docs/adr/`;
  configuration in `docs/agents/`.
- Arandu is a `producer` in Archon: its surface is `docs/specs/openapi.yaml`
  plus `contracts/mycelium.md`. Changes to either are Decision commits; code
  changes follow in a separate commit.
- Arandu uses `task`, not `just`. A three-line root `justfile` imports
  `.archon/justfile` for Archon commands; `task verify` remains the product gate.

## Consequences

- Agents read `PROJECT.md` first and the guide only when they need module or
  style detail.
- Cross-repo consumers (Vico, Jataí) have a hashed surface to compare.
- No second task runner: `task` stays the product gate; `just` only exposes
  Archon.
