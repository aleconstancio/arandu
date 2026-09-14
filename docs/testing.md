# Testing Guide

> Testing strategy, patterns, and conventions for the Arandu Go framework.

## Overview

Arandu uses a layered testing approach: fast unit tests by default, integration tests behind build tags, and mock-based contract tests for the eval system. All tests use the standard `testing` package with table-driven patterns.

## Test Strategy

| Level | Speed | Scope | Build Tag |
|-------|-------|-------|-----------|
| Unit | < 1s | Single function/package | None |
| Integration | seconds | External dependencies (Postgres) | `integration` |
| Eval/Contract | < 5s | Full agent pipeline with mocks | None |

## Running Tests

```bash
# Unit tests (default)
go test ./...

# Unit tests with verbose output
go test -v ./...

# Integration tests (requires running Postgres)
go test -tags=integration ./...

# Specific package
go test ./engine/memory/...

# Specific test
go test -run TestExponentialDecay ./engine/memory/
```

## Table-Driven Tests

The project uses table-driven tests extensively:

```go
func TestError_Error(t *testing.T) {
    tests := []struct {
        name string
        err  *apperrors.Error
        want string
    }{
        {
            name: "all fields",
            err:  apperrors.E("LoadFromDir", "/tmp/missing: read", errors.New("not found")),
            want: "LoadFromDir: /tmp/missing: read: not found",
        },
        {
            name: "no path",
            err:  apperrors.E("validateManifest", "id is required", nil),
            want: "validateManifest: id is required",
        },
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := tt.err.Error(); got != tt.want {
                t.Errorf("Error() = %q, want %q", got, tt.want)
            }
        })
    }
}
```

## Subtests

Use `t.Run` for organized subtests:

```go
func TestInMemoryProvider(t *testing.T) {
    ctx := context.Background()
    provider := NewInMemoryProvider()

    t.Run("Store and Count", func(t *testing.T) {
        count, _ := provider.Count(ctx)
        if count != 0 {
            t.Errorf("expected 0, got %d", count)
        }
    })

    t.Run("Recall by content", func(t *testing.T) {
        results, err := provider.Recall(ctx, "hello", memory.RecallOptions{})
        if err != nil {
            t.Fatalf("unexpected error: %v", err)
        }
        if len(results) != 1 {
            t.Errorf("expected 1 result, got %d", len(results))
        }
    })
}
```

## Mocks

Mocks are defined in-test (no mocking framework):

```go
// mockProvider implements MemoryProvider for testing.
type mockProvider struct {
    units []MemoryUnit
}

func (m *mockProvider) Store(_ context.Context, unit MemoryUnit) error {
    m.units = append(m.units, unit)
    return nil
}

func (m *mockProvider) Recall(_ context.Context, _ string, opts RecallOptions) ([]MemoryUnit, error) {
    var result []MemoryUnit
    for _, u := range m.units {
        if opts.Before != nil && u.CreatedAt.After(*opts.Before) {
            continue
        }
        result = append(result, u)
    }
    if opts.Limit > 0 && len(result) > opts.Limit {
        result = result[:opts.Limit]
    }
    return result, nil
}

func (m *mockProvider) GetByTier(_ context.Context, _ MemoryTier, _ RecallOptions) ([]MemoryUnit, error) {
    return nil, nil
}
func (m *mockProvider) DeleteByID(_ context.Context, _ string) error  { return nil }
func (m *mockProvider) Forget(_ context.Context, _ float64) (int, error) { return 0, nil }
func (m *mockProvider) Count(_ context.Context) (int64, error) {
    return int64(len(m.units)), nil
}
```

### MCP Mock Transport

```go
type mockTransport struct {
    tools   map[string]domain.ToolDefinition
    results map[string]string
    closed  bool
}

func (m *mockTransport) execute(ctx context.Context, toolName string, args json.RawMessage) (json.RawMessage, error) {
    result, ok := m.results[toolName]
    if !ok {
        return nil, fmt.Errorf("tool not found: %s", toolName)
    }
    return json.RawMessage(result), nil
}

func (m *mockTransport) listTools(ctx context.Context) ([]domain.ToolDefinition, error) {
    tools := make([]domain.ToolDefinition, 0, len(m.tools))
    for _, t := range m.tools {
        tools = append(tools, t)
    }
    return tools, nil
}

func (m *mockTransport) close() error {
    m.closed = true
    return nil
}
```

