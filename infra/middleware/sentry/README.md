# sentry — Sentry Error Reporting and HTTP Middleware

Package `sentry` (github.com/urupedev/arandu/v2/infra/middleware/sentry)
initializes the Sentry SDK, provides HTTP middleware for hub scoping, panic
recovery, and forwards `slog` errors to Sentry.

## Key Types

- `Config` — DSN, Environment, ServiceName, TracesSampleRate
- `Init(cfg)` / `Flush()` — SDK lifecycle
- `Middleware(next)` — attaches a Sentry hub per request
- `PanicRecovery(next)` — recovers panics and reports to Sentry
- `SlogErrorHandler` — wraps `slog.Handler` to capture error-level logs

## Package Path

```
github.com/urupedev/arandu/v2/infra/middleware/sentry
```
