# Testing Strategy

> **Partially current.** The `just verify` gate and boundary tests are accurate, but the VCR/LLM
> sections refer to removed packages (`llm/`, `prompt/tiktoken`). Prefer [`PROJECT.md`](../../PROJECT.md)
> and [`docs/reassessment.md`](../reassessment.md).

> Pure-Go (`CGO_ENABLED=0`), deterministic unit/mock/VCR suites by default, with real PostgreSQL integration tests gated by `DB_URL` / `ARANDU_RUN_TEST_DATABASE_URL` (plus `-tags=integration` for CI).

## Standard Verification

```bash
just verify
```

Runs `gofmt -l .`, `CGO_ENABLED=0 golangci-lint run ./...`, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test -count=1 ./...`, and `CGO_ENABLED=0 go build ./...`.

## Architectural Boundary Tests

`boundary/boundary_test.go` enforces at `go test` time:
1. Root `package arandu` imports stdlib only.
2. Global package-name uniqueness across non-`main` packages.
3. Zero stdlib-shadowing package names.
4. `directory == package name`.
5. Strict external dependency allowlist (`pgx/v5`, `yaml.v3`, `tiktoken-go` direct; `go-sqlmock` test-only).
6. Leaf isolation for `pgx/v5` (`memory/memorypg`, `run/runpg`, `cmd/arandud`) and `tiktoken-go` (`prompt/tiktoken`), plus zero `net/http` or `llm/` in `memory/`.
7. Package doc comments on every non-`main` package.

## VCR LLM Tests

Replay deterministic HTTP cassettes without network calls:

```bash
CGO_ENABLED=0 go test -tags=vcr ./llm/gemini ./llm/openai ./llm/anthropic
```

## PostgreSQL Integration Tests

```bash
docker compose up -d postgres
DB_URL="postgres://arandu:arandu@localhost:5460/arandu?sslmode=disable" \
  go test -race -tags=integration ./run/runpg/... ./memory/memorypg/...
```

Note: PostgreSQL `FORCE ROW LEVEL SECURITY` enforcement must be verified using a non-superuser role without `BYPASSRLS`.
