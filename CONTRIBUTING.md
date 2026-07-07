# Contributing to Talos

## Prerequisites

- Go 1.26+
- GCC (for CGO-dependent tests and race detection)
- PostgreSQL (for integration tests, optional)
- Nix (recommended: `nix develop` for a reproducible dev shell with Go + GCC)

## Getting Started

1. Clone the repo
2. `go work sync`
3. `task test`

## Development Workflow

1. Create a branch from `main`
2. Make changes
3. Run tests: `task test`
4. Run linter: `task lint`
5. Run vet: `task vet`
6. Commit with conventional commits

## Project Structure

```
domain/       — Core types and interfaces
engine/       — Runtime implementations
  core/       — Agent, gateway, prompt, classification, persona, compliance
  providers/  — LLM provider integrations (openrouter, gemini)
  memory/     — Memory subsystem
  intelligence/ — Intelligence layer
behavior/     — Behavioral modules (identity, persona, session, learning)
extensions/   — Compliance, packs, video extensions
apps/
  talos-agentd/ — Agent daemon
cmd/
  talos/      — Main CLI
  talos-pack/ — Pack management CLI
talos/        — Package-level utilities
security/     — Security policies
```

## Testing

- Unit tests: `task test`
- Single module: `cd <module> && GOWORK=off go test ./...`
- Race detection: `go test -race ./...` (requires CGO/GCC — use `nix develop` or ensure `gcc` is installed)
- VCR tests: `task test:vcr` (LLM provider tests with recorded cassettes)
- Record new cassettes: `task test:vcr:record`
- Pack evals: `task pack:eval:all`

## Documentation

Additional docs in `docs/`:

- `architecture.md` — System architecture, dependency graph, package structure
- `memory.md` — Memory subsystem design and configuration
- `learning.md` — Background learning pipeline
- `packs.md` — Pack system (tool/persona/reference bundles)
- `mcp.md` — Model Context Protocol integration
- `testing.md` — Testing strategy and conventions
- `deployment.md` — Deployment and operations
- `backend.md` — Backend API reference

## Code Style

- Linter: `task lint` (golangci-lint)
- Formatter: `task format` (gofmt + goimports)
- Follow Go conventions
- Use `errors.New` for sentinel errors (not `fmt.Errorf` with no args)
- Wrap errors with `fmt.Errorf("context: %w", err)`
- Use `slog` for logging
- Types go in `domain/`, implementations in `engine/`

## Commit Messages

Use conventional commits:

- `feat(agent): add session eviction with configurable max turns`
- `fix(gateway): handle nil response from LLM provider`
- `docs: update README with MCP configuration`
- `chore: bump Go version to 1.26`
- `refactor(prompt): simplify budget allocation phase`
- `test: add tests for memory subsystem`

## Pull Requests

1. Keep PRs focused on one change
2. Include tests for new functionality
3. Update documentation if needed
4. Ensure CI passes
5. Submit a pull request

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
