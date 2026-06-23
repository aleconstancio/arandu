# Talos Library Platform Transformation — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Transform Talos from a full-stack platform into a Go library platform with reference applications.

**Architecture:** Remove frontend apps, reconcile session duplication, wire remaining agentd features (MCP + Domain Packs), add missing tests and documentation, clean up build system.

**Tech Stack:** Go 1.26, golangci-lint, Taskfile, Docker Compose, GitHub Actions

---

## File Structure

### Deleted
```
apps/talos-web/          (entire directory)
apps/talos-docs/         (entire directory)
apps/talos-agentd/session/  (replaced by go-libs/session)
```

### Created
```
go-libs/session/types.go     (from app-local)
go-libs/session/store.go     (from app-local)
go-libs/session/memory.go    (from app-local)
go-libs/session/postgres.go  (from app-local)
go-libs/session/errors.go    (from app-local)
go-libs/streaming/*_test.go  (new tests)
go-libs/health/health_test.go (new test)
go-libs/budget/*_test.go     (new tests)
go-libs/*/doc.go             (new doc files, ~40 packages)
```

### Modified
```
docker-compose.yml
package.json
.github/workflows/ci.yml
Taskfile.yaml
lefthook.yml
flake.nix
CONTRIBUTING.md
README.md
apps/talos-agentd/main.go
apps/talos-agentd/service/agent.go
go-libs/gateway/repositories.go → go-libs/gateway/repository/
go-libs/agent/debate.go
go-libs/video/client.go
```

---

## Phase 1: Remove Frontend Apps

### Task 1: Delete frontend apps

