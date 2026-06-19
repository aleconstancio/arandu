# errors - Structured Error Handling

Package `errors` provides structured error types with operation context.

## Key Types

- `Error` - Structured error with Op, Msg, and wrapped Err
- `Op` - Operation identifier

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/errors"

// Create structured error
err := errors.E(errors.Op("Connect"), "failed to dial", underlyingErr)

// Check operation
var target *errors.Error
if errors.As(err, &target) {
    fmt.Println(target.Op) // "Connect"
}
```

## Features

- Operation context for debugging
- Error wrapping with Unwrap()
- Is() comparison by operation
- Clean error messages with chain
