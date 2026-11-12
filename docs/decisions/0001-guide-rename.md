# Decision: Archon -> Guide rename

**Status:** accepted 2026-11-12. **Scope:** harness.

## Context

The public Archon name collides with the established `coleam00/Archon`
AI-coding harness (`.archon/`, `archon doctor`). The role formerly called
Archon is now Guide.

## Decision

Rename the harness role, skill, CLI and state directory to Guide. This is a
big-bang rename: `.archon/` -> `.guide/`, `archon-*` -> `guide-*`,
`Archon-Mode` -> `Guide-Mode`. No compatibility layer is kept.

## Consequences

Historical ADRs, briefs and archive documents keep the old name. The human
remains Ring 0. Guide is the role; there is no separate Lead or Steward.

## Approval

Ring 0: ale, 2026-11-12.
