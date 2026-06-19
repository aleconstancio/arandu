# auth - JWT & Password Utilities

Package `auth` provides JWT token generation/validation, password hashing, and Supabase integration.

## Key Types

- `Claims` - JWT claims with UserID, TenantID, Role
- `SupabaseValidator` - Validates Supabase JWTs via JWKS

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/auth"

// Generate token
claims := auth.NewClaims("user_123", "tenant_abc", "admin")
token, err := auth.GenerateToken(claims, []byte("secret"))

// Validate token
parsed, err := auth.ValidateToken(token, []byte("secret"))

// Password hashing
hash, _ := auth.HashPassword("mypassword")
ok := auth.CheckPassword("mypassword", hash)
```

## Features

- HS256 and RS256 JWT signing
- Context-based claims injection/extraction
- Supabase JWKS validation with caching
- Bcrypt password hashing with validation
