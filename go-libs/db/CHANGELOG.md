# Changelog — go-libs/db

## v0.1.0 (2026-05-30)

### Added
- `Connect()` — PostgreSQL connection with retry logic and pooling
- `MigrateFromFS()` — run SQL migrations from embedded filesystem
- `AuthRepository` — typed CRUD for tenants, users, sessions
- Transaction helpers for safe multi-statement operations
