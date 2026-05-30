# middleware - HTTP Middleware

Package `middleware` (github.com/aleconstancio/thoth/go-libs/util/middleware) provides HTTP middleware for CORS and security headers.

## Sub-packages

### cors

CORS (Cross-Origin Resource Sharing) middleware.

### security

Security headers middleware (X-Content-Type-Options, X-Frame-Options, etc.).

## Usage

```go
import (
    "github.com/aleconstancio/thoth/go-libs/util/middleware/cors"
    "github.com/aleconstancio/thoth/go-libs/util/middleware/security"
)

mux := http.NewServeMux()
handler := cors.Middleware(security.Middleware(mux))
```