- [ ] **Step 1: Delete apps/talos-web/**

```bash
rm -rf apps/talos-web
```

- [ ] **Step 2: Delete apps/talos-docs/**

```bash
rm -rf apps/talos-docs
```

- [ ] **Step 3: Verify deletion**

```bash
ls apps/
# Expected: talos-agentd/  talos-api/
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "chore: remove talos-web and talos-docs apps

Talos is now a library-only platform. Frontend consumers build their own UIs."
```

---

### Task 2: Clean up docker-compose.yml

- [ ] **Step 1: Remove web service**

Edit `docker-compose.yml` — remove the `web` service block (lines 61-70):

```yaml
  web:
    build:
      context: .
      dockerfile: apps/talos-web/Dockerfile
    ports:
      - "3000:80"
    environment:
      - VITE_API_URL=http://localhost:8080
    depends_on:
      - api
```

- [ ] **Step 2: Verify**

```bash
docker compose config
# Should show only postgres, api, agentd services
```

- [ ] **Step 3: Commit**

```bash
git add docker-compose.yml
git commit -m "chore: remove web service from docker-compose"
```

---

### Task 3: Clean up package.json

- [ ] **Step 1: Rewrite package.json**

```json
{
  "name": "talos-monorepo",
  "private": true,
  "scripts": {
    "lint": "biome check .",
    "lint:fix": "biome check --write .",
    "format": "biome check --write ."
  },
  "devDependencies": {
    "@biomejs/biome": "^2.0.0"
  }
}
```

- [ ] **Step 2: Commit**

```bash
git add package.json
git commit -m "chore: simplify package.json to biome-only"
```

---

### Task 4: Clean up CI/CD

- [ ] **Step 1: Rewrite .github/workflows/ci.yml**

Remove jobs: `lint-js`, `typecheck`, `test-js`, `build` (JS build). Remove `talos-web` from `docker-build`. Keep all Go jobs.

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

concurrency:
  group: ${{ github.workflow }}-${{ github.ref }}
  cancel-in-progress: true

jobs:
  test-go:
    name: Test (Go)
    runs-on: ubuntu-latest
    strategy:
      fail-fast: false
      matrix:
        module:
          - go-libs/maat
          - go-libs/util/env
          - go-libs/util/idgen
          - go-libs/util/ctxutil
          - go-libs/util/brformat
          - go-libs/util/timeutil
          - go-libs/util/httperror
          - go-libs/util/errors
          - go-libs/util/sse
          - go-libs/util/tracing
          - go-libs/util/middleware
          - go-libs/util/middleware/auth
          - go-libs/util/middleware/sentry
          - go-libs/agent
          - go-libs/auth
          - go-libs/db
          - go-libs/gateway
          - go-libs/identity
          - go-libs/intelligence
          - go-libs/llmiface
          - go-libs/memory
          - go-libs/persona
          - go-libs/worker
          - go-libs/llm/openrouter
          - go-libs/llm/gemini
          - go-libs/llm/shared
          - go-libs/budget
          - go-libs/compliance
          - go-libs/learning
          - go-libs/resilience
          - go-libs/session
          - go-libs/streaming
          - go-libs/video
          - go-libs/pack
          - go-libs/pack/eval
          - go-libs/health
          - go-libs/testing/vcr
          - go-libs/util/pagination
          - go-libs/util/retry
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
          cache-dependency-path: "**/go.sum"
      - name: Test ${{ matrix.module }}
        working-directory: ${{ matrix.module }}
        run: GOWORK=off go test -race -coverprofile=coverage.out -covermode=atomic ./...
      - name: Upload coverage
        if: matrix.module != 'apps/talos-api' && matrix.module != 'apps/talos-agentd'
        uses: codecov/codecov-action@v4
        with:
          files: ${{ matrix.module }}/coverage.out
          flags: go-${{ matrix.module }}
          fail_ci_if_error: false
          token: ${{ secrets.CODECOV_TOKEN }}

  test-go-integration:
    name: Test (Go Integration)
    runs-on: ubuntu-latest
    needs: [test-go]
    services:
      postgres:
        image: postgres:15-alpine
        env:
          POSTGRES_USER: test
          POSTGRES_PASSWORD: test
          POSTGRES_DB: talos_test
        ports:
          - 5432:5432
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    strategy:
      fail-fast: false
      matrix:
        module:
          - go-libs/db
          - go-libs/memory
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
          cache-dependency-path: "**/go.sum"
      - name: Integration test ${{ matrix.module }}
        working-directory: ${{ matrix.module }}
        run: GOWORK=off go test -race -tags=integration -coverprofile=coverage.out -covermode=atomic ./...
        env:
          DB_URL: postgres://test:test@localhost:5432/talos_test?sslmode=disable
      - name: Upload coverage
        uses: codecov/codecov-action@v4
        with:
          files: ${{ matrix.module }}/coverage.out
          flags: go-integration-${{ matrix.module }}
          fail_ci_if_error: false
          token: ${{ secrets.CODECOV_TOKEN }}

  lint-go:
    name: Lint (Go)
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
          cache-dependency-path: "go-libs/**/go.sum"
      - uses: golangci/golangci-lint-action@v6
        with:
          version: latest
          working-directory: go-libs

  security-go:
    name: Security (gosec)
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
          cache-dependency-path: "**/go.sum"
      - uses: securego/gosec@master
        with:
          args: ./go-libs/... ./apps/... ./cmd/...

  test-go-vcr:
    name: Test (Go VCR)
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
          cache-dependency-path: "**/go.sum"
      - name: Test OpenRouter (VCR)
        working-directory: go-libs/llm/openrouter
        run: GOWORK=off go test -tags=vcr ./...
      - name: Test Gemini (VCR)
        working-directory: go-libs/llm/gemini
        run: GOWORK=off go test -tags=vcr ./...

  smoke-vico:
    name: Smoke (Vico)
    runs-on: ubuntu-latest
    if: github.event_name == 'pull_request'
    steps:
      - uses: actions/checkout@v4
        with:
          path: talos
      - uses: actions/checkout@v4
        with:
          repository: aleconstancio/vico
          path: vico
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
          cache-dependency-path: "vico/backend/go.sum"
      - name: Wire replace directives
        working-directory: vico/backend
        run: |
          for mod in $(grep -oP 'github\.com/aleconstancio/talos/go-libs/\S+' go.mod | sed 's| //.*||' | sort -u); do
            suffix="${mod#github.com/aleconstancio/talos/}"
            go mod edit -replace "${mod}=../talos/${suffix}"
          done
      - name: Build
        working-directory: vico/backend
        run: go build ./...
      - name: Vet
        working-directory: vico/backend
        run: go vet ./...

  build-go:
    name: Build (Go)
    runs-on: ubuntu-latest
    needs: [test-go]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
          cache-dependency-path: "**/go.sum"
      - name: Build and test apps
        run: |
          cd apps/talos-api && go build ./... && go test -race ./...
          cd ../talos-agentd && go build ./... && go test -race ./...

  docker-build:
    name: Docker Build
    runs-on: ubuntu-latest
    needs: [test-go, lint-go]
    steps:
      - uses: actions/checkout@v4
      - uses: docker/setup-buildx-action@v3
      - name: Build talos-api
        uses: docker/build-push-action@v5
        with:
          context: .
          file: apps/talos-api/Dockerfile
          push: false
          tags: talos-api:${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
      - name: Build talos-agentd
        uses: docker/build-push-action@v5
        with:
          context: .
          file: apps/talos-agentd/Dockerfile
          push: false
          tags: talos-agentd:${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
```

- [ ] **Step 2: Commit**

```bash
git add .github/workflows/ci.yml
git commit -m "ci: remove JS jobs, keep Go-only CI pipeline"
```

---

### Task 5: Clean up Taskfile.yaml

- [ ] **Step 1: Rewrite Taskfile.yaml**

Remove JS-related tasks (`dev:web`, `dev:docs`, `test:js`, `lint:js`, `format:js`, web-related `clean`).

```yaml
version: '3'

vars:
  GOWORK: '{{.ROOT_DIR}}/go.work'

tasks:
  build:
    desc: Build all Go applications
    cmds:
      - cd apps/talos-api && go build ./...
      - cd apps/talos-agentd && go build ./...

  lint:
    desc: Run golangci-lint on all Go modules
    cmds:
      - cd go-libs && go work vendor 2>/dev/null || true
      - golangci-lint run ./...

  format:
    desc: Format all Go code
    cmds:
      - gofmt -w go-libs/
      - goimports -w -local github.com/aleconstancio/talos go-libs/

  check:
    desc: Run go vet on all modules
    cmds:
      - cd go-libs && go vet ./...

  test:
    desc: Run all Go tests
    cmds:
      - task: test:go

  test:go:
    desc: Run Go tests per module (GOWORK=off)
    cmds:
      - for dir in go-libs/agent go-libs/auth go-libs/budget go-libs/compliance go-libs/db go-libs/gateway go-libs/health go-libs/identity go-libs/intelligence go-libs/learning go-libs/llm/gemini go-libs/llm/openrouter go-libs/llm/shared go-libs/llmiface go-libs/resilience go-libs/maat go-libs/memory go-libs/session go-libs/pack go-libs/pack/eval go-libs/persona go-libs/streaming go-libs/testing/vcr go-libs/util/brformat go-libs/util/ctxutil go-libs/util/env go-libs/util/errors go-libs/util/httperror go-libs/util/idgen go-libs/util/middleware go-libs/util/middleware/auth go-libs/util/middleware/logging go-libs/util/middleware/sentry go-libs/util/pagination go-libs/util/retry go-libs/util/sse go-libs/util/timeutil go-libs/util/tracing go-libs/video go-libs/worker apps/talos-api apps/talos-agentd cmd/talos-pack; do echo "=== Testing $$dir ==="; (cd $$dir && GOWORK=off go test -coverprofile=coverage.out -covermode=atomic ./...) || exit 1; done

  vet:
    desc: Run go vet on all Go modules
    cmds:
      - cd go-libs && go vet ./...

  deps:
    desc: Install all dependencies
    cmds:
      - go work sync

  generate:
    desc: Run code generation
    cmds:
      - task: sqlc

  sqlc:
    desc: Generate Go code from SQL queries
    dir: apps/talos-api
    cmds:
      - sqlc generate

  schema:
    desc: Generate JSON schema for agentd config
    cmds:
      - go run ./apps/talos-agentd schema > schema.json

  pack:validate:
    desc: Validate a Talos Domain Pack (defaults to domains/discord-cognitive)
    cmds:
      - go run ./cmd/talos-pack validate {{.CLI_ARGS | default "domains/discord-cognitive"}}

  pack:dump:
    desc: Dump a Talos Domain Pack summary as JSON
    cmds:
      - go run ./cmd/talos-pack dump {{.CLI_ARGS | default "domains/discord-cognitive"}}

  pack:schema:
    desc: Print the pack.yaml JSON Schema
    cmds:
      - go run ./cmd/talos-pack schema

  pack:eval:
    desc: Run a pack's eval fixtures through the static harness
    cmds:
      - go run ./cmd/talos-pack eval {{.CLI_ARGS | default "domains/discord-cognitive"}}

  pack:eval:all:
    desc: Run the eval harness against every reference pack
    cmds:
      - go run ./cmd/talos-pack eval domains/discord-cognitive
      - go run ./cmd/talos-pack eval domains/customer-support
      - go run ./cmd/talos-pack eval domains/sales-assist
      - go run ./cmd/talos-pack eval domains/marketing-research

  test:vcr:
    desc: Run VCR tests (replay mode)
    cmds:
      - go test -tags=vcr ./go-libs/llm/openrouter/...
      - go test -tags=vcr ./go-libs/llm/gemini/...

  test:vcr:record:
    desc: Record new VCR cassettes
    cmds:
      - go test -tags=vcr -record ./go-libs/llm/openrouter/...
      - go test -tags=vcr -record ./go-libs/llm/gemini/...
```

- [ ] **Step 2: Commit**

```bash
git add Taskfile.yaml
git commit -m "chore: remove JS tasks from Taskfile, keep Go-only"
```

---

### Task 6: Clean up lefthook.yml

- [ ] **Step 1: Rewrite lefthook.yml**

```yaml
pre-commit:
  parallel: true
  commands:
    lint:go:
      glob: "*.go"
      run: golangci-lint run --fix
    format:go:
      glob: "*.go"
      run: gofmt -w {staged_files}

commit-msg:
  commands:
    commitlint:
      run: npx @commitlint/cli --edit {1}

pre-push:
  commands:
    lint:go:
      run: golangci-lint run
    test:go:
      run: go test ./go-libs/...
```

- [ ] **Step 2: Commit**

```bash
git add lefthook.yml
git commit -m "chore: remove JS hooks from lefthook"
```

---

### Task 7: Clean up flake.nix

- [ ] **Step 1: Rewrite flake.nix**

```nix
{
  description = "Talos Development Environment";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-24.05";
  };

  outputs = { self, nixpkgs, ... } @ inputs: let
    systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
    forAllSystems = f: builtins.foldl' (acc: system: acc // { ${system} = f system; }) {} systems;
    pkgsFor = system: nixpkgs.legacyPackages.${system};
  in {
    devShells = forAllSystems (system: {
      default = (pkgsFor system).mkShell {
        buildInputs = with pkgsFor system; [
          go
        ];
      };
    });
  };
}
```

- [ ] **Step 2: Commit**

```bash
git add flake.nix
git commit -m "chore: Go-only dev shell, remove bun and nodejs"
```

---

### Task 8: Clean up CONTRIBUTING.md

- [ ] **Step 1: Rewrite CONTRIBUTING.md**

```markdown
# Contributing to Talos

Thank you for your interest in contributing to Talos!

## Development Setup

1. Clone the repository
2. If using Nix + direnv, the dev shell provides Go automatically
3. Run `go work sync` to sync module dependencies

## Code Style

### Go

- Linter: **golangci-lint**
- Run `golangci-lint run ./...` from the `go-libs/` directory
- Follow standard Go conventions (`gofmt`, `goimports`)
- Run `task format` to auto-format

## Testing

```bash
# Run all Go tests
task test

# Run tests for a specific module
cd go-libs/agent && go test ./...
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

- `feat(agent): add debate pipeline support`
- `fix(maat): correct budget allocation for small contexts`
- `docs: add doc.go to all packages`
- `chore: update dependencies`

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
```

- [ ] **Step 2: Commit**

```bash
git add CONTRIBUTING.md
git commit -m "docs: update CONTRIBUTING.md for Go-only development"
```

---

### Task 9: Update README.md

- [ ] **Step 1: Remove frontend section and update quick start**

Edit `README.md`:
- Remove lines 244-288 (frontend section with bindrunes components, composables)
- Remove lines 290-313 (JS development commands: `bun run dev:web`, `bun run dev:docs`)
- Update quick start to remove `bun install` and `bun run dev:web`
- Remove `bun` and `Bun` from prerequisites (line 39-40)
- Update repository structure to remove `apps/talos-web/` and `apps/talos-docs/`

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "docs: remove frontend references from README"
```

---

## Phase 2: Reconcile Session Duplication

### Task 10: Replace go-libs/session with app-local version

- [ ] **Step 1: Write go-libs/session/types.go**

```go
package session

import (
	"time"

	"github.com/aleconstancio/talos/go-libs/llmiface"
)

// Status represents the lifecycle state of a session.
type Status string

const (
	StatusActive    Status = "active"
	StatusCompleted Status = "completed"
	StatusError     Status = "error"
)

// Session represents an agent conversation session with turn history.
type Session struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Turns     []Turn    `json:"turns"`
	Status    Status    `json:"status"`
}

