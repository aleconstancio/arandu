# Thoth Framework — Plan 1: Module Consolidation & Directory Restructuring

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Consolidate 44 Go modules into a single `github.com/aleconstancio/thoth` module with domain-driven directory structure.

**Architecture:** Move all packages from `go-libs/` into a new directory structure (`core/`, `providers/`, `memory/`, `persona/`, `session/`, `packs/`, `infra/`, `util/`), create a single `go.mod` at the root, and update all 2,014 Go files' import paths.

**Tech Stack:** Go 1.26, go mod, goimports

---

## File Structure

### New Directory Layout
```
thoth/
├── go.mod                          # Single module (NEW)
├── go.sum                          # Single dependency list (NEW)
├── core/                           # The engine
│   ├── agent/                      # from go-libs/agent/
│   ├── context/                    # from go-libs/maat/
│   └── gateway/                    # from go-libs/gateway/
├── providers/                      # LLM implementations
│   ├── llmiface/                   # from go-libs/llmiface/
│   ├── openrouter/                 # from go-libs/llm/openrouter/
│   ├── gemini/                     # from go-libs/llm/gemini/
│   └── shared/                     # from go-libs/llm/shared/
├── memory/                         # Memory system
├── identity/                       # Identity tracking
├── persona/                        # Persona system (from minotaur)
├── session/                        # Session management
├── learning/                       # Learning system
├── classify/                       # Classification (from intelligence)
├── compliance/                     # PII/compliance
├── packs/                          # Domain Packs (from pack + domains/)
│   ├── eval/                       # from go-libs/pack/eval/
│   └── reference/                  # from domains/
├── infra/                          # Infrastructure
│   ├── db/
│   ├── auth/
│   ├── worker/
│   ├── health/
│   ├── budget/
│   ├── resilience/
│   └── streaming/
├── util/                           # Shared utilities
│   ├── errors/
│   ├── middleware/
│   │   ├── auth/
│   │   ├── logging/
│   │   ├── sentry/
│   │   ├── cors/
│   │   ├── ratelimit/
│   │   ├── rbac/
│   │   └── security/
│   ├── idgen/
│   ├── timeutil/
│   ├── ctxutil/
│   ├── env/
│   ├── sse/
│   ├── retry/
│   ├── tracing/
│   ├── brformat/
│   ├── httperror/
│   ├── pagination/
│   └── vcr/                        # from go-libs/testing/vcr/
├── video/                          # Video generation
├── apps/                           # Reference applications
│   ├── thoth-api/
│   └── thoth-agentd/
├── cmd/thoth-pack/                 # CLI (unchanged for now)
├── templates/starter/
└── docs/
```

### Files to Delete
```
go.work
go.work.sum
go-libs/*/go.mod          (23 files)
go-libs/*/*/go.mod        (20 files)
apps/thoth-agentd/go.mod
apps/thoth-api/go.mod
cmd/thoth-pack/go.mod
```

---

## Task 1: Create target directories

- [ ] **Step 1: Create all target directories**

```bash
cd /home/ale/Projects/thoth
mkdir -p core/agent core/context core/gateway
mkdir -p providers/llmiface providers/openrouter providers/gemini providers/shared
mkdir -p memory identity persona session learning classify compliance
mkdir -p packs/eval packs/reference
mkdir -p infra/db infra/auth infra/worker infra/health infra/budget infra/resilience infra/streaming
mkdir -p util/errors util/middleware/auth util/middleware/logging util/middleware/sentry util/middleware/cors util/middleware/ratelimit util/middleware/rbac util/middleware/security
mkdir -p util/idgen util/timeutil util/ctxutil util/env util/sse util/retry util/tracing util/brformat util/httperror util/pagination util/vcr
mkdir -p video
```

- [ ] **Step 2: Verify directories created**

```bash
ls -d core/ providers/ memory/ identity/ persona/ session/ learning/ classify/ compliance/ packs/ infra/ util/ video/
```

