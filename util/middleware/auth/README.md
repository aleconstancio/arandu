# auth — JWT Authentication HTTP Middleware

Package `auth` (github.com/aleconstancio/thoth/go-libs/util/middleware/auth)
validates Bearer JWT tokens and injects user/tenant claims into request context.
Supports both `Authorization` header and `token` query parameter (for SSE).

## Key Types

- `Auth(jwtSecret)` — middleware that validates tokens and sets claims
- `RequireTenant(next)` — middleware that rejects requests without a tenant
- `GetUserID(ctx)` / `GetTenantID(ctx)` — extract claims from context

## Package Path

```
github.com/aleconstancio/thoth/go-libs/util/middleware/auth
```
