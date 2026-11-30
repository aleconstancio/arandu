# Arandu — Agent Guide

> Module: `github.com/aleconstancio/arandu`. Normative invariants live in `PROJECT.md` and `docs/adr/0001-architecture.md`.

## Architecture

Arandu uses **root-contract inversion** for high-assurance, regulated, artifact-producing agents: root package `.` (`package arandu`) imports only Go stdlib and defines the shared types (`Scope`, `TrustLevel`, `Privilege`, `ArtifactRef`, `ArtifactStatus`, `Message`, `Part`, `Event`, `StatePatch`, `UISurface`, `Usage`) and consumer interfaces (`Model`, `StreamModel`, `Decider`, `Tool`, `Gate`, `Verifier`, `ContextBuilder`, `Observer`). Capability packages (`llm`, `tool`, `guard`, `prompt`, `memory`, `run`, `flow`, `pack`, `httpapi`) compose cleanly without cycles.

## Mechanical Laws (`boundary/boundary_test.go` + `.golangci.yml`)

1. Root `package arandu` imports stdlib only.
2. Global package-name uniqueness across all non-`main` packages (`memorypg`, `runpg` avoid `postgres` collisions).
3. Zero stdlib-shadowing package names.
4. `directory == package name`, lowercase singular nouns.
5. Zero exported symbol stutter (`revive:exported`).
6. Heavy deps isolated in leaves (`pgx/v5` in `*pg` + `cmd/arandud`; `tiktoken-go` in `prompt/tiktoken`); zero `net/http` or `llm/` in `memory/`.
7. Single verification gate: `just verify` (`CGO_ENABLED=0`).
8. **Versioning Law (SemVer 2.0.0):** Never move, delete, or force-push a published `v*` tag (`proxy.golang.org` caches module versions immutably). Always cut a new patch (`v1.0.x`), minor (`v1.x.0`), or major (`vX.0.0`) tag after `just verify` passes and record changes in `CHANGELOG.md`.
