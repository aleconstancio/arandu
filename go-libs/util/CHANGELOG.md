# Changelog — go-libs/util

## v0.1.0 (2026-05-30)

### Added
- **brformat**: Brazilian formatting (CNJ regex, document number formatters)
- **ctxutil**: Typed context key-value helpers
- **env**: Environment variable loading with defaults
- **httperror**: Structured HTTP error responses + `WriteJSON`
- **idgen**: Prefixed UUID generation (`NewID`, `NewPrefixedID`)
- **middleware**: CORS, security headers, request ID middleware
- **middleware/auth**: JWT auth middleware (extracts user/tenant from claims)
- **middleware/rbac**: Role-based access control middleware
- **middleware/ratelimit**: Rate limiting middleware
- **middleware/security**: Security headers (HSTS, X-Content-Type-Options, etc.)
- **sse**: Server-Sent Events broker (multi-tenant streaming with heartbeat, history, reconnection)
- **timeutil**: Brasilia timezone helpers (`Now`, `InBrasilia`, `Today`, `FormatTime`)
