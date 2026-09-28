// Package retry provides a configurable retry function with exponential backoff.
package retry

import (
	"context"
	"math"
	"math/rand"
	"time"
)

// Config controls retry behavior.
type Config struct {
	MaxAttempts int           // Total attempts (1 = no retry). Default: 3.
	BaseDelay   time.Duration // Initial backoff delay. Default: 1s.
	MaxDelay    time.Duration // Cap on backoff. Default: 30s.
	Multiplier  float64       // Backoff multiplier. Default: 2.0.
	Jitter      bool          // Whether to add random jitter to delays. Default: true.
}

// resolved returns a copy with zero-value fields replaced by defaults.
func (c Config) resolved() Config {
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 3
	}
	if c.BaseDelay <= 0 {
		c.BaseDelay = 1 * time.Second
	}
	if c.MaxDelay <= 0 {
		c.MaxDelay = 30 * time.Second
	}
	if c.Multiplier <= 0 {
		c.Multiplier = 2.0
	}
	return c
}

func (c Config) delay(attempt int) time.Duration {
	d := float64(c.BaseDelay) * math.Pow(c.Multiplier, float64(attempt-1))
	if d > float64(c.MaxDelay) {
		d = float64(c.MaxDelay)
	}
	if c.Jitter {
		jitter := d * 0.2
		d = d - jitter + rand.Float64()*2*jitter // #nosec G404 -- retry jitter is not security-sensitive
	}
	return time.Duration(d)
}

// Do executes fn up to cfg.MaxAttempts times, retrying on error with exponential backoff.
// It stops early if the context is cancelled. Non-retryable errors should be
// returned as-is from fn; the retry package does not inspect error types.
func Do(ctx context.Context, cfg Config, fn func() error) error {
	cfg = cfg.resolved()

	var lastErr error
	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		if attempt < cfg.MaxAttempts {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(cfg.delay(attempt)):
			}
		}
	}

	return lastErr
}
