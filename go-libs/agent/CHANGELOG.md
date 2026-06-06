# Changelog — go-libs/agent

## v0.4.0 (2026-06-06)

### Changed
- **BREAKING**: `Classifier` interface returns `intelligence.DetailedClassification` (was `any`)
- **BREAKING**: `ContextAssembler` interface returns `*maat.AssembledContext` (was `AssembledContext` interface)
- **BREAKING**: `PersonaSelector` interface returns `*persona.ResolvedPersona` (was `any`)
- **BREAKING**: `Gater.ShouldProceed` takes `*maat.AssembledContext` + `*persona.ResolvedPersona` (was `AssembledContext` + `any`)
- **BREAKING**: `Generator.Generate` takes `*maat.AssembledContext` + `*persona.ResolvedPersona` (was `AssembledContext` + `any`)
- **BREAKING**: `Validator.Validate` returns `*maat.GroundingResult` (was `GroundingResult` interface)
- **BREAKING**: Removed `AssembledContext` interface — use `*maat.AssembledContext` directly
- **BREAKING**: Removed `GroundingResult` interface — use `*maat.GroundingResult` directly
- **BREAKING**: Removed `RecallFunc` type and `WithRecallFunc` option — recall lives in maat via `MemoryRetriever`
- **BREAKING**: Removed `RecallStage` — memories flow through maat's context assembly pipeline
- **BREAKING**: Removed `TurnResult.RecalledMemories` — memories are part of `AssembledContext`
- `TurnResult.Classification` is now `intelligence.DetailedClassification` (was `any`)
- `TurnResult.Persona` is now `*persona.ResolvedPersona` (was `any`)
- `TurnResult.Assembled` is now `*maat.AssembledContext` (was `AssembledContext` interface)
- `TurnResult.Validation` is now `*maat.GroundingResult` (was `GroundingResult` interface)
- `PipelineState` uses concrete types instead of `any` for Classification, Persona, Context, Validation
- `mapToTurnResult` now populates `LearningResult` from pipeline state (classification, stance updates, summary)
- Pipeline adds `maat` and `persona` as direct dependencies

### Added
- `WithStageTimeout(stageName, duration)` — per-stage timeouts (overrides global timeout)
- `PipelineInput.GetChannelID()` helper method
- Pipeline now populates `TurnResult.Learning` automatically from generator output

### Removed
- `RecallStage` — use `maat.MemoryRetriever` as a Blueprint layer instead
- `RecallFunc` type — recall is a maat concern, not a pipeline concern
- `WithRecallFunc` option — use maat Blueprint with MemoryRetriever layer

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
