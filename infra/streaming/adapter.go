package streaming

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aleconstancio/thoth/providers/llmiface"
)

// ChunkAdapter converts an llmiface.StreamChunk into a streaming.Event.
func ChunkAdapter(chunk llmiface.StreamChunk) Event {
	return Event{
		Event: "chunk",
		Data: ChunkEvent{
			Content:      chunk.Delta,
			FinishReason: chunk.FinishReason,
		},
	}
}

// StreamToSSE reads from a StreamChunk channel and writes SSE events to w.
// It sets standard SSE headers and flushes after each event. Returns on context
// cancellation, channel close, or write error.
func StreamToSSE(ctx context.Context, chunks <-chan llmiface.StreamChunk, w http.ResponseWriter) error {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("streaming unsupported: ResponseWriter does not implement Flusher")
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher.Flush()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case chunk, ok := <-chunks:
			if !ok {
				return writeSSEEvent(w, Event{Event: "done"})
			}
			if chunk.Err != nil {
				_ = writeSSEEvent(w, Event{
					Event: "error",
					Data:  ErrorEvent{Code: "STREAM_ERROR", Message: chunk.Err.Error()},
				})
				return chunk.Err
			}
			event := ChunkAdapter(chunk)
			if err := writeSSEEvent(w, event); err != nil {
				return err
			}
			flusher.Flush()
		}
	}
}

// writeSSEEvent serializes an Event to SSE wire format and writes it.
func writeSSEEvent(w http.ResponseWriter, event Event) error {
	data, err := json.Marshal(event.Data)
	if err != nil {
		return err
	}

	if event.ID != "" {
		if _, err := fmt.Fprintf(w, "id: %s\n", event.ID); err != nil {
			return err
		}
	}

	if event.Event != "" {
		if _, err := fmt.Fprintf(w, "event: %s\n", event.Event); err != nil {
			return err
		}
	}

	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	return err
}
