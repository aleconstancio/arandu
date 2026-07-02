// Package shared provides common HTTP utilities for LLM provider implementations,
// including retry logic with exponential backoff, HTTP client creation, and
// shared error types.
package shared

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

var retryLogger = slog.Default().With("component", "llm-retry")

func DoWithRetry(ctx context.Context, maxAttempts int, fn func() error) error {
	var lastErr error
	backoff := 1 * time.Second

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		// Don't retry auth failures
		if errors.Is(lastErr, ErrAuthFailed) {
			return lastErr
		}

		if attempt == maxAttempts-1 {
			break
		}

		retryLogger.Warn("retrying after error",
			"attempt", attempt+1,
			"maxAttempts", maxAttempts,
			"backoff", backoff,
			"error", lastErr,
		)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}

		backoff *= 2
	}

	return lastErr
}
