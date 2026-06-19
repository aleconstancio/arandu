# logging — HTTP Request Logging Middleware

Package `logging` (github.com/aleconstancio/thoth/go-libs/util/middleware/logging)
provides an `slog`-based HTTP middleware that logs method, path, status, duration,
and remote address for every request.

## Key Types

- `Middleware(logger)` — returns `func(http.Handler) http.Handler`

## Package Path

```
github.com/aleconstancio/thoth/go-libs/util/middleware/logging
```
