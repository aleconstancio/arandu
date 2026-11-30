# Deployment

> **Legacy (pre-Probat rebrand).** This spec still describes `cmd/arandud` and `github.com/aleconstancio/arandu`.
> The current commands are `cmd/probat` and `cmd/probatd`; prefer [`PROJECT.md`](../../PROJECT.md) and
> [`docs/reassessment.md`](../reassessment.md).

> Arandu ships two Go binaries (`cmd/arandud` for the HTTP/SSE Runtime API and `cmd/arandu` for demo & pack CLI) and is primarily consumed as a Go library (`github.com/aleconstancio/arandu`).

## Building Binaries (`CGO_ENABLED=0`)

```bash
CGO_ENABLED=0 go build -o bin/arandud ./cmd/arandud
CGO_ENABLED=0 go build -o bin/arandu ./cmd/arandu
```

## Runtime Daemon (`arandud`)

Environment variables:

- `PORT`: listen port (default `8080`, normalized to `:8080`)
- `DATABASE_URL`: optional PostgreSQL DSN; when omitted, `arandud` runs with in-memory stores. When set, `arandud` idempotently applies `runpg` and `memorypg` (`000002_epistemic_memory.up.sql`) schemas on startup.

Local Postgres via `docker-compose.yml`:

```bash
docker compose up -d postgres
DATABASE_URL="postgres://arandu:arandu@localhost:5460/arandu?sslmode=disable" go run ./cmd/arandud
```

## Health & Tenancy

- `GET /healthz` returns `{"status":"ok"}`.
- All `/v1/*` routes require `X-Tenant-ID` in the standalone `arandud` `ScopeResolver` (host applications embedding `httpapi.NewServer` inject their own `httpapi.ScopeResolver`).
