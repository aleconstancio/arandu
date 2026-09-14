# idgen - Prefixed UUID Generation

Package `idgen` (github.com/urupedev/arandu/v2/infra/idgen) generates UUIDs with optional prefixes.

## Functions

- `NewID() string` - Returns a UUID v4 string
- `NewPrefixedID(prefix string) string` - Returns `prefix_` + first 12 chars of UUID

## Usage

```go
import "github.com/urupedev/arandu/v2/infra/idgen"

userID := idgen.NewPrefixedID("usr")  // e.g., "usr_a1b2c3d4e5f6"
msgID := idgen.NewPrefixedID("msg")   // e.g., "msg_x9y8z7w6v5u4"
rawID := idgen.NewID()                // full UUID
```
