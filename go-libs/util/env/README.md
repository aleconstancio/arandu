# env - Environment Variable Helpers

Package `env` (github.com/aleconstancio/thoth/go-libs/util/env) provides simple environment variable helpers.

## Functions

- `FirstNonEmpty(vals ...string) string` - Returns the first non-empty string from the list
- `DefaultString(key, fallback string) string` - Reads env var with a fallback default

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/env"

port := env.DefaultString("PORT", "8080")
dsn := env.FirstNonEmpty(os.Getenv("DATABASE_URL"), "postgres://localhost:5432/thoth")
```
