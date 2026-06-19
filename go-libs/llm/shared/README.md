# shared - LLM Shared Utilities

Package `shared` provides common HTTP client, retry logic, and error types for LLM providers.

## Key Types

- `ErrRateLimited` - Rate limit error
- `ErrAuthFailed` - Authentication error
- `ErrProviderUnavailable` - Provider unavailable error

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/llm/shared"

// Create HTTP client with timeout
client := shared.NewHTTPClient(30 * time.Second)

// Check errors
if errors.Is(err, shared.ErrRateLimited) {
    // retry later
}
```

## Features

- Configurable HTTP client with timeout
- Standardized error types for provider errors
- Retry helpers with exponential backoff
