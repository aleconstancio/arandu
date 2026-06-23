package resilience

import (
	"context"

	"github.com/aleconstancio/talos/providers/llmiface"
)

type ResilientLLMClient struct {
	inner   llmiface.LLMClient
	breaker *CircuitBreaker
	limiter *TokenBucket
}

func NewResilientLLMClient(
	inner llmiface.LLMClient,
	breaker *CircuitBreaker,
	limiter *TokenBucket,
) *ResilientLLMClient {
	return &ResilientLLMClient{
		inner:   inner,
		breaker: breaker,
		limiter: limiter,
	}
}

func (c *ResilientLLMClient) Complete(
	ctx context.Context,
	messages []llmiface.Message,
	stop []string,
	opts llmiface.RequestOptions,
) (llmiface.Completion, error) {
	if c.limiter != nil && !c.limiter.Allow() {
		return llmiface.Completion{}, ErrRateLimited
	}

	var result llmiface.Completion
	err := c.breaker.Execute(ctx, func() error {
		var err error
		result, err = c.inner.Complete(ctx, messages, stop, opts)
		return err
	})
	return result, err
}

func (c *ResilientLLMClient) CompleteStream(
	ctx context.Context,
	messages []llmiface.Message,
	stop []string,
	opts llmiface.RequestOptions,
) (<-chan llmiface.StreamChunk, error) {
	if c.limiter != nil && !c.limiter.Allow() {
		return nil, ErrRateLimited
	}

	var result <-chan llmiface.StreamChunk
	err := c.breaker.Execute(ctx, func() error {
		var err error
		result, err = c.inner.CompleteStream(ctx, messages, stop, opts)
		return err
	})
	return result, err
}
