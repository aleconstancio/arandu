package streaming

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aleconstancio/talos/providers/llmiface"
)

func TestChunkAdapter(t *testing.T) {
	chunk := llmiface.StreamChunk{
		Delta:        "hello",
		FinishReason: "stop",
	}

	event := ChunkAdapter(chunk)

	if event.Event != "chunk" {
		t.Errorf("Event type = %q, want %q", event.Event, "chunk")
	}

	chunkEvent, ok := event.Data.(ChunkEvent)
	if !ok {
		t.Fatalf("Data is not ChunkEvent, got %T", event.Data)
	}
	if chunkEvent.Content != "hello" {
		t.Errorf("Content = %q, want %q", chunkEvent.Content, "hello")
	}
	if chunkEvent.FinishReason != "stop" {
		t.Errorf("FinishReason = %q, want %q", chunkEvent.FinishReason, "stop")
	}
}

func TestChunkAdapterEmpty(t *testing.T) {
	event := ChunkAdapter(llmiface.StreamChunk{})

	chunkEvent, ok := event.Data.(ChunkEvent)
	if !ok {
		t.Fatalf("Data is not ChunkEvent, got %T", event.Data)
	}
	if chunkEvent.Content != "" {
		t.Errorf("Content = %q, want empty", chunkEvent.Content)
	}
	if chunkEvent.FinishReason != "" {
		t.Errorf("FinishReason = %q, want empty", chunkEvent.FinishReason)
	}
}

func TestStreamToSSE(t *testing.T) {
	chunks := make(chan llmiface.StreamChunk, 2)
	chunks <- llmiface.StreamChunk{Delta: "foo"}
	chunks <- llmiface.StreamChunk{Delta: "bar"}
	close(chunks)

	rec := httptest.NewRecorder()
	err := StreamToSSE(context.Background(), chunks, rec)
	if err != nil {
		t.Fatalf("StreamToSSE: %v", err)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q, want %q", ct, "text/event-stream")
	}

	body := rec.Body.String()
	if !strings.Contains(body, "event: chunk") {
		t.Errorf("expected 'event: chunk' in output")
	}
	if !strings.Contains(body, `"content":"foo"`) {
		t.Errorf("expected foo content in output")
	}
	if !strings.Contains(body, `"content":"bar"`) {
		t.Errorf("expected bar content in output")
	}
	if !strings.Contains(body, "event: done") {
		t.Errorf("expected 'event: done' sentinel")
	}
}

func TestStreamToSSEChunkError(t *testing.T) {
	chunks := make(chan llmiface.StreamChunk, 1)
	chunks <- llmiface.StreamChunk{Err: errors.New("boom")}
	close(chunks)

	rec := httptest.NewRecorder()
	err := StreamToSSE(context.Background(), chunks, rec)
	if err == nil {
		t.Fatal("expected error from chunk error")
	}
	if err.Error() != "boom" {
		t.Errorf("error = %q, want %q", err.Error(), "boom")
	}

	body := rec.Body.String()
	if !strings.Contains(body, "event: error") {
		t.Errorf("expected 'event: error' in output")
	}
}

func TestStreamToSSEContextCancel(t *testing.T) {
	chunks := make(chan llmiface.StreamChunk)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	rec := httptest.NewRecorder()
	err := StreamToSSE(ctx, chunks, rec)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestStreamToSSENoFlusher(t *testing.T) {
	w := &noFlushWriter{}
	chunks := make(chan llmiface.StreamChunk)
	close(chunks)

	err := StreamToSSE(context.Background(), chunks, w)
	if err == nil {
		t.Fatal("expected error for non-Flusher writer")
	}
}

func TestWriteSSEEvent(t *testing.T) {
	rec := httptest.NewRecorder()
	err := writeSSEEvent(rec, Event{
		ID:    "123",
		Event: "test",
		Data:  ChunkEvent{Content: "hi"},
	})
	if err != nil {
		t.Fatalf("writeSSEEvent: %v", err)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "id: 123\n") {
		t.Errorf("expected id line in output")
	}
	if !strings.Contains(body, "event: test\n") {
		t.Errorf("expected event line in output")
	}
	if !strings.Contains(body, `"content":"hi"`) {
		t.Errorf("expected data payload in output")
	}
}

func TestWriteSSEEventNoID(t *testing.T) {
	rec := httptest.NewRecorder()
	err := writeSSEEvent(rec, Event{Event: "ping", Data: "ok"})
	if err != nil {
		t.Fatalf("writeSSEEvent: %v", err)
	}

	body := rec.Body.String()
	if strings.Contains(body, "id:") {
		t.Errorf("expected no id line, got: %s", body)
	}
}

// noFlushWriter is an http.ResponseWriter that does not implement http.Flusher.
type noFlushWriter struct{ header http.Header }

func (w *noFlushWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}
func (w *noFlushWriter) Write(b []byte) (int, error) { return len(b), nil }
func (w *noFlushWriter) WriteHeader(int)              {}
