# middleware - HTTP Middleware

Package `middleware` (github.com/aleconstancio/jatai/middleware) provides HTTP middleware for authentication, CORS, rate limiting, RBAC, security headers, and error tracking.

## Sub-packages

### auth

JWT authentication middleware. Validates Bearer tokens and injects claims into context.

```go
import "github.com/aleconstancio/jatai/middleware/auth"

handler := auth.Auth(jwtSecret)(mux)
userID := auth.GetUserID(ctx)
```

### cors

CORS middleware with origin allowlisting and preflight handling.

```go
import "github.com/aleconstancio/jatai/middleware/cors"

handler := cors.Middleware(cors.Options{
    AllowedOrigins: []string{"https://app.example.com"},
})(mux)
```

### ratelimit

Sliding window rate limiter per client IP with burst support.

```go
import "github.com/aleconstancio/jatai/middleware/ratelimit"

limiter := ratelimit.New(100) // 100 req/min
handler := limiter.Middleware(mux)
```

### rbac

Role-based access control middleware. Requires role from JWT claims.

```go
import "github.com/aleconstancio/jatai/middleware/rbac"

handler := rbac.RequireRole("admin", "lawyer")(mux)
```

### security

Security headers (HSTS, CSP, X-Frame-Options) and request ID injection.

```go
import "github.com/aleconstancio/jatai/middleware/security"

handler := security.Headers(security.RequestID(generateID)(mux))
```

### sentry

Sentry initialization, error tracking, and slog integration.

```go
import "github.com/aleconstancio/jatai/middleware/sentry"

sentry.Init(sentry.Config{DSN: os.Getenv("SENTRY_DSN")})
defer sentry.Flush()

// Wrap slog handler
logger := slog.New(sentry.NewSlogErrorHandler(handler))
```

## Usage

```go
import (
    "github.com/aleconstancio/jatai/middleware/auth"
    "github.com/aleconstancio/jatai/middleware/cors"
    "github.com/aleconstancio/jatai/middleware/ratelimit"
    "github.com/aleconstancio/jatai/middleware/rbac"
    "github.com/aleconstancio/jatai/middleware/security"
)

mux := http.NewServeMux()
handler := security.Headers(
    cors.Middleware(corsOptions)(
        auth.Auth(jwtSecret)(
            rbac.RequireRole("admin")(
                limiter.Middleware(mux)
            )
        )
    )
)
```
