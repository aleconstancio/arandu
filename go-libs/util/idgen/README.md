# idgen - Prefixed UUID Generation

Package `idgen` (github.com/aleconstancio/thoth/go-libs/util/idgen) generates UUIDs with optional prefixes.

## Functions

- `NewID() string` - Returns a UUID v4 string
- `NewPrefixedID(prefix string) string` - Returns `prefix_` + first 12 chars of UUID

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/idgen"

userID := idgen.NewPrefixedID("usr")  // e.g., "usr_a1b2c3d4e5f6"
msgID := idgen.NewPrefixedID("msg")   // e.g., "msg_x9y8z7w6v5u4"
rawID := idgen.NewID()                // full UUID
```
