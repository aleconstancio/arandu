# arandu-pack — Domain Pack CLI

`arandu-pack` is the CLI for validating, inspecting, and evaluating Arandu Domain Packs.

## Commands

| Command | Description |
|---|---|
| `arandu-pack validate <dir>` | Load and validate a pack, report errors |
| `arandu-pack dump <dir>` | Print a structured JSON summary of the pack |
| `arandu-pack eval <dir>` | Run eval fixtures through the static harness (exits non-zero on failure) |
| `arandu-pack schema` | Print the pack.yaml JSON Schema |

## Examples

```sh
arandu-pack validate domains/discord-cognitive
arandu-pack eval    domains/customer-support
arandu-pack dump    domains/discord-cognitive
```

## Package Path

```
github.com/urupedev/arandu/cmd/arandu-pack
```
