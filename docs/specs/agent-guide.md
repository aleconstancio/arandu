# Probat — Agent Guide

> Module: `github.com/aleconstancio/probat`. Normative invariants live in `PROJECT.md`.

## Architecture

Probat uses **root-contract inversion** as a verifiable artifact, anti-TOCTOU confirmation, and signed audit substrate: root package `.` (`package probat`) and `jcs/` import only Go stdlib; `ledger/` imports only stdlib + `probat`; `engine/`, `guard/`, `mcp/`, `httpapi/`, `run/`, `memory/`, and `pack/` compose cleanly without cycles.

## Mechanical Laws (`boundary/boundary_test.go` + `.golangci.yml`)

1. Root `package probat` and `jcs/` import stdlib only; `ledger/` imports only stdlib + `probat`.
2. Global package-name uniqueness across all non-`main` packages.
3. Zero stdlib-shadowing package names.
4. `directory == package name`, lowercase singular nouns.
5. Zero exported symbol stutter (`revive:exported`).
6. Heavy deps isolated in leaves (`pgx/v5` in `memory/memorypg`, `run/runpg`, `cmd/probatd`); zero `net/http` in `memory/` or `engine/`.
7. Single verification gate: `just verify` (`CGO_ENABLED=0`).
8. **Versioning Law (SemVer 2.0.0):** Never move, delete, or force-push a published `v*` tag (`proxy.golang.org` caches module versions immutably).
