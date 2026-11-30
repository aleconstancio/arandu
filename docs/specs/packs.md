# Domain Packs

> **Partially current.** `pack/` exists, but this spec predates the Probat rebrand; paths still say
> `cmd/arandu`, and the reference pack is a policy stub, not an authority model. Prefer
> [`PROJECT.md`](../../PROJECT.md) and [`docs/reassessment.md`](../reassessment.md).

> Declarative YAML bundles of `PolicySpec`, tool definitions, prompt blueprints, and fixture datasets (`pack/`, `cmd/arandu/`).

## Layout

Each pack directory contains `pack.yaml` plus optional `tools/`, `blueprints/`, `prompts/`, and `evals/` subdirectories. Reference packs live under `pack/reference/`.

`pack.yaml` supports `policies:` (`PolicySpec`) which compiles directly into runtime security controls via `BuildGate()`, `BuildAnonymizer()`, and `BuildVerifiers()`.

## CLI Usage

```bash
go run ./cmd/arandu pack validate ./pack/reference/customer-support
go run ./cmd/arandu pack dump ./pack/reference/customer-support
```

## Programmatic Usage

```go
p, err := pack.LoadFromDir(ctx, "./pack/reference/customer-support")
if err != nil { ... }
if err := p.Validate(); err != nil { ... }
gate := p.Manifest.Policies.BuildGate()
```