// Turn represents a single message exchange in a session.
type Turn struct {
	ID          string              `json:"id"`
	Role        string              `json:"role"`
	Content     string              `json:"content"`
	ToolCalls   []llmiface.ToolCall   `json:"tool_calls,omitempty"`
	ToolResults []llmiface.ToolResult `json:"tool_results,omitempty"`
	Timestamp   time.Time           `json:"timestamp"`
}
```

- [ ] **Step 2: Write go-libs/session/errors.go**

```go
package session

import "errors"

var (
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionExpired     = errors.New("session expired")
	ErrMaxTurnsExceeded   = errors.New("max turns exceeded")
	ErrUnauthorizedAccess = errors.New("unauthorized access to session")
)
```

- [ ] **Step 3: Write go-libs/session/store.go**

```go
package session

import (
	"context"
	"time"
)

// Store defines the interface for session persistence.
type Store interface {
	Create(ctx context.Context, tenantID string) (*Session, error)
	Get(ctx context.Context, tenantID, sessionID string) (*Session, error)
	List(ctx context.Context, tenantID string) ([]Session, error)
	AddTurn(ctx context.Context, tenantID, sessionID string, turn Turn, maxTurns int) error
	Delete(ctx context.Context, tenantID, sessionID string) error
	UpdateStatus(ctx context.Context, tenantID, sessionID string, status Status) error
	CleanupExpired(ctx context.Context, maxAge time.Duration) (int, error)
}
```

- [ ] **Step 4: Write go-libs/session/memory.go**

```go
package session