Expected: All directories exist

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "chore: create target directory structure for framework consolidation"
```

---

## Task 2: Move packages to new locations

- [ ] **Step 1: Move core engine packages**

```bash
cp -r go-libs/agent/* core/agent/
cp -r go-libs/maat/* core/context/
cp -r go-libs/gateway/* core/gateway/
```

- [ ] **Step 2: Move provider packages**

```bash
cp -r go-libs/llmiface/* providers/llmiface/
cp -r go-libs/llm/openrouter/* providers/openrouter/
cp -r go-libs/llm/gemini/* providers/gemini/
cp -r go-libs/llm/shared/* providers/shared/
```

- [ ] **Step 3: Move domain packages**

```bash
cp -r go-libs/memory/* memory/
cp -r go-libs/identity/* identity/
cp -r go-libs/minotaur/* persona/
cp -r go-libs/session/* session/
cp -r go-libs/learning/* learning/
cp -r go-libs/intelligence/* classify/
cp -r go-libs/compliance/* compliance/
```

- [ ] **Step 4: Move pack packages**

```bash
cp -r go-libs/pack/* packs/
cp -r go-libs/pack/eval/* packs/eval/
cp -r domains/* packs/reference/
```

- [ ] **Step 5: Move infrastructure packages**

```bash
cp -r go-libs/db/* infra/db/
cp -r go-libs/auth/* infra/auth/
cp -r go-libs/worker/* infra/worker/
cp -r go-libs/health/* infra/health/
cp -r go-libs/budget/* infra/budget/
cp -r go-libs/resilience/* infra/resilience/
cp -r go-libs/streaming/* infra/streaming/
```

- [ ] **Step 6: Move utility packages**

```bash
cp -r go-libs/util/errors/* util/errors/
cp -r go-libs/util/middleware/* util/middleware/
cp -r go-libs/util/idgen/* util/idgen/
cp -r go-libs/util/timeutil/* util/timeutil/
cp -r go-libs/util/ctxutil/* util/ctxutil/
cp -r go-libs/util/env/* util/env/
cp -r go-libs/util/sse/* util/sse/
cp -r go-libs/util/retry/* util/retry/
cp -r go-libs/util/tracing/* util/tracing/
cp -r go-libs/util/brformat/* util/brformat/
cp -r go-libs/util/httperror/* util/httperror/
cp -r go-libs/util/pagination/* util/pagination/
cp -r go-libs/testing/vcr/* util/vcr/
```

- [ ] **Step 7: Move video package**

```bash
cp -r go-libs/video/* video/
```

- [ ] **Step 8: Verify file counts match**

```bash
# Count Go files in old locations
find go-libs -name "*.go" | wc -l

# Count Go files in new locations (excluding apps/)
find core providers memory identity persona session learning classify compliance packs infra util video -name "*.go" | wc -l
```

Expected: Counts should be similar (new locations may have slightly more due to doc.go files)

- [ ] **Step 9: Commit**

```bash
git add -A
git commit -m "refactor: move all packages to new directory structure

Core engine: core/{agent,context,gateway}
Providers: providers/{llmiface,openrouter,gemini,shared}
Domain: {memory,identity,persona,session,learning,classify,compliance}
Packs: packs/{eval,reference}
Infrastructure: infra/{db,auth,worker,health,budget,resilience,streaming}
Utilities: util/{errors,middleware,idgen,...}
Standalone: video/"
```

---

## Task 3: Create single go.mod

- [ ] **Step 1: Read a representative go.mod to understand dependencies**

Read `go-libs/agent/go.mod` and `go-libs/maat/go.mod` to see what external dependencies are used.

- [ ] **Step 2: Create root go.mod**

Create `go.mod` at project root:

```
module github.com/aleconstancio/thoth

go 1.26.2
```

- [ ] **Step 3: Run go mod tidy to resolve dependencies**

```bash
go mod tidy
```

This will pull in all external dependencies from the Go module cache.

Expected: May fail initially because import paths are still old. That's OK — we'll fix imports in the next task.

- [ ] **Step 4: Commit (placeholder go.mod)**

```bash
git add go.mod
git commit -m "chore: create root go.mod for single-module consolidation"
```

---

## Task 4: Update all import paths

This is the most critical and mechanical task. Every `.go` file's import statements must be updated.

- [ ] **Step 1: Create import mapping script**

Create a temporary script `migrate-imports.sh`:

```bash
#!/bin/bash
# Migration mapping: old path -> new path
# Format: sed replacement commands

find . -name "*.go" -not -path "./go-libs/*" -not -path "./.git/*" -not -path "./node_modules/*" | while read f; do
  sed -i \
    -e 's|github.com/aleconstancio/thoth/go-libs/agent|github.com/aleconstancio/thoth/core/agent|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/maat|github.com/aleconstancio/thoth/core/context|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/gateway|github.com/aleconstancio/thoth/core/gateway|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/llmiface|github.com/aleconstancio/thoth/providers/llmiface|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/llm/openrouter|github.com/aleconstancio/thoth/providers/openrouter|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/llm/gemini|github.com/aleconstancio/thoth/providers/gemini|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/llm/shared|github.com/aleconstancio/thoth/providers/shared|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/memory|github.com/aleconstancio/thoth/memory|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/identity|github.com/aleconstancio/thoth/identity|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/minotaur|github.com/aleconstancio/thoth/persona|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/session|github.com/aleconstancio/thoth/session|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/learning|github.com/aleconstancio/thoth/learning|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/intelligence|github.com/aleconstancio/thoth/classify|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/compliance|github.com/aleconstancio/thoth/compliance|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/pack/eval|github.com/aleconstancio/thoth/packs/eval|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/pack|github.com/aleconstancio/thoth/packs|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/db|github.com/aleconstancio/thoth/infra/db|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/auth|github.com/aleconstancio/thoth/infra/auth|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/worker|github.com/aleconstancio/thoth/infra/worker|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/health|github.com/aleconstancio/thoth/infra/health|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/budget|github.com/aleconstancio/thoth/infra/budget|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/resilience|github.com/aleconstancio/thoth/infra/resilience|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/streaming|github.com/aleconstancio/thoth/infra/streaming|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/errors|github.com/aleconstancio/thoth/util/errors|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware/auth|github.com/aleconstancio/thoth/util/middleware/auth|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware/logging|github.com/aleconstancio/thoth/util/middleware/logging|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware/sentry|github.com/aleconstancio/thoth/util/middleware/sentry|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware/cors|github.com/aleconstancio/thoth/util/middleware/cors|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware/ratelimit|github.com/aleconstancio/thoth/util/middleware/ratelimit|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware/rbac|github.com/aleconstancio/thoth/util/middleware/rbac|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware/security|github.com/aleconstancio/thoth/util/middleware/security|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware|github.com/aleconstancio/thoth/util/middleware|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/idgen|github.com/aleconstancio/thoth/util/idgen|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/timeutil|github.com/aleconstancio/thoth/util/timeutil|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/ctxutil|github.com/aleconstancio/thoth/util/ctxutil|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/env|github.com/aleconstancio/thoth/util/env|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/sse|github.com/aleconstancio/thoth/util/sse|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/retry|github.com/aleconstancio/thoth/util/retry|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/tracing|github.com/aleconstancio/thoth/util/tracing|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/brformat|github.com/aleconstancio/thoth/util/brformat|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/httperror|github.com/aleconstancio/thoth/util/httperror|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/util/pagination|github.com/aleconstancio/thoth/util/pagination|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/testing/vcr|github.com/aleconstancio/thoth/util/vcr|g' \
    -e 's|github.com/aleconstancio/thoth/go-libs/video|github.com/aleconstancio/thoth/video|g' \
    "$f"
done
```

- [ ] **Step 2: Run the migration script on new directories only**

```bash
chmod +x migrate-imports.sh
# Only run on the new directories, not go-libs/ (which we'll delete later)
find core providers memory identity persona session learning classify compliance packs infra util video -name "*.go" | while read f; do
  bash migrate-imports.sh "$f"
done
```

Wait — the script above processes all .go files. Let me simplify:

```bash
find core providers memory identity persona session learning classify compliance packs infra util video -name "*.go" -exec sed -i \
  -e 's|github.com/aleconstancio/thoth/go-libs/agent|github.com/aleconstancio/thoth/core/agent|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/maat|github.com/aleconstancio/thoth/core/context|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/gateway|github.com/aleconstancio/thoth/core/gateway|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/llmiface|github.com/aleconstancio/thoth/providers/llmiface|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/llm/openrouter|github.com/aleconstancio/thoth/providers/openrouter|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/llm/gemini|github.com/aleconstancio/thoth/providers/gemini|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/llm/shared|github.com/aleconstancio/thoth/providers/shared|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/memory|github.com/aleconstancio/thoth/memory|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/identity|github.com/aleconstancio/thoth/identity|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/minotaur|github.com/aleconstancio/thoth/persona|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/session|github.com/aleconstancio/thoth/session|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/learning|github.com/aleconstancio/thoth/learning|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/intelligence|github.com/aleconstancio/thoth/classify|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/compliance|github.com/aleconstancio/thoth/compliance|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/pack/eval|github.com/aleconstancio/thoth/packs/eval|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/pack|github.com/aleconstancio/thoth/packs|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/db|github.com/aleconstancio/thoth/infra/db|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/auth|github.com/aleconstancio/thoth/infra/auth|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/worker|github.com/aleconstancio/thoth/infra/worker|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/health|github.com/aleconstancio/thoth/infra/health|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/budget|github.com/aleconstancio/thoth/infra/budget|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/resilience|github.com/aleconstancio/thoth/infra/resilience|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/streaming|github.com/aleconstancio/thoth/infra/streaming|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/errors|github.com/aleconstancio/thoth/util/errors|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware|github.com/aleconstancio/thoth/util/middleware|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/idgen|github.com/aleconstancio/thoth/util/idgen|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/timeutil|github.com/aleconstancio/thoth/util/timeutil|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/ctxutil|github.com/aleconstancio/thoth/util/ctxutil|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/env|github.com/aleconstancio/thoth/util/env|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/sse|github.com/aleconstancio/thoth/util/sse|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/retry|github.com/aleconstancio/thoth/util/retry|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/tracing|github.com/aleconstancio/thoth/util/tracing|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/brformat|github.com/aleconstancio/thoth/util/brformat|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/httperror|github.com/aleconstancio/thoth/util/httperror|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/pagination|github.com/aleconstancio/thoth/util/pagination|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/testing/vcr|github.com/aleconstancio/thoth/util/vcr|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/video|github.com/aleconstancio/thoth/video|g' \
  {} +
```

- [ ] **Step 3: Also update imports in apps/ and cmd/**

```bash
find apps cmd -name "*.go" -exec sed -i \
  -e 's|github.com/aleconstancio/thoth/go-libs/agent|github.com/aleconstancio/thoth/core/agent|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/maat|github.com/aleconstancio/thoth/core/context|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/gateway|github.com/aleconstancio/thoth/core/gateway|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/llmiface|github.com/aleconstancio/thoth/providers/llmiface|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/llm/openrouter|github.com/aleconstancio/thoth/providers/openrouter|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/llm/gemini|github.com/aleconstancio/thoth/providers/gemini|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/llm/shared|github.com/aleconstancio/thoth/providers/shared|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/memory|github.com/aleconstancio/thoth/memory|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/identity|github.com/aleconstancio/thoth/identity|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/minotaur|github.com/aleconstancio/thoth/persona|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/session|github.com/aleconstancio/thoth/session|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/learning|github.com/aleconstancio/thoth/learning|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/intelligence|github.com/aleconstancio/thoth/classify|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/compliance|github.com/aleconstancio/thoth/compliance|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/pack/eval|github.com/aleconstancio/thoth/packs/eval|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/pack|github.com/aleconstancio/thoth/packs|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/db|github.com/aleconstancio/thoth/infra/db|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/auth|github.com/aleconstancio/thoth/infra/auth|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/worker|github.com/aleconstancio/thoth/infra/worker|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/health|github.com/aleconstancio/thoth/infra/health|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/budget|github.com/aleconstancio/thoth/infra/budget|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/resilience|github.com/aleconstancio/thoth/infra/resilience|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/streaming|github.com/aleconstancio/thoth/infra/streaming|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/errors|github.com/aleconstancio/thoth/util/errors|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/middleware|github.com/aleconstancio/thoth/util/middleware|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/idgen|github.com/aleconstancio/thoth/util/idgen|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/timeutil|github.com/aleconstancio/thoth/util/timeutil|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/ctxutil|github.com/aleconstancio/thoth/util/ctxutil|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/env|github.com/aleconstancio/thoth/util/env|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/sse|github.com/aleconstancio/thoth/util/sse|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/retry|github.com/aleconstancio/thoth/util/retry|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/tracing|github.com/aleconstancio/thoth/util/tracing|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/brformat|github.com/aleconstancio/thoth/util/brformat|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/httperror|github.com/aleconstancio/thoth/util/httperror|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/util/pagination|github.com/aleconstancio/thoth/util/pagination|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/testing/vcr|github.com/aleconstancio/thoth/util/vcr|g' \
  -e 's|github.com/aleconstancio/thoth/go-libs/video|github.com/aleconstancio/thoth/video|g' \
  {} +
```

- [ ] **Step 4: Verify no old import paths remain in new directories**

```bash
grep -r "github.com/aleconstancio/thoth/go-libs/" core providers memory identity persona session learning classify compliance packs infra util video --include="*.go" | head -20
```

Expected: No matches (or only in test fixtures/VCR cassettes which are OK)

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "refactor: update all import paths to new module structure

Old: github.com/aleconstancio/thoth/go-libs/*
New: github.com/aleconstancio/thoth/{core,providers,memory,...}/*"
```

---

## Task 5: Delete old go-libs/ and go.work

- [ ] **Step 1: Delete old go-libs directory**

```bash
rm -rf go-libs/
```

- [ ] **Step 2: Delete go.work and go.work.sum**

```bash
rm -f go.work go.work.sum
```

- [ ] **Step 3: Delete individual go.mod files from apps/ and cmd/**

```bash
rm -f apps/thoth-agentd/go.mod apps/thoth-agentd/go.sum
rm -f apps/thoth-api/go.mod apps/thoth-api/go.sum
rm -f cmd/thoth-pack/go.mod cmd/thoth-pack/go.sum
```

- [ ] **Step 4: Delete domains/ (moved to packs/reference/)**

```bash
rm -rf domains/
```

- [ ] **Step 5: Verify only one go.mod exists**

```bash
find . -name "go.mod" -not -path "./.git/*"
```

Expected: Only `./go.mod`

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "chore: delete old go-libs/, go.work, and individual go.mod files

Consolidate to single module: github.com/aleconstancio/thoth"
```

---

## Task 6: Resolve dependencies

- [ ] **Step 1: Run go mod tidy**

```bash
go mod tidy
```

Expected: May take a while to download dependencies. Should complete without errors.

- [ ] **Step 2: Run goimports to fix any formatting issues**

```bash
goimports -w -local github.com/aleconstancio/thoth core/ providers/ memory/ identity/ persona/ session/ learning/ classify/ compliance/ packs/ infra/ util/ video/ apps/ cmd/
```

- [ ] **Step 3: Verify build**

```bash
go build ./...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "chore: resolve dependencies with single go.mod

Run go mod tidy and goimports to clean up."
```

---

## Task 7: Run tests and fix issues

- [ ] **Step 1: Run all tests**

```bash
CGO_ENABLED=0 go test ./core/... ./providers/... ./memory/... ./identity/... ./persona/... ./session/... ./learning/... ./classify/... ./compliance/... ./packs/... ./infra/... ./util/... ./video/... 2>&1 | tail -50
```

Expected: Most tests should pass. Some may fail due to import path issues in test files.

- [ ] **Step 2: Fix any failing tests**

For each failure:
1. Read the error message
2. Check if it's an import path issue
3. Fix the import
4. Re-run the test

- [ ] **Step 3: Run full test suite**

```bash
CGO_ENABLED=0 go test ./... 2>&1 | grep -E "^(ok|FAIL|---)" | head -60
```

Expected: All packages pass (except pre-existing `worker` panic)

- [ ] **Step 4: Commit fixes**

```bash
git add -A
git commit -m "fix: resolve test failures from import path migration"
```

---

## Task 8: Update CI and build system

- [ ] **Step 1: Update Taskfile.yaml**

Update all module paths in the test task from `go-libs/...` to the new paths.

- [ ] **Step 2: Update .github/workflows/ci.yml**

Update the `test-go` matrix to use new module paths.

- [ ] **Step 3: Update .goreleaser.yml**

Update build paths if needed.

- [ ] **Step 4: Update docker-compose.yml**

Update build contexts if needed.

- [ ] **Step 5: Update README.md**

Update repository structure section.

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "chore: update CI and build system for new module structure"
```

---

## Success Criteria

1. Single `go.mod` at project root with module path `github.com/aleconstancio/thoth`
2. No `go-libs/` directory
3. No `go.work` or `go.work.sum`
4. All imports use new paths (`github.com/aleconstancio/thoth/{core,providers,...}/*`)
5. `go build ./...` passes
6. `go test ./...` passes (except pre-existing worker panic)
7. CI and build system updated

---

## Risk

The main risk is import path migration completeness. With 2,014 Go files, some imports may be missed. The `grep` verification step (Task 4, Step 4) catches this.
