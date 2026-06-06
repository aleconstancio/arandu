# Discord Cognitive Domain Pack

The reference pack for Thoth's Discord consumer (Maze). Demonstrates the
Domain Pack contract: manifest, personas, tools, blueprints, prompts, and
evals in one directory.

## Layout

```
discord-cognitive/
├── pack.yaml                       # manifest
├── personas/pulse.yaml             # core identity + overlays
├── tools/forum-reader.yaml         # MCP-backed tool
├── tools/moderation-actions.yaml   # built-in tool
├── blueprints/maat/conversational.yaml
├── prompts/system-base.md
└── evals/fixtures/basic-conversation.jsonl
```

## Use

```go
import "github.com/aleconstancio/thoth/go-libs/pack"

p, err := pack.LoadFromDir(ctx, "domains/discord-cognitive")
if err != nil {
    log.Fatal(err)
}

defaultPersona := p.DefaultPersona()
defaultBlueprint := p.DefaultBlueprint()
for _, tool := range p.Tools {
    // register with your gateway
}
```

## Validate

```bash
go run ./cmd/thoth-pack validate domains/discord-cognitive
```

## Adding a Persona

Drop a new YAML into `personas/`, add a `FileRef` to `pack.yaml`. Mark
`default: true` to make it the default for this pack.
