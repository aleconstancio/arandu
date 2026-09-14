# health — Health Check Interface

Package `health` (github.com/urupedev/arandu/v2/infra/health) provides a
`Checker` interface and a concrete `DBChecker` for liveness and readiness probes.

## Key Types

- `Checker` — interface with `Ping(ctx) error`
- `DBChecker` — wraps `*sql.DB` to ping the database

## Package Path

```
github.com/urupedev/arandu/v2/infra/health
```