import (
	"context"
	"sync"
	"time"

	"github.com/aleconstancio/talos/go-libs/util/idgen"
)

// InMemoryStore is a thread-safe in-memory session store.
type InMemoryStore struct {
	mu       sync.RWMutex
	sessions map[string]map[string]*Session // tenantID -> sessionID -> Session
}

// NewInMemoryStore creates a new in-memory session store.
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		sessions: make(map[string]map[string]*Session),
	}
}

func (s *InMemoryStore) Create(_ context.Context, tenantID string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess := &Session{
		ID:        idgen.NewPrefixedID("sess"),
		TenantID:  tenantID,
		Status:    StatusActive,
		Turns:     []Turn{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if s.sessions[tenantID] == nil {
		s.sessions[tenantID] = make(map[string]*Session)
	}
	s.sessions[tenantID][sess.ID] = sess
	return sess, nil
}

func (s *InMemoryStore) Get(_ context.Context, tenantID, sessionID string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenant, ok := s.sessions[tenantID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	sess, ok := tenant[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	return sess, nil
}

func (s *InMemoryStore) List(_ context.Context, tenantID string) ([]Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenant, ok := s.sessions[tenantID]
	if !ok {
		return []Session{}, nil
	}

	result := make([]Session, 0, len(tenant))
	for _, sess := range tenant {
		result = append(result, *sess)
	}
	return result, nil
}

func (s *InMemoryStore) AddTurn(_ context.Context, tenantID, sessionID string, turn Turn, maxTurns int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenant, ok := s.sessions[tenantID]
	if !ok {
		return ErrSessionNotFound
	}
	sess, ok := tenant[sessionID]
	if !ok {
		return ErrSessionNotFound
	}

	sess.Turns = append(sess.Turns, turn)

	// FIFO eviction: drop oldest turns when exceeding maxTurns
	if maxTurns > 0 && len(sess.Turns) > maxTurns {
		sess.Turns = sess.Turns[len(sess.Turns)-maxTurns:]
	}

	sess.UpdatedAt = time.Now()
	return nil
}

func (s *InMemoryStore) Delete(_ context.Context, tenantID, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenant, ok := s.sessions[tenantID]
	if !ok {
		return ErrSessionNotFound
	}
	if _, ok := tenant[sessionID]; !ok {
		return ErrSessionNotFound
	}
	delete(tenant, sessionID)
	return nil
}

func (s *InMemoryStore) UpdateStatus(_ context.Context, tenantID, sessionID string, status Status) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenant, ok := s.sessions[tenantID]
	if !ok {
		return ErrSessionNotFound
	}
	sess, ok := tenant[sessionID]
	if !ok {
		return ErrSessionNotFound
	}
	sess.Status = status
	sess.UpdatedAt = time.Now()
	return nil
}

func (s *InMemoryStore) CleanupExpired(_ context.Context, maxAge time.Duration) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	removed := 0

	for tenantID, tenant := range s.sessions {
		for sessionID, sess := range tenant {
			if sess.UpdatedAt.Before(cutoff) {
				delete(tenant, sessionID)
				removed++
			}
		}
		if len(tenant) == 0 {
			delete(s.sessions, tenantID)
		}
	}
	return removed, nil
}
```

- [ ] **Step 5: Write go-libs/session/postgres.go**

```go
package session

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// PostgresStore is a PostgreSQL-backed session store.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore creates a new PostgreSQL session store.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

// EnsureSchema creates the required tables if they don't exist.
func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS agent_sessions (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS agent_sessions_turns (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES agent_sessions(id) ON DELETE CASCADE,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			tool_calls JSONB,
			tool_results JSONB,
			timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_agent_sessions_turns_session_id ON agent_sessions_turns(session_id);
		CREATE INDEX IF NOT EXISTS idx_agent_sessions_tenant_id ON agent_sessions(tenant_id);
	`)
	return err
}

func (s *PostgresStore) Create(ctx context.Context, tenantID string) (*Session, error) {
	sess := &Session{
		ID:        fmt.Sprintf("sess_%d", time.Now().UnixNano()),
		TenantID:  tenantID,
		Status:    StatusActive,
		Turns:     []Turn{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO agent_sessions (id, tenant_id, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
		sess.ID, sess.TenantID, sess.Status, sess.CreatedAt, sess.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return sess, nil
}

func (s *PostgresStore) Get(ctx context.Context, tenantID, sessionID string) (*Session, error) {
	sess := &Session{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, tenant_id, status, created_at, updated_at FROM agent_sessions WHERE id = $1 AND tenant_id = $2`,
		sessionID, tenantID,
	).Scan(&sess.ID, &sess.TenantID, &sess.Status, &sess.CreatedAt, &sess.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, role, content, tool_calls, tool_results, timestamp FROM agent_sessions_turns WHERE session_id = $1 ORDER BY timestamp`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("get turns: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var t Turn
		var toolCallsJSON, toolResultsJSON []byte
		if err := rows.Scan(&t.ID, &t.Role, &t.Content, &toolCallsJSON, &toolResultsJSON, &t.Timestamp); err != nil {
			return nil, fmt.Errorf("scan turn: %w", err)
		}
		if toolCallsJSON != nil {
			json.Unmarshal(toolCallsJSON, &t.ToolCalls)
		}
		if toolResultsJSON != nil {
			json.Unmarshal(toolResultsJSON, &t.ToolResults)
		}
		sess.Turns = append(sess.Turns, t)
	}
	return sess, nil
}

func (s *PostgresStore) List(ctx context.Context, tenantID string) ([]Session, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, tenant_id, status, created_at, updated_at FROM agent_sessions WHERE tenant_id = $1 ORDER BY created_at DESC`,
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var sess Session
		if err := rows.Scan(&sess.ID, &sess.TenantID, &sess.Status, &sess.CreatedAt, &sess.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, sess)
	}
	return sessions, nil
}

func (s *PostgresStore) AddTurn(ctx context.Context, tenantID, sessionID string, turn Turn, maxTurns int) error {
	// Verify session exists and belongs to tenant
	var exists bool
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM agent_sessions WHERE id = $1 AND tenant_id = $2)`,
		sessionID, tenantID,
	).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check session: %w", err)
	}
	if !exists {
		return ErrSessionNotFound
	}

	// Insert turn
	toolCallsJSON, _ := json.Marshal(turn.ToolCalls)
	toolResultsJSON, _ := json.Marshal(turn.ToolResults)
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO agent_sessions_turns (id, session_id, role, content, tool_calls, tool_results, timestamp) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		turn.ID, sessionID, turn.Role, turn.Content, toolCallsJSON, toolResultsJSON, turn.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("add turn: %w", err)
	}

	// FIFO eviction if maxTurns exceeded
	if maxTurns > 0 {
		_, err = s.db.ExecContext(ctx,
			`DELETE FROM agent_sessions_turns WHERE session_id = $1 AND id NOT IN (SELECT id FROM agent_sessions_turns WHERE session_id = $1 ORDER BY timestamp DESC LIMIT $2)`,
			sessionID, maxTurns,
		)
		if err != nil {
			return fmt.Errorf("evict turns: %w", err)
		}
	}

	// Update session timestamp
	_, err = s.db.ExecContext(ctx,
		`UPDATE agent_sessions SET updated_at = NOW() WHERE id = $1`,
		sessionID,
	)
	return err
}

func (s *PostgresStore) Delete(ctx context.Context, tenantID, sessionID string) error {
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM agent_sessions WHERE id = $1 AND tenant_id = $2`,
		sessionID, tenantID,
	)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrSessionNotFound
	}
	return nil
}

