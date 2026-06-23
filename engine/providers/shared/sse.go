package shared

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"
)

// SSEEventFunc is called for each parsed SSE data line. Return a non-nil error
// to stop the stream (e.g. context cancellation).
type SSEEventFunc func(data []byte) error

// ReadSSEStream reads an SSE stream from body, calling onEvent for each "data:" line.
// It skips comment lines (starting with ":"), empty lines, and "[DONE]" sentinels.
// Returns when the stream ends, an error occurs, or onEvent returns an error.
func ReadSSEStream(ctx context.Context, body io.Reader, onEvent SSEEventFunc) error {
	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			return nil
		}

		if err := onEvent([]byte(data)); err != nil {
			return err
		}
	}

	return scanner.Err()
}

// UnmarshalSSEStream reads an SSE stream and unmarshals each data line into T.
// Each successfully parsed event is sent on the returned channel.
// The channel is closed when the stream ends or an error occurs.
func UnmarshalSSEStream[T any](ctx context.Context, body io.Reader) (<-chan T, error) {
	ch := make(chan T, 64)
	go func() {
		defer close(ch)

		err := ReadSSEStream(ctx, body, func(data []byte) error {
			var event T
			if err := json.Unmarshal(data, &event); err != nil {
				return nil // skip unparseable events
			}
			select {
			case ch <- event:
			case <-ctx.Done():
				return ctx.Err()
			}
			return nil
		})
		if err != nil && ctx.Err() == nil {
			// Stream error (not context cancellation) — best effort send
			_ = err
		}
	}()

	return ch, nil
}
