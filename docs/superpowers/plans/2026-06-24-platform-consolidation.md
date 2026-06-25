# Talos Platform Consolidation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Consolidate the Talos platform by fixing package name mismatches, resolving architectural boundary violations, cleaning up ghost directories, deduplicating code, standardizing the API, and synchronizing documentation.

**Architecture:** Bottom-up restructuring starting with package naming, then boundary violations, then cleanup, API standardization, and finally documentation. Each phase is independently valuable and revertible.

**Tech Stack:** Go 1.26+, chi router, OpenAPI 3.0, Svelte 5 (frontend)

---

## Phase 1: Package Name Fixes

### Task 1.1: Rename `engine/classify` → `engine/intelligence`

**Files:**
- Rename: `engine/classify/` → `engine/intelligence/`
- Modify: 11 files that import `github.com/aleconstancio/talos/engine/classify`

- [ ] **Step 1: Rename the directory**

```bash
git mv engine/classify engine/intelligence
```

- [ ] **Step 2: Update imports in `engine/core/agent/` files**

Update these files to use new import path:
- `engine/core/agent/types.go`
- `engine/core/agent/interfaces.go`
- `engine/core/agent/state.go`
- `engine/core/agent/intelligence_adapter.go`
- `engine/core/agent/defaults.go`
- `engine/core/agent/routing_test.go`
- `engine/core/agent/defaults_test.go`
- `engine/core/agent/pipeline_bench_test.go`
- `engine/core/agent/agent_test.go`
- `engine/core/agent/checkpoint_test.go`

Replace in all files:
```go
// Old
"github.com/aleconstancio/talos/engine/classify"

// New
"github.com/aleconstancio/talos/engine/intelligence"
```

- [ ] **Step 3: Update import in `extensions/packs/eval/eval.go`**

```go
// Old
"github.com/aleconstancio/talos/engine/classify"

// New
"github.com/aleconstancio/talos/engine/intelligence"
```

- [ ] **Step 4: Run tests to verify**

```bash
task test -- ./engine/intelligence/... ./engine/core/agent/... ./extensions/packs/eval/...
```

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "refactor: rename engine/classify to engine/intelligence to match package name"
```

---

### Task 1.2: Rename `engine/core/context` → `engine/core/maat`

**Files:**
- Rename: `engine/core/context/` → `engine/core/maat/`
- Modify: 23 files that import `github.com/aleconstancio/talos/engine/core/context`

- [ ] **Step 1: Rename the directory**

```bash
git mv engine/core/context engine/core/maat
```

- [ ] **Step 2: Update imports in `engine/core/agent/` files**

Update these files to use new import path:
- `engine/core/agent/types.go`
- `engine/core/agent/interfaces.go`
- `engine/core/agent/state.go`
- `engine/core/agent/defaults.go`
- `engine/core/agent/debate.go`
- `engine/core/agent/gater_structured.go`
- `engine/core/agent/routing_test.go`
- `engine/core/agent/defaults_test.go`
- `engine/core/agent/pipeline_bench_test.go`
- `engine/core/agent/debate_test.go`
- `engine/core/agent/agent_test.go`
- `engine/core/agent/orchestrate/helpers_test.go`

Replace in all files:
```go
// Old
"github.com/aleconstancio/talos/engine/core/context"

// New
"github.com/aleconstancio/talos/engine/core/maat"
```

- [ ] **Step 3: Update imports in `cmd/talos/pack.go`**

```go
// Old
maat "github.com/aleconstancio/talos/engine/core/context"

// New
"github.com/aleconstancio/talos/engine/core/maat"
```

(Remove the `maat` alias since package name now matches)

- [ ] **Step 4: Update imports in `talos/server.go`**

```go
// Old
maat "github.com/aleconstancio/talos/engine/core/context"

// New
"github.com/aleconstancio/talos/engine/core/maat"
```

- [ ] **Step 5: Update imports in `talos/config.go` and `talos/options.go`**

```go
// Old
"github.com/aleconstancio/talos/engine/core/context/compact"

// New
"github.com/aleconstancio/talos/engine/core/maat/compact"
```

- [ ] **Step 6: Update imports in `extensions/packs/` files**

Update these files:
- `extensions/packs/eval/eval.go`
- `extensions/packs/pack.go`

```go
// Old
"github.com/aleconstancio/talos/engine/core/context"

// New
"github.com/aleconstancio/talos/engine/core/maat"
```

- [ ] **Step 7: Update imports in `cmd/talos-pack/main.go`**

```go
// Old
"github.com/aleconstancio/talos/engine/core/context"