func (s *PostgresStore) UpdateStatus(ctx context.Context, tenantID, sessionID string, status Status) error {
	result, err := s.db.ExecContext(ctx,
		`UPDATE agent_sessions SET status = $1, updated_at = NOW() WHERE id = $2 AND tenant_id = $3`,
		status, sessionID, tenantID,
	)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrSessionNotFound
	}
	return nil
}

func (s *PostgresStore) CleanupExpired(ctx context.Context, maxAge time.Duration) (int, error) {
	cutoff := time.Now().Add(-maxAge)
	// Delete turns first (FK constraint), then sessions
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM agent_sessions_turns WHERE session_id IN (SELECT id FROM agent_sessions WHERE updated_at < $1)`,
		cutoff,
	)
	if err != nil {
		return 0, fmt.Errorf("cleanup turns: %w", err)
	}
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM agent_sessions WHERE updated_at < $1`,
		cutoff,
	)
	if err != nil {
		return 0, fmt.Errorf("cleanup sessions: %w", err)
	}
	rows, _ := result.RowsAffected()
	return int(rows), nil
}
```

- [ ] **Step 6: Delete apps/talos-agentd/session/ directory**

```bash
rm -rf apps/talos-agentd/session
```

- [ ] **Step 7: Update apps/talos-agentd/ imports**

Search for all imports of `github.com/aleconstancio/talos/apps/talos-agentd/session` and replace with `github.com/aleconstancio/talos/go-libs/session`.

Files to update:
- `apps/talos-agentd/main.go`
- `apps/talos-agentd/service/agent.go`
- `apps/talos-agentd/handler/agent.go`
- `apps/talos-agentd/handler/session.go`

- [ ] **Step 8: Run tests**

```bash
cd go-libs/session && go test ./...
cd apps/talos-agentd && go build ./...
```

Expected: PASS

- [ ] **Step 9: Commit**

```bash
git add -A
git commit -m "refactor(session): consolidate session package into go-libs/session

