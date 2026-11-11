# Domain Docs

Layout: **single-context**.

## Before exploring, read these

- **`GLOSSARY.md`** at the repo root — pipeline, memory, provider and pack
  vocabulary.
- **`docs/adr/`** — read ADRs that touch the area you are about to work in.
  `0001` records this bootstrap/tracker configuration.
- **`PROJECT.md`** — topology, verification gateways and invariants. It is the
  single repo truth.
- **`docs/specs/agent-guide.md`** — module map, anti-patterns and Go conventions.

## Use the glossary's vocabulary

When output names a domain concept (issue title, refactor proposal, hypothesis,
test name), use the term as defined in `GLOSSARY.md`. Do not drift to synonyms
the glossary explicitly avoids.

If a concept is missing, either you are inventing language the project does not
use, or there is a real gap for `domain-modeling`. Note it; do not silently
invent a term.

## Flag ADR conflicts

If your output contradicts an existing ADR, surface it explicitly rather than
silently overriding:

> _Contradicts ADR-0001 (agent bootstrap), but worth reopening because…_
