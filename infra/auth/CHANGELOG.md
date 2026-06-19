# Changelog — go-libs/auth

## v0.1.0 (2026-05-30)

### Added
- `Claims` struct — JWT claims with user ID, tenant ID, role, expiration
- `NewClaims()` — create typed claims
- `GenerateToken()` — sign JWT with HMAC-SHA256
- `ValidateToken()` — parse and validate JWT, extract claims
- `CheckPassword()` — bcrypt password verification
- `HashPassword()` — bcrypt password hashing

### Security
- HMAC-SHA256 JWT signing
- bcrypt password hashing with default cost