Replace the simpler go-libs/session with the richer app-local version
from talos-agentd. Adds Status tracking, Role-based turns, tenant
scoping, and FIFO eviction. Delete apps/talos-agentd/session/."
```

---

## Phase 3: Wire Remaining agentd Features

### Task 11: Wire MCP tool registration

- [ ] **Step 1: Read current agent.go around line 150**

Read `apps/talos-agentd/service/agent.go` to find the TODO.

- [ ] **Step 2: Add MCP wiring code**

After the Domain Pack loading section, add MCP initialization:

```go
// Wire MCP tool registration
if cfg.MCP != nil {
    for name, mcpCfg := range cfg.MCP {
        var adapter *gateway.MCPAdapter
        var err error

        switch mcpCfg.Type {
        case "stdio":
            adapter, err = gateway.NewStdioAdapter(mcpCfg.Command, mcpCfg.Args, mcpCfg.Timeout)
        case "http":
            adapter, err = gateway.NewHTTPAdapter(mcpCfg.URL, mcpCfg.Headers, mcpCfg.Timeout)
        case "sse":
            adapter, err = gateway.NewSSEAdapter(mcpCfg.URL, mcpCfg.Headers, mcpCfg.Timeout)
        }

        if err != nil {
            s.logger.Error("failed to create MCP adapter", "name", name, "error", err)
            continue
        }

        tools, err := adapter.RefreshTools()
        if err != nil {
            s.logger.Error("failed to discover MCP tools", "name", name, "error", err)
            continue
        }

        for _, tool := range tools {
            s.toolRegistry.Register(tool)
            s.logger.Info("registered MCP tool", "name", tool.Name, "server", name)
        }
    }
}
```

- [ ] **Step 3: Verify build**

```bash
cd apps/talos-agentd && go build ./...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add apps/talos-agentd/service/agent.go
git commit -m "feat(agentd): wire MCP tool registration at startup

Resolve TODO: MCP adapters are created from config, tools are discovered
and registered with the gateway tool registry."
```

---

### Task 12: Wire Domain Pack loading

- [ ] **Step 1: Add pack flag to config**

In `apps/talos-agentd/main.go`, add pack path to config and wire at startup:

```go
// After session store initialization, before agent service
if cfg.PackPath != "" {
    loadedPack, err := pack.Load(cfg.PackPath)
    if err != nil {
        log.Error("failed to load domain pack", "path", cfg.PackPath, "error", err)
    } else {
        log.Info("loaded domain pack", "name", loadedPack.Name)
        agentSvc.WithPackPersona(loadedPack.Persona)
        // Wire pack tools
        for _, tool := range loadedPack.Tools {
            toolRegistry.Register(tool)
        }
        // Wire pack blueprint
        if loadedPack.Blueprint != nil {
            agentSvc.WithBlueprint(loadedPack.Blueprint)
        }
    }
}
```

- [ ] **Step 2: Add PackPath to config struct**

In the config file, add `PackPath` field:

```go
type Config struct {
    // ... existing fields ...
    PackPath string `json:"pack_path" env:"TALOS_PACK"`
}
```

- [ ] **Step 3: Verify build**

```bash
cd apps/talos-agentd && go build ./...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add apps/talos-agentd/
git commit -m "feat(agentd): wire Domain Pack loading at startup

Load pack from --pack flag or TALOS_PACK env var. Wire persona, tools,
and blueprint into the agent pipeline."
```

---

## Phase 4: Library Quality Polish

### Task 13: Add tests for go-libs/streaming

- [ ] **Step 1: Create go-libs/streaming/adapter_test.go**

```go
package streaming

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/aleconstancio/talos/go-libs/llmiface"
)

func TestChunkAdapter(t *testing.T) {
adapter := ChunkAdapter()

chunk := llmiface.StreamChunk{
    Content:      "hello",
    FinishReason: "stop",
}

event := adapter(chunk)

if event.Event != "chunk" {
    t.Errorf("expected event type 'chunk', got %q", event.Event)
}

chunkEvent, ok := event.Data.(ChunkEvent)
if !ok {
    t.Fatal("expected ChunkEvent data")
}
if chunkEvent.Content != "hello" {
    t.Errorf("expected content 'hello', got %q", chunkEvent.Content)
}
if chunkEvent.FinishReason != "stop" {
    t.Errorf("expected finish_reason 'stop', got %q", chunkEvent.FinishReason)
}
}

func TestStreamToSSE(t *testing.T) {
chunks := []llmiface.StreamChunk{
    {Content: "hello"},
    {Content: " world"},
    {FinishReason: "stop"},
}

adapter := ChunkAdapter()
buf := &bytes.Buffer{}
w := httptest.NewRecorder()

err := StreamToSSE(w, chunks, adapter)
if err != nil {
    t.Fatalf("unexpected error: %v", err)
}

body := w.Body.String()
if !contains(body, "data: ") {
    t.Error("expected SSE data lines")
}
if !contains(body, "hello") {
    t.Error("expected 'hello' in output")
}
}

func contains(s, substr string) bool {
return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
for i := 0; i <= len(s)-len(substr); i++ {
    if s[i:i+len(substr)] == substr {
        return true
    }
}
return false
}
```

- [ ] **Step 2: Run tests**

```bash
cd go-libs/streaming && go test ./...
```

Expected: PASS

- [ ] **Step 3: Commit**

```bash
git add go-libs/streaming/adapter_test.go
git commit -m "test(streaming): add adapter and SSE output tests"
```

---

### Task 14: Add tests for go-libs/health

- [ ] **Step 1: Create go-libs/health/health_test.go**

```go
package health

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestDBChecker_Ping(t *testing.T) {
checker := &DBChecker{DB: nil}
err := checker.Ping(context.Background())
if err == nil {
    t.Error("expected error with nil DB")
}
}

func TestDBChecker_PingWithMock(t *testing.T) {
// DBChecker should return error when DB.PingContext fails
checker := &DBChecker{DB: nil}
err := checker.Ping(context.Background())
if err == nil {
    t.Error("expected error")
}
}

