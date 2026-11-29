# Arandu — Agent Bootstrap

Read `PROJECT.md` and `docs/specs/agent-guide.md` before acting.
Run `just verify` for code changes (`CGO_ENABLED=0`); skip code builds for pure documentation edits.
Never commit secrets (`.env`) or weaken tenant `FORCE ROW LEVEL SECURITY` / `IFCGate` / `ScopeResolver` invariants.
