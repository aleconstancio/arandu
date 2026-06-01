# Test Suite Hardening Plan

## Context

Thoth's Go test suite has 5 modules missing from CI, 2 modules with zero tests (`util/tracing`, `util/middleware/sentry`), no coverage collection, and a duplicated VCR package. Vico consumes 12 thoth-libs modules and has basic CI but no cross-repo validation. Contract tests are **not** recommended — the `replace` directive development model means interface breakage is caught by the compiler, and behavioral tests would be high-maintenance for low signal.

## Scope

### Phase 1: CI Hardening

**1a. `.github/workflows/ci.yml` — add concurrency, caching, and missing modules**

- Add `concurrency` group to cancel redundant PR runs
- Add Go module caching via `actions/setup-go` `cache: true` + `cache-dependency-path`
- Add 5 missing modules to the Go test matrix:
  - `go-libs/util/errors`
  - `go-libs/util/sse`
  - `go-libs/util/middleware/sentry`
  - `go-libs/util/tracing`
  - `go-libs/testing/dbtest`
- Add coverage collection: `-coverprofile=coverage.out -covermode=atomic`
- Upload coverage to Codecov via `codecov/codecov-action@v4`
- Add an integration test job with Postgres service (for `db` and `memory` modules)

**1b. `Taskfile.yaml` — sync test:go loop**

Add the same 5 missing modules to the `test:go` task loop.

### Phase 2: Test Gap Coverage

**2a. `go-libs/util/tracing/tracing_test.go`** (~4 tests)
- `TestInitExporter_EmptyEndpoint` — returns noop provider, no error
- `TestInitExporterFromEnv_EmptyEndpoint` — same via env path
- `TestStartSpan` — creates a span without panic (noop provider path)
- `TestWithAttributes` — sets attributes on a noop span

**2b. `go-libs/util/middleware/sentry/sentry_test.go`** (~5 tests)
- `TestInit_EmptyDSN` — returns nil, no panic
- `TestNewSlogErrorHandler` — wraps inner handler, preserves Enabled/WithAttrs/WithGroup
- `TestSlogErrorHandler_CapturesErrors` — error-level messages call sentry.CaptureMessage
- `TestSlogErrorHandler_IgnoresInfo` — info-level messages don't trigger capture
- `TestRecover_CapturesAndRepanics` — calls sentry recovery then re-panics

**2c. `go-libs/auth/jwt_test.go`** — add RSA tests (2 tests)
- `TestGenerateAndValidateRSA` — full RSA round-trip
- `TestValidateRSAWrongKey` — rejects mismatched public key

**2d. `go-libs/util/middleware/auth/auth_test.go`** — add GetRole test (1 test)
- `TestGetRole` — verify role extraction from context

### Phase 3: Test Infra Consolidation

**3a. Delete `go-libs/llm/shared/testutil/`** — it's a copy-paste of `go-libs/testing/vcr/` (same code, different package name).

**3b. Update VCR test imports** in `go-libs/llm/gemini/` and `go-libs/llm/openrouter/` to import from `go-libs/testing/vcr` instead of `llm/shared/testutil`.

### Phase 4: Consumer Smoke Test (Vico)

**4a. Add a CI job** `smoke-vico` that:
1. Checks out thoth at the PR commit
2. Clones Vico (or uses `actions/checkout` with a separate repo ref)
3. Points Vico's `replace` directives at the thoth checkout
4. Runs `go build ./...` and `go vet ./...`
5. Only triggers on PRs that touch `go-libs/**`

This is the "contract test lite" approach — catches API breakage, missing exports, and import path changes without maintaining separate behavioral test suites.

## Files to Create/Modify

| File | Action |
|------|--------|
| `.github/workflows/ci.yml` | Edit — concurrency, cache, matrix, coverage, integration job, smoke job |
| `Taskfile.yaml` | Edit — sync test:go modules |
| `go-libs/util/tracing/tracing_test.go` | Create |
| `go-libs/util/middleware/sentry/sentry_test.go` | Create |
| `go-libs/auth/jwt_test.go` | Edit — add RSA tests |
| `go-libs/util/middleware/auth/auth_test.go` | Edit — add GetRole test |
| `go-libs/llm/shared/testutil/recorder.go` | Delete |
| `go-libs/llm/shared/testutil/cassette.go` | Delete |
| `go-libs/llm/gemini/*_vcr_test.go` | Edit — update import |
| `go-libs/llm/openrouter/*_vcr_test.go` | Edit — update import |

## Verification

- Run `task test:go` to verify all modules pass
- Run `task test:go` with the new modules to verify new tests pass
- Run the updated CI workflow locally with `act` or push to a branch to verify
- Verify VCR tests still pass after import consolidation