func TestCheckerInterface(t *testing.T) {
var _ Checker = (*DBChecker)(nil)
}
```

- [ ] **Step 2: Run tests**

```bash
cd go-libs/health && go test ./...
```

Expected: PASS

- [ ] **Step 3: Commit**

```bash
git add go-libs/health/health_test.go
git commit -m "test(health): add basic checker tests"
```

---

### Task 15: Add tests for go-libs/budget

- [ ] **Step 1: Create go-libs/budget/memory_test.go**

```go
package budget

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryTracker_RecordTurn(t *testing.T) {
tracker := NewInMemoryTracker()

err := tracker.RecordTurn(context.Background(), &TokenCost{
    TurnID:      "turn_1",
    TenantID:    "tenant_1",
    Model:       "gpt-4o",
    InputTokens: 100,
    OutputTokens: 50,
    CostUSD:     0.005,
    Timestamp:   time.Now(),
})
if err != nil {
    t.Fatalf("unexpected error: %v", err)
}
}

func TestInMemoryTracker_GetTenantCost(t *testing.T) {
tracker := NewInMemoryTracker()

tracker.RecordTurn(context.Background(), &TokenCost{
    TurnID:   "turn_1",
    TenantID: "tenant_1",
    CostUSD:  0.01,
    Timestamp: time.Now(),
})
tracker.RecordTurn(context.Background(), &TokenCost{
    TurnID:   "turn_2",
    TenantID: "tenant_1",
    CostUSD:  0.02,
    Timestamp: time.Now(),
})

cost, err := tracker.GetTenantCost(context.Background(), "tenant_1")
if err != nil {
    t.Fatalf("unexpected error: %v", err)
}
if cost != 0.03 {
    t.Errorf("expected 0.03, got %f", cost)
}
}

func TestInMemoryTracker_CheckBudget(t *testing.T) {
tracker := NewInMemoryTracker()

tracker.SetBudget(context.Background(), &BudgetLimit{
    Key:        "tenant_1",
    MaxCostUSD: 0.05,
    Period:     time.Hour,
})

tracker.RecordTurn(context.Background(), &TokenCost{
    TurnID:   "turn_1",
    TenantID: "tenant_1",
    CostUSD:  0.03,
    Timestamp: time.Now(),
})

status, err := tracker.CheckBudget(context.Background(), "tenant_1")
if err != nil {
    t.Fatalf("unexpected error: %v", err)
}
if status.Exceeded {
    t.Error("budget should not be exceeded at 0.03/0.05")
}
if !status.AlertFired {
    t.Error("alert should fire at 60% (0.03/0.05)")
}
}
```

- [ ] **Step 2: Run tests**

```bash
cd go-libs/budget && go test ./...
```

Expected: PASS

- [ ] **Step 3: Commit**

```bash
git add go-libs/budget/memory_test.go
git commit -m "test(budget): add InMemoryTracker tests for cost recording and budget checks"
```

---

### Task 16: Fix gateway/repositories.go domain leaking

- [ ] **Step 1: Create go-libs/gateway/repository/repository.go**

Move repository interfaces from `gateway/repositories.go` to a new subpackage:

```go
package repository

import (
	"context"
	"time"

	"github.com/aleconstancio/talos/go-libs/memory"
	"github.com/aleconstancio/talos/go-libs/gateway"
)

// MemoryRepository provides access to memory capsules.
type MemoryRepository interface {
	GetActiveMemoryCapsulesByDate(ctx context.Context, channelID string, since time.Time) ([]memory.MemoryUnit, error)
	SearchPastCapsules(ctx context.Context, channelID string, query string, limit int) ([]memory.MemoryUnit, error)
}

// WorkingMessageRepository manages in-flight conversation messages.
type WorkingMessageRepository interface {
	GetWorkingMessagesByRowRange(ctx context.Context, channelID string, start, end int) ([]gateway.WorkingMessage, error)
	GetLatestWorkingMessageByChannel(ctx context.Context, channelID string) (*gateway.WorkingMessage, error)
	SaveWorkingMessage(ctx context.Context, msg *gateway.WorkingMessage) error
}

// StateRepository persists gateway state.
type StateRepository interface {
	GetGatewayState(ctx context.Context, channelID string) (*gateway.GatewayState, error)
	UpsertGatewayState(ctx context.Context, state *gateway.GatewayState) error
}

// ConfigRepository provides access to gateway configuration.
type ConfigRepository interface {
	GetConfig(ctx context.Context) (map[string]any, error)
}

// BudgetRepository logs budget events.
type BudgetRepository interface {
	LogBudgetEvent(ctx context.Context, tenantID string, costUSD float64, model string) error
}

// TurnRepository manages pending turns.
type TurnRepository interface {
	SavePendingTurn(ctx context.Context, turn *gateway.PendingTurn) error
	GetPendingTurns(ctx context.Context, channelID string) ([]gateway.PendingTurn, error)
	DeletePendingTurn(ctx context.Context, turnID string) error
	UpdatePendingTurnStatus(ctx context.Context, turnID string, status string) error
}

// ProfileRepository provides access to member profiles.
type ProfileRepository interface {
	GetMemberProfiles(ctx context.Context, guildID string) ([]gateway.MemberProfile, error)
}
```

- [ ] **Step 2: Delete go-libs/gateway/repositories.go**

```bash
rm go-libs/gateway/repositories.go
```

- [ ] **Step 3: Update imports in consuming code**

Search for imports of `gateway.MemoryRepository`, `gateway.StateRepository`, etc. and update to `repository.MemoryRepository`, etc.

- [ ] **Step 4: Verify build**

```bash
cd go-libs/gateway && go build ./...
cd apps/talos-agentd && go build ./...
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "refactor(gateway): extract repository interfaces to gateway/repository subpackage

