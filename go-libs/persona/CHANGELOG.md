# Changelog — go-libs/persona

## v0.1.0 (2026-05-30)

### Added
- `Resolver` — persona selection engine (identity + overlay + adaptive style)
- `ResolvedPersona` — resolved identity profile with overlays and adaptive memory
- `CoreIdentityProfile` — base identity definition (Talos, Eris)
- `PersonaOverlay` — style overlays (Core Social, Trickster, Analyst, Teacher, Mediator)
- `PersonaPolicy` — resolution policy (intent_map, team_mode, manual)
- `AdaptivePersonaMemory` — metacognitive adaptation with delta proposals
- `PersonaDeltaProposal` — self-suggested behavior adjustments
- `PersonaStudioState` — full studio CRUD state
- `BuildSystemPrompt()` — system prompt assembly from resolved persona
- Seed functions: `DefaultCoreIdentityProfile`, `ErisCoreIdentityProfile`, `DefaultPersonaOverlays`, `DefaultPersonaPolicy`
- Prompt constants: `DefaultChannelBaseContext`, `BaseSystemPrompt`, `ErisSystemPrompt`, `DefaultStylePrompt`
- `PersonaRepository` interface for persistence
