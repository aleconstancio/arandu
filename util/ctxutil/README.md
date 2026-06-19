# ctxutil - Typed Context Key-Value Helpers

Package `ctxutil` (github.com/aleconstancio/thoth/go-libs/util/ctxutil) provides generic typed context value helpers.

## Functions

- `WithValue[T any](ctx, key, val) context.Context` - Stores a typed value in context
- `GetValue[T any](ctx, key) (T, bool)` - Retrieves a typed value from context

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/ctxutil"

// Store
ctx = ctxutil.WithValue(ctx, "request_id", "abc-123")

// Retrieve
requestID, ok := ctxutil.GetValue[string](ctx, "request_id")
if ok {
    log.Println(requestID)
}
```
