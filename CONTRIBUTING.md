# Contributing to Thoth

Thank you for your interest in contributing to Thoth!

## Development Setup

1. Clone the repository
2. Sync Go workspaces: `go work sync`

### Using Nix

If you have Nix + direnv installed, the dev shell provides all required tools automatically.

## Code Style

- Linter: **golangci-lint** — `task lint`
- Formatter: **gofmt / goimports** — `task format`
- Run `golangci-lint run ./...` from the `go-libs/` directory
- Follow standard Go conventions (`gofmt`, `goimports`)

## Testing

```bash
task test
```

Tests use the standard `testing` package. Each Go module has its own `_test.go` files.

## Pull Requests

1. Create a feature branch from `main`
2. Make your changes
3. Run `task lint` and `task test` to verify
4. Update documentation (README, docs/)
5. Submit a pull request

## Commit Messages

Use conventional commits. Examples:

- `feat(agent): add session eviction with configurable max turns`
- `fix(gateway): handle nil response from LLM provider`
- `docs: update README with MCP configuration`
- `chore: bump Go version to 1.26`
- `refactor(maat): simplify budget allocation phase`

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
