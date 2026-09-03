# talos-pack — Domain Pack CLI

`talos-pack` is the CLI for validating, inspecting, and evaluating Talos Domain Packs.

## Commands

| Command | Description |
|---|---|
| `talos-pack validate <dir>` | Load and validate a pack, report errors |
| `talos-pack dump <dir>` | Print a structured JSON summary of the pack |
| `talos-pack eval <dir>` | Run eval fixtures through the static harness (exits non-zero on failure) |
| `talos-pack schema` | Print the pack.yaml JSON Schema |

## Examples

```sh
talos-pack validate domains/discord-cognitive
talos-pack eval    domains/customer-support
talos-pack dump    domains/discord-cognitive
```

## Package Path

```
github.com/aleconstancio/arandu/cmd/talos-pack
```
