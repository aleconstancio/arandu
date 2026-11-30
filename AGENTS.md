# Probat — Agent Bootstrap

Read `PROJECT.md` before acting.
Run `just verify` for code changes (`CGO_ENABLED=0`); skip code builds for pure documentation edits.
Never commit secrets (`.env`) or weaken tenant `FORCE ROW LEVEL SECURITY` / `IFCGate` / `ScopeResolver` / `ChallengeHash` / `ErrSelfApproval` invariants.
Follow SemVer 2.0.0: never move, delete, or force-push published `v*` tags (`proxy.golang.org` immutability).
