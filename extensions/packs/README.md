# pack - Domain Pack Contract

Package `pack` defines the Talos Domain Pack schema for declarative agent configuration.

## Key Types

- `Pack` - In-memory representation of a loaded pack
- `Manifest` - Top-level pack descriptor (pack.yaml)
- `Persona` - Core identity with overlays
- `Tool` - Declarative tool spec (built-in or MCP)

## Quick Usage

```go
import "github.com/aleconstancio/arandu/extensions/packs"

// Load a pack from directory
p, err := pack.LoadFromDir(ctx, "./packs/legal-automation")

// Access defaults
persona := p.DefaultPersona()
blueprint := p.DefaultBlueprint()

// List tools
for _, tool := range p.Tools {
    fmt.Println(tool.Name, tool.Type)
}
```

## Features

- YAML-based pack manifests
- Persona, tool, blueprint, prompt, and eval loading
- Validation with structured errors
- Default persona/blueprint selection