// New
"github.com/aleconstancio/talos/engine/core/maat"
```

- [ ] **Step 8: Update imports in `apps/talos-agentd/` files**

Update these files:
- `apps/talos-agentd/main.go`
- `apps/talos-agentd/service/agent.go`
- `apps/talos-agentd/service/agent_test.go`
- `apps/talos-agentd/service/pipeline.go`

```go
// Old
"github.com/aleconstancio/talos/engine/core/context"

// New
"github.com/aleconstancio/talos/engine/core/maat"
```

- [ ] **Step 9: Update documentation reference in `docs/architecture.md`**

Update line 180 to use new import path.

- [ ] **Step 10: Run tests to verify**

```bash
task test -- ./engine/core/maat/... ./engine/core/agent/... ./talos/... ./cmd/... ./extensions/packs/... ./apps/talos-agentd/...
```

- [ ] **Step 11: Commit**

```bash
git add -A
git commit -m "refactor: rename engine/core/context to engine/core/maat to match package name"
```

---

### Task 1.3: Rename `behavior/persona` → `behavior/minotaur`

**Files:**
- Rename: `behavior/persona/` → `behavior/minotaur/`
- Modify: 24 files that import `github.com/aleconstancio/talos/behavior/persona`

- [ ] **Step 1: Rename the directory**

```bash
git mv behavior/persona behavior/minotaur
```

- [ ] **Step 2: Update imports in `engine/core/agent/` files**

Update these files to use new import path:
- `engine/core/agent/types.go`
- `engine/core/agent/interfaces.go`
- `engine/core/agent/state.go`
- `engine/core/agent/defaults.go`
- `engine/core/agent/debate.go`
- `engine/core/agent/gater_structured.go`
- `engine/core/agent/defaults_test.go`
- `engine/core/agent/pipeline_bench_test.go`
- `engine/core/agent/agent_test.go`
- `engine/core/agent/orchestrate/helpers_test.go`

Replace in all files:
```go
// Old
"github.com/aleconstancio/talos/behavior/persona"

// New
"github.com/aleconstancio/talos/behavior/minotaur"
```

- [ ] **Step 3: Update imports in `cmd/talos/pack.go`**

```go
// Old
minotaur "github.com/aleconstancio/talos/behavior/persona"

// New
"github.com/aleconstancio/talos/behavior/minotaur"
```

- [ ] **Step 4: Update imports in `talos/server.go`**

```go
// Old
minotaur "github.com/aleconstancio/talos/behavior/persona"

// New
"github.com/aleconstancio/talos/behavior/minotaur"
```

- [ ] **Step 5: Update imports in `cmd/talos-pack/main.go`**

```go
// Old
"github.com/aleconstancio/talos/behavior/persona"

// New
"github.com/aleconstancio/talos/behavior/minotaur"
```

- [ ] **Step 6: Update imports in `extensions/packs/` files**

Update these files:
- `extensions/packs/persona.go`
- `extensions/packs/eval/eval.go`
- `extensions/packs/pack.go`

```go
// Old
"github.com/aleconstancio/talos/behavior/persona"

// New
"github.com/aleconstancio/talos/behavior/minotaur"
```

- [ ] **Step 7: Update imports in `behavior/learning/` files**

Update these files:
- `behavior/learning/learning.go`
- `behavior/learning/store.go`
- `behavior/learning/persona.go`
- `behavior/learning/learning_test.go`
- `behavior/learning/integration_test.go`

```go
// Old
"github.com/aleconstancio/talos/behavior/persona"

// New
"github.com/aleconstancio/talos/behavior/minotaur"
```

- [ ] **Step 8: Update imports in `apps/talos-agentd/` files**

Update these files:
- `apps/talos-agentd/main.go`
- `apps/talos-agentd/service/agent.go`
- `apps/talos-agentd/service/pipeline.go`

```go
// Old
"github.com/aleconstancio/talos/behavior/persona"

// New
"github.com/aleconstancio/talos/behavior/minotaur"
```

- [ ] **Step 9: Run tests to verify**

```bash
task test -- ./behavior/minotaur/... ./engine/core/agent/... ./behavior/learning/... ./extensions/packs/... ./apps/talos-agentd/...
```

- [ ] **Step 10: Commit**

```bash
git add -A
git commit -m "refactor: rename behavior/persona to behavior/minotaur to match package name"
```

---

## Phase 2: Boundary Violation Resolution

### Task 2.1: Extract Compliance Interface

**Files:**
- Create: `engine/core/compliance/interfaces.go`
- Modify: `engine/core/maat/step_anonymize.go`
- Modify: `extensions/compliance/anonymizer.go`

- [ ] **Step 1: Create compliance interface package**

Create `engine/core/compliance/interfaces.go`:
```go
package compliance

