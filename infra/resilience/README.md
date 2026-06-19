# resilience — Circuit Breaker, Rate Limiting, and LLM Protection

Package `resilience` (github.com/aleconstancio/thoth/go-libs/resilience) provides
fault-tolerance primitives that wrap LLM clients and tool executors to prevent
cascade failures.

## Key Types

| Type | Purpose |
|---|---|
| `CircuitBreaker` | Three-state (closed/open/half-open) breaker with configurable threshold and cooldown |
| `TokenBucket` | Token-bucket rate limiter with key, rate, and capacity |
| `ResilientLLMClient` | Decorates an `llmiface.LLMClient` with breaker + limiter |
| `CircuitBreakerMiddleware` | Tool executor middleware applying breaker to gateway tool calls |
| `RateLimitMiddleware` | Tool executor middleware applying rate limits to gateway tool calls |
| `CompositeMiddleware` | Chains multiple `ToolExecutorMiddleware` in order |

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/resilience"

// Circuit breaker: open after 5 failures, 30s cooldown
cb := resilience.NewCircuitBreaker(5, 30*time.Second)

// Rate limiter: 10 requests/sec, burst of 20
limiter := resilience.NewTokenBucket("llm", 10, 20)

// Wrap an LLM client
client := resilience.NewResilientLLMClient(myLLM, cb, limiter)
resp, err := client.Complete(ctx, messages, nil, opts)

// Or apply to tool executors via middleware
mw := resilience.CompositeMiddleware(
    resilience.CircuitBreakerMiddleware(cb),
    resilience.RateLimitMiddleware(limiter),
)
executor := mw(myExecutor)
```

## Package Path

```
github.com/aleconstancio/thoth/go-libs/resilience
```
