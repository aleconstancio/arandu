> Frozen 2026-11-05 — superseded by git history + PROJECT.md

# Task Brief: Purge Speculative BPST & Modulator from Arandu Core

## Intent
Remove the speculative BPST model (`domain/bpst.go`, `domain/bpst_test.go`) and the esoteric persona modulator (`behavior/persona/modulator.go`, `behavior/persona/modulator_test.go`) from the Arandu Go codebase. These were speculative agentic additions not consumed by production systems (Vico, Jatai, etc.). Keep the industrial 7-stage engine, the real operational mode modulation (`behavior/persona/modulation.go`), and clean documentation.

## Files to Delete
- `domain/bpst.go`
- `domain/bpst_test.go`
- `behavior/persona/modulator.go`
- `behavior/persona/modulator_test.go`

## Documentation & References to Update
- `AGENTS.md` (remove BPST laws/descriptions)
- `docs/backend.md` (remove BPST mentions)
- `docs/architecture.md` (remove BPST from file tree)

## Verification
- `CGO_ENABLED=0 go test ./...` in `urupe/arandu` must exit 0.
- `go vet ./...` in `urupe/arandu` must exit 0.
- `git grep -i bpst` in `urupe/arandu` should return zero code references.
