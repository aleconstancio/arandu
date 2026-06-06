# Thoth Domain Packs

Domain Packs are how Thoth ships a new vertical. A pack is a directory
of declarative files (YAML + Markdown) that bundles everything needed
to run a Thoth agent for a specific use case — no domain-specific Go
code required for the persona, tools, prompts, blueprints, or evals.

## Reference Packs

| Pack | Status | Domain | Tools | Overlays | Fixtures |
|---|---|---|---|---|---|
| [`discord-cognitive`](./discord-cognitive/) | proven (Maze) | discord | 2 | 2 | 3 |
| [`customer-support`](./customer-support/) | aspirational → reference | support | 3 | 3 | 7 |
| [`sales-assist`](./sales-assist/) | aspirational → reference | sales | 3 | 3 | 9 |
| [`marketing-research`](./marketing-research/) | aspirational → reference | marketing | 3 | 3 | 8 |

All four packs share:
- A `pack.yaml` manifest pointing to persona/tool/blueprint/eval files.
- A persona with multiple overlays (tone variants for the same identity).
- A `maat.Blueprint` with a strict grounding rule that requires
  citation-style anchors on every reply.
- Eval fixtures expressed as JSONL of `{input, expect}` pairs.

## Validate Any Pack

```bash
go run ./cmd/thoth-pack validate domains/<name>
go run ./cmd/thoth-pack dump domains/<name>
go run ./cmd/thoth-pack schema           # pack.yaml JSON Schema
```

## Authoring a New Pack

1. Create a new directory under `domains/`.
2. Add `pack.yaml` with `id`, `version`, `domain`, `maintainer`, and
   file references.
3. Add at least one persona, one tool, one blueprint, and one eval
   fixture set.
4. `go run ./cmd/thoth-pack validate domains/<your-pack>` to confirm.

A new pack is "done" when the integration test in
`go-libs/pack/integration_test.go` for that pack passes.

## Contract Reference

See [`go-libs/pack/`](../go-libs/pack/) for the loader, schemas, and
validation rules. The loader is the source of truth for the contract.