Decouple generic gateway from domain-specific data access concerns."
```

---

### Task 17: Fix agent/debate.go Portuguese strings

- [ ] **Step 1: Replace Portuguese JSON tags**

In `go-libs/agent/debate.go`, change:

```go
type AnalystOutput struct {
	TipoAto            string  `json:"tipo_ato"`
	Evidencia          string  `json:"evidencia"`
	ContextoSuficiente bool    `json:"contexto_suficiente"`
	Justificativa      string  `json:"justificativa"`
	Confianca          float64 `json:"confianca"`
}
```

To:

```go
type AnalystOutput struct {
	ActType            string  `json:"act_type"`
	Evidence           string  `json:"evidence"`
	ContextSufficient  bool    `json:"context_sufficient"`
	Justification      string  `json:"justification"`
	Confidence         float64 `json:"confidence"`
}
```

And:

```go
type CriticOutput struct {
	Aprovado         bool     `json:"aprovado"`
	Divergencias     []string `json:"divergencias"`
	CriticaDetalhada string   `json:"critica_detalhada"`
	Sugestoes        string   `json:"sugestoes"`
}
```

To:

```go
type CriticOutput struct {
	Approved      bool     `json:"approved"`
	Divergences   []string `json:"divergences"`
	DetailedCritique string `json:"detailed_critique"`
	Suggestions   string   `json:"suggestions"`
}
```

- [ ] **Step 2: Update all references**

Search for `TipoAto`, `Evidencia`, `ContextoSuficiente`, `Justificativa`, `Confianca`, `Aprovado`, `Divergencias`, `CriticaDetalhada`, `Sugestoes` across the codebase and update to English equivalents.

- [ ] **Step 3: Run tests**

```bash
cd go-libs/agent && go test ./...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add go-libs/agent/debate.go
git commit -m "refactor(agent): replace Portuguese debate output fields with English

Change JSON tags from Brazilian Portuguese to English for consistency
in the library API."
```

---

### Task 18: Fix video/client.go double-close bug

- [ ] **Step 1: Fix StreamProgress error path**

In `go-libs/video/client.go`, the error path reads after close. Fix:

```go
if resp.StatusCode != http.StatusOK {
    bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
    resp.Body.Close()
    return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(bodyBytes))
}
```

- [ ] **Step 2: Run tests**

```bash
cd go-libs/video && go test ./...
```

Expected: PASS

- [ ] **Step 3: Commit**

```bash
git add go-libs/video/client.go
git commit -m "fix(video): read response body before closing in StreamProgress error path"
```

---

### Task 19: Add doc.go files to all packages

- [ ] **Step 1: Create doc.go files**

For each package, create a `doc.go` with a brief description. Example for `go-libs/agent/doc.go`:

```go
// Package agent provides a 7-stage pipeline orchestrator for building
// LLM-powered agents with routing, retry, checkpointing, and debate support.
package agent
```

Repeat for all 23+ packages with appropriate descriptions:
- auth: JWT + bcrypt password hashing
- budget: Cost tracking and budget enforcement
- compliance: PII anonymization and grounding validation
- db: Database connectivity, migrations, and test helpers
- gateway: LLM gateway with tool system, registry, and MCP adapter
- health: Health check interfaces for service dependencies
- identity: Event-sourced participant identity tracking
- intelligence: Keyword-based content classification
- learning: Learning executor with observation pipeline
- llm/gemini: Google Gemini LLM provider implementation
- llm/openrouter: OpenRouter LLM provider implementation
- llm/shared: Shared HTTP utilities and VCR test framework
- llmiface: Platform-agnostic LLM client interface and provider registry
- maat: Budgeted context assembly engine (MMU)
- memory: Episodic and semantic memory with compilation and decay
- pack: Domain Pack loader for YAML-based agent configuration
- pack/eval: Static evaluation harness for Domain Packs
- persona: Identity profiles, style overlays, and resolver
- resilience: Rate limiting and circuit breaker patterns
- session: Agent conversation session management with turn history
- streaming: SSE streaming adapters for LLM and pipeline events
- testing/vcr: VCR test framework for recording/replaying HTTP cassettes
- video: Video generation client with async task support
- worker: Event-driven worker pattern with routing and backlog
- util/brformat: Brazilian date and number formatting
- util/ctxutil: Context propagation utilities
- util/env: Typed environment variable access
- util/errors: Structured error wrapping with Op + Msg + Err
- util/httperror: HTTP error response helpers
- util/idgen: Prefixed ID generation
- util/middleware: HTTP middleware collection
- util/middleware/auth: JWT authentication middleware
- util/middleware/logging: Request logging middleware
- util/middleware/sentry: Sentry error reporting middleware
- util/pagination: Pagination helpers
- util/retry: Retry with exponential backoff
- util/sse: Server-Sent Events utilities
- util/timeutil: Time zone and formatting utilities
- util/tracing: OpenTelemetry tracing helpers

- [ ] **Step 2: Verify all files created**

```bash
find go-libs -name "doc.go" | wc -l
# Expected: 40+
```

- [ ] **Step 3: Commit**

```bash
git add go-libs/*/doc.go go-libs/*/*/doc.go
git commit -m "docs: add doc.go to all Go packages for godoc coverage"
```

---

## Phase 5: Verification

### Task 20: Run full test suite

- [ ] **Step 1: Run all Go tests**

```bash
task test
```

Expected: All tests PASS

- [ ] **Step 2: Run lint**

```bash
task lint
```

Expected: No errors

- [ ] **Step 3: Build all apps**

```bash
task build
```

Expected: Build succeeds

- [ ] **Step 4: Final commit if any fixes needed**

```bash
git add -A
git commit -m "chore: final verification fixes"
```

---

## Success Criteria

1. `apps/talos-web/` and `apps/talos-docs/` are deleted
2. `go-libs/session` is the canonical session package (app-local removed)
3. agentd wires MCP tools at startup (TODO resolved)
4. agentd loads Domain Packs at startup
5. `go-libs/streaming`, `go-libs/health`, `go-libs/budget` have tests
6. All 23+ packages have `doc.go` files
7. `gateway/repositories.go` is extracted to `gateway/repository/`
8. CI runs without JS jobs
9. `task test` passes
10. `task lint` passes
