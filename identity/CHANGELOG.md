# Changelog — go-libs/identity

## v0.1.0 (2026-05-30)

### Added
- `StanceEvent` — append-only stance ledger record (ADD, UPDATE, REFUTE, NONE actions)
- `BehaviorEvent` — behavioral archetype record
- `ParticipantProjection` — computed participant summary with temporal decay
- `Project()` — deterministic reducer that computes projections from stance + behavior events
- Evidence types: EXPLICIT_CLAIM, ARGUMENT, JOKE, SARCASM, CONCESSION, RETRACTION
- Configurable exponential temporal decay with half-life
