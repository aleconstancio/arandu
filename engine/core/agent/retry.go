package agent

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"
)

// RetryPolicy controls how failed stages are retried.
type RetryPolicy struct {
	MaxAttempts int           // Total attempts (1 = no retry). 0 means use default (1).
	BaseDelay   time.Duration // Initial backoff delay. 0 means 100ms.
	MaxDelay    time.Duration // Cap on backoff. 0 means 5s.
	Multiplier  float64       // Backoff multiplier. 0 means 2.0.
}

// resolved returns a copy with zero-value fields replaced by defaults.
// Does not mutate the original policy.
func (r *RetryPolicy) resolved() RetryPolicy {
	p := *r
	if p.MaxAttempts <= 0 {
		p.MaxAttempts = 1
	}
	if p.BaseDelay <= 0 {
		p.BaseDelay = 100 * time.Millisecond
	}
	if p.MaxDelay <= 0 {
		p.MaxDelay = 5 * time.Second
	}
	if p.Multiplier <= 0 {
		p.Multiplier = 2.0
	}
	return p
}

func (r RetryPolicy) delay(attempt int) time.Duration {
	delay := float64(r.BaseDelay) * math.Pow(r.Multiplier, float64(attempt-1))
	if delay > float64(r.MaxDelay) {
		delay = float64(r.MaxDelay)
	}
	jitter := delay * 0.2
	delay = delay - jitter + rand.Float64()*2*jitter // #nosec G404 -- retry jitter is not security-sensitive
	return time.Duration(delay)
}

// RetryStages maps stage names to their retry policies.
type RetryStages map[string]*RetryPolicy

// retryStage wraps a Stage with retry logic.
type retryStage struct {
	inner  Stage
	policy *RetryPolicy
}

func (r *retryStage) Name() string {
	return r.inner.Name()
}

func (r *retryStage) Run(ctx context.Context, state *PipelineState) error {
	p := r.policy.resolved()

	var lastErr error
	for attempt := 1; attempt <= p.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("retry: context cancelled: %w", err)
		}

		lastErr = r.inner.Run(ctx, state)
		if lastErr == nil {
			return nil
		}

		if attempt < p.MaxAttempts {
			delay := p.delay(attempt)
			select {
			case <-ctx.Done():
				return fmt.Errorf("retry: context cancelled: %w", ctx.Err())
			case <-time.After(delay):
			}
		}
	}

	return fmt.Errorf("retry: stage %q failed after %d attempts: %w", r.inner.Name(), p.MaxAttempts, lastErr)
}
