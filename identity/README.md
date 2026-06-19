# identity — Event-Sourced Participant Identity

Package `identity` maintains an append-only log of participant stances
and deterministically projects them into a belief profile.

**Core algorithm**: `Project()` takes `[]StanceEvent` + `[]BehaviorEvent`
and reduces them into a `ParticipantProjection`. The reduction walks
each topic's events newest-first: REFUTE → no stance, JOKE/SARCASM → skip,
CONCESSION/CLAIM → use with temporal decay.

```go
projection := identity.Project("user-1", "Alice", stances, behaviors, time.Now())
```