import "context"

// Anonymizer anonymizes PII in text content
type Anonymizer interface {
    Anonymize(ctx context.Context, text string) (string, error)
}

// Validator validates that responses are grounded in context
type Validator interface {
    ValidateGrounding(ctx context.Context, response string, context []string) (bool, error)
}
```

- [ ] **Step 2: Update `engine/core/maat/step_anonymize.go`**

Replace direct import of `extensions/compliance` with interface usage.

- [ ] **Step 3: Update `extensions/compliance/anonymizer.go`**

Ensure `Anonymizer` struct implements the `compliance.Anonymizer` interface.

- [ ] **Step 4: Update `engine/core/maat/` to accept compliance via options**

Add `WithAnonymizer(compliance.Anonymizer)` option to the engine.

- [ ] **Step 5: Update `apps/talos-agentd/` to wire compliance**

Pass the compliance implementation when creating the maat engine.

- [ ] **Step 6: Run tests**

```bash
task test -- ./engine/core/compliance/... ./engine/core/maat/... ./extensions/compliance/...
```

- [ ] **Step 7: Commit**

```bash
git add -A
git commit -m "refactor: extract compliance interface to resolve core→extension dependency"
```

---

### Task 2.2: Extract Persona Interface

**Files:**
- Create: `engine/core/persona/interfaces.go`
- Modify: `engine/core/agent/` files that use persona types
- Modify: `behavior/minotaur/resolver.go`

- [ ] **Step 1: Create persona interface package**

Create `engine/core/persona/interfaces.go`:
```go
package persona

import "context"

// ResolvedPersona represents a resolved persona with all overlays applied
type ResolvedPersona struct {
    ID          string
    Name        string
    SystemPrompt string
    Style       map[string]interface{}
}

// Resolver resolves a persona for a given context
type Resolver interface {
    Resolve(ctx context.Context, participantID string, context map[string]interface{}) (*ResolvedPersona, error)
}
```

- [ ] **Step 2: Update `engine/core/agent/` to use persona interface**

Replace direct import of `behavior/minotaur` with `engine/core/persona` interface.

- [ ] **Step 3: Update `behavior/minotaur/resolver.go`**

Ensure `Resolver` struct implements the `persona.Resolver` interface.

- [ ] **Step 4: Update `apps/talos-agentd/` to wire persona**

Pass the persona implementation when creating the agent pipeline.

- [ ] **Step 5: Run tests**

```bash
task test -- ./engine/core/persona/... ./engine/core/agent/... ./behavior/minotaur/...
```

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "refactor: extract persona interface to resolve core→behavior dependency"
```

---

## Phase 3: Ghost Directory Cleanup

### Task 3.1: Remove Empty `util/middleware/`

**Files:**
- Delete: `util/middleware/doc.go`
- Delete: `util/middleware/README.md`

- [ ] **Step 1: Remove the empty directory**

```bash
git rm -r util/middleware/
```

- [ ] **Step 2: Commit**

```bash
git add -A
git commit -m "chore: remove empty util/middleware directory (all code in minos)"
```

---

### Task 3.2: Move `util/vcr/` to `engine/providers/shared/vcr/`

**Files:**
- Rename: `util/vcr/` → `engine/providers/shared/vcr/`
- Modify: Files that import `github.com/aleconstancio/talos/util/vcr`

- [ ] **Step 1: Move the directory**

```bash
mkdir -p engine/providers/shared/
git mv util/vcr engine/providers/shared/vcr
```

- [ ] **Step 2: Update all imports**

Find and update all files importing `github.com/aleconstancio/talos/util/vcr` to use `github.com/aleconstancio/talos/engine/providers/shared/vcr`.

- [ ] **Step 3: Run tests**

```bash
task test -- ./engine/providers/...
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "refactor: move util/vcr to engine/providers/shared/vcr for logical grouping"
```

---

## Phase 4: Pack CLI Deduplication

### Task 4.1: Create Shared Pack CLI Package

**Files:**
- Create: `extensions/packs/cli/cli.go`
- Modify: `cmd/talos/pack.go`
- Modify: `cmd/talos-pack/main.go`

