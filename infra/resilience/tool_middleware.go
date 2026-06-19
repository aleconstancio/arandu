package resilience

import (
	"context"

	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

func CircuitBreakerMiddleware(cb *CircuitBreaker) gateway.ToolExecutorMiddleware {
	return func(next gateway.ToolExecutor) gateway.ToolExecutor {
		return &circuitBreakerExecutor{inner: next, cb: cb}
	}
}

func RateLimitMiddleware(tb *TokenBucket) gateway.ToolExecutorMiddleware {
	return func(next gateway.ToolExecutor) gateway.ToolExecutor {
		return &rateLimitExecutor{inner: next, tb: tb}
	}
}

func CompositeMiddleware(middlewares ...gateway.ToolExecutorMiddleware) gateway.ToolExecutorMiddleware {
	return func(final gateway.ToolExecutor) gateway.ToolExecutor {
		executor := final
		for i := len(middlewares) - 1; i >= 0; i-- {
			executor = middlewares[i](executor)
		}
		return executor
	}
}

type circuitBreakerExecutor struct {
	inner gateway.ToolExecutor
	cb    *CircuitBreaker
}

func (e *circuitBreakerExecutor) ExecuteTool(ctx context.Context, call llmiface.ToolCall) (llmiface.ToolResult, error) {
	var result llmiface.ToolResult
	err := e.cb.Execute(ctx, func() error {
		var err error
		result, err = e.inner.ExecuteTool(ctx, call)
		return err
	})
	return result, err
}

type rateLimitExecutor struct {
	inner gateway.ToolExecutor
	tb    *TokenBucket
}

func (e *rateLimitExecutor) ExecuteTool(ctx context.Context, call llmiface.ToolCall) (llmiface.ToolResult, error) {
	if !e.tb.Allow() {
		return llmiface.ToolResult{
			Output:  marshalOrError("rate limit exceeded"),
			IsError: true,
		}, nil
	}
	return e.inner.ExecuteTool(ctx, call)
}

func marshalOrError(msg string) []byte {
	return []byte(`"` + msg + `"`)
}