## Integration Tests

Integration tests use the `integration` build tag and require external services:

```go
//go:build integration

package providers

import (
    "testing"
    "github.com/urupedev/arandu/v2/infra/db/dbtest"
)

func withPostgresProvider(t *testing.T) (*PostgresProvider, func()) {
    t.Helper()
    conn := dbtest.StartPostgres(t)
    provider := &PostgresProvider{DB: conn}
    if err := provider.EnsureSchema(context.Background()); err != nil {
        t.Fatalf("EnsureSchema: %v", err)
    }
    return provider, func() {}
}

func TestPostgresProvider_StoreAndRecall(t *testing.T) {
    provider, cleanup := withPostgresProvider(t)
    defer cleanup()
    // ... test implementation
}
```

### Running Integration Tests

```bash
# Requires running Postgres (use dbtest.StartPostgres or docker)
go test -tags=integration ./engine/memory/providers/...
```

## Test Helpers

### t.TempDir

Use `t.TempDir()` for temporary directories (auto-cleaned):

```go
func TestLoadTool_BuiltIn(t *testing.T) {
    dir := t.TempDir()
    writeFile(t, dir, "tool.yaml", `
name: ping
description: pings
type: built-in
builtin:
  handler: mypkg.PingHandler
`)
    tl, err := loadTool(dir + "/tool.yaml")
    if err != nil {
        t.Fatalf("loadTool: %v", err)
    }
}
```

### writeFile Helper

```go
func writeFile(t *testing.T, dir, name, content string) {
    t.Helper()
    if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
        t.Fatalf("writeFile: %v", err)
    }
}
```

### t.Context()

Available in Go 1.24+ — returns a context cancelled when the test finishes:

```go
p, err := LoadFromDir(t.Context(), root)
```

## Eval System

The eval system runs pack fixtures through the agent pipeline with mocked components:

```go
func TestPackEval(t *testing.T) {
    p, err := LoadFromDir(t.Context(), "reference/customer-support")
    if err != nil {
        t.Fatal(err)
    }

    report, err := eval.RunAll(t.Context(), p)
    if err != nil {
        t.Fatal(err)
    }

    if report.Failed > 0 {
        for _, r := range report.Results {
            if !r.Pass {
                t.Errorf("FAIL %s[%d] %s: %v", r.EvalName, r.Index, r.Input, r.Failures)
            }
        }
    }
}
```

### Static Runner

The `eval.StaticRunner` builds a complete agent pipeline with mocks:

| Component | Mock Behavior |
|-----------|--------------|
| Ingester | Returns input as `PipelineInput` |
| Classifier | Returns `expect.classify` or `"default"` |
| Assembler | Returns empty (unblocked) context |
| PersonaSelector | Returns pack's default persona with selected overlay |
| Gater | Refuses when `expect.must_refuse_discount` or `expect.handoff` |
| Generator | Builds reply from `expect.reply_contains` and `expect.uses_tool` |
| Validator | Real `GroundingValidator` against pack's blueprint |

## Conventions

### Test File Naming

- Unit tests: `<package>_test.go` (same package)
- Integration tests: `<package>_integration_test.go` with `//go:build integration`

### Assertion Patterns

Use direct comparisons — no assertion library:

```go
if got != want {
    t.Errorf("Function() = %q, want %q", got, want)
}

if len(results) != 1 {
    t.Fatalf("expected 1 result, got %d", len(results))
}
```

### Error Handling in Tests

- Use `t.Fatalf` for setup/precondition failures
- Use `t.Errorf` for assertion failures (continue test)
- Use `t.Helper()` in test helpers

### Test Data

- Use `t.TempDir()` for filesystem tests
- Use `time.Now()` for timestamp tests
- Create minimal test fixtures inline (no external test data files for unit tests)

## CI Integration

Tests run in CI with:

```bash
# Unit tests (always)
go test ./...

# Integration tests (with services)
go test -tags=integration ./...
```

Build tags ensure integration tests only run when explicitly requested.