- [ ] **Step 1: Create shared CLI package**

Create `extensions/packs/cli/cli.go` with shared types and functions extracted from both binaries.

- [ ] **Step 2: Update `cmd/talos/pack.go`**

Replace local implementations with imports from `extensions/packs/cli`.

- [ ] **Step 3: Update `cmd/talos-pack/main.go`**

Replace local implementations with imports from `extensions/packs/cli`.

- [ ] **Step 4: Run tests**

```bash
task test -- ./cmd/talos/... ./cmd/talos-pack/... ./extensions/packs/cli/...
```

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "refactor: extract shared pack CLI to eliminate code duplication"
```

---

## Phase 5: API Structure Standardization

### Task 5.1: Create New Route Structure

**Files:**
- Modify: `apps/talos-agentd/main.go`
- Modify: `apps/talos-agentd/handlers.go`

- [ ] **Step 1: Update router configuration**

Update `apps/talos-agentd/main.go` to use new route structure with `/v1/agents/{agent_id}/` prefix.

- [ ] **Step 2: Add agent_id path parameter extraction**

Update handlers to extract `agent_id` from path.

- [ ] **Step 3: Maintain backward compatibility**

Keep old endpoints with deprecation headers during transition.

- [ ] **Step 4: Run tests**

```bash
task test -- ./apps/talos-agentd/...
```

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: standardize API routes with /v1/agents/{agent_id}/ prefix"
```

---

## Phase 6: Typed Request/Response Structs

### Task 6.1: Create API Types

**Files:**
- Create: `apps/talos-agentd/api/types.go`

- [ ] **Step 1: Create request/response types**

Create `apps/talos-agentd/api/types.go` with all typed structs.

- [ ] **Step 2: Update handlers to use typed structs**

Replace raw `interface{}` with typed request/response structs.

- [ ] **Step 3: Add validation tags**

Add validation tags to request types.

- [ ] **Step 4: Run tests**

```bash
task test -- ./apps/talos-agentd/...
```

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: add typed request/response structs for API contracts"
```

---

## Phase 7: Error Response Standardization

### Task 7.1: Create Error Types

**Files:**
- Create: `apps/talos-agentd/api/errors.go`

- [ ] **Step 1: Create error response types**

Create `apps/talos-agentd/api/errors.go` with standardized error codes and responses.

- [ ] **Step 2: Update handlers to use standardized errors**

Replace ad-hoc error responses with standardized error types.

- [ ] **Step 3: Run tests**

```bash
task test -- ./apps/talos-agentd/...
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "feat: standardize API error responses with error codes"
```

---

## Phase 8: OpenAPI Specification

### Task 8.1: Create OpenAPI Spec

**Files:**
- Create: `docs/openapi.yaml`

- [ ] **Step 1: Create OpenAPI specification**

Create `docs/openapi.yaml` documenting all endpoints.

- [ ] **Step 2: Add examples**

Include request/response examples for common workflows.

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "docs: add OpenAPI specification for REST API"
```

---

## Phase 9: Documentation Updates

### Task 9.1: Fix README.md Structure

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Update Repository Structure**

Rewrite the Repository Structure section with correct paths.

- [ ] **Step 2: Update Go Libraries table**

Update import paths in the Go Libraries table.

- [ ] **Step 3: Add missing documentation**

Document `talos/`, `security/`, `examples/`.

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "docs: fix README.md repository structure to match actual layout"
```

---

### Task 9.2: Update Architecture Documentation

**Files:**
- Modify: `docs/architecture.md`

- [ ] **Step 1: Update architecture doc**

Update `docs/architecture.md` with actual structure and new package paths.

- [ ] **Step 2: Document SDK package**

Add documentation for `talos/` SDK package.

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "docs: update architecture documentation to reflect current structure"
```

---

### Task 9.3: Update AGENTS.md

**Files:**
- Modify: `.agent/AGENTS.md`

- [ ] **Step 1: Update module list**

Update module list to match actual structure.

- [ ] **Step 2: Remove outdated references**

Remove references to moved packages.

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "docs: update AGENTS.md to reflect current module structure"
```

---

## Verification

After all tasks are complete:

- [ ] **Run full test suite**

```bash
task test
```

- [ ] **Run lint**

```bash
task lint
```

- [ ] **Verify no import cycles**

```bash
go vet ./...
```

- [ ] **Update consumers (Maze/Vico)**

Notify external consumers of breaking changes.
