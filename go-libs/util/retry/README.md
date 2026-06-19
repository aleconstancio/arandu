# retry — Configurable Retry with Exponential Backoff

Package `retry` (github.com/aleconstancio/thoth/go-libs/util/retry) executes
functions with configurable retry attempts, exponential backoff, and optional jitter.

## Key Types

- `Config` — MaxAttempts, BaseDelay, MaxDelay, Multiplier, Jitter
- `Do(ctx, cfg, fn)` — runs fn with retry logic; stops on context cancellation

## Package Path

```
github.com/aleconstancio/thoth/go-libs/util/retry
```
