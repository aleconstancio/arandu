# thoth-pack — Domain Pack CLI

`thoth-pack` is the CLI for validating, inspecting, and evaluating Thoth Domain Packs.

## Commands

| Command | Description |
|---|---|
| `thoth-pack validate <dir>` | Load and validate a pack, report errors |
| `thoth-pack dump <dir>` | Print a structured JSON summary of the pack |
| `thoth-pack eval <dir>` | Run eval fixtures through the static harness (exits non-zero on failure) |
| `thoth-pack schema` | Print the pack.yaml JSON Schema |

## Examples

```sh
thoth-pack validate domains/discord-cognitive
thoth-pack eval    domains/customer-support
thoth-pack dump    domains/discord-cognitive
```

## Package Path

```
github.com/aleconstancio/thoth/cmd/thoth-pack
```
