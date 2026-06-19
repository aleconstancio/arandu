# eval — Deterministic Pack Fixture Harness

Package `eval` (github.com/aleconstancio/thoth/go-libs/pack/eval) runs Domain Pack
eval fixtures through the agent pipeline using mocks (no LLM calls). The only
real component is the pack's grounding validator, making it a fast CI regression
tool for pack contracts.

## Key Types

- `StaticRunner` — executes a single fixture through mocked agent stages
- `Result` — pass/fail outcome with failure messages
- `Report` — aggregated pass/fail counts across all fixtures
- `RunAll(ctx, pack)` — runs every fixture and returns a Report

## Package Path

```
github.com/aleconstancio/thoth/go-libs/pack/eval
```
