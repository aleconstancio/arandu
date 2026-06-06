# Changelog — go-libs/agent

## v0.3.0 (2026-06-06)

### Changed
- **BREAKING**: `LearningDispatcher` now takes a single `LearningExecutor` instead of `[]Learner`
- **BREAKING**: `LearningDispatcher.Dispatch` now takes `LearningResult` directly (not `*TurnResult`)
- **BREAKING**: Removed `Learner` interface and `DefaultLearner` — use `LearningExecutor` instead
- **BREAKING**: Removed `MemoryOps` from `LearningResult` and `PipelineState` (dead code)
- `LearningResult` gains `ChannelID` field for channel-scoped learning

### Added
- `LearningExecutor` interface for pluggable learning strategies
- `RecallFunc` type for injecting memory recall into context assembly
- `NewAgent` constructor with functional options (`WithIngester`, `WithClassifier`, etc.)
- `WithRecallFunc` option for `Agent`
- `TurnResult.RecalledMemories` field for recalled memory context
- New `learning` package: `DefaultLearningExecutor` composing observation pipeline, stance extraction, and persona adaptation

## v0.2.0 (2026-06-06)

### Changed
- **BREAKING**: Learning extracted from pipeline — now a background goroutine via `LearningDispatcher`
- Pipeline shrinks from 8 stages to 7 (ingest → classify → retrieve → persona → gate → generate → validate)
- `Agent.Learner` field deprecated — use `NewLearningDispatcher` separately
- `LearnStage` wrapper removed from default stages

### Added
- `LearningDispatcher` for async, best-effort learning with concurrent learner support
- Conditional branching via `Router` interface (`StaticRouter`)
- `Checkpointer` interface for pipeline state persistence and crash recovery
- `RetryPolicy` for stage-level retry with exponential backoff + jitter
- Per-stage streaming via `StageEmitter` interface (`StageEmitterFunc`, `TeeEmitter`, `ChannelEmitter`)
- `PipelineState.Clone()` for safe state copying
- `PipelineState.CheckpointID` for checkpoint tracking
- Pipeline options: `WithRouter`, `WithCheckpointer`, `WithRetryStages`, `WithEmitter`

## v0.1.0 (2026-05-30)

### Added
- Agentic pipeline orchestrator: ingest → classify → retrieve → generate → validate → learn
- Pipeline stage interfaces for customization
- Integration with gateway, identity, intelligence, persona, llmiface modules
