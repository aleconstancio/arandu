package runs_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/behavior/run"
)

type sseFrame struct {
	ID    string
	Event string
	Data  string
}

func parseSSE(t *testing.T, raw string) []sseFrame {
	t.Helper()
	frames := make([]sseFrame, 0)
	for _, block := range strings.Split(strings.TrimSpace(raw), "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" || strings.HasPrefix(block, ":") {
			continue
		}
		var frame sseFrame
		dataLines := make([]string, 0, 1)
		for _, line := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(line, "id: "):
				frame.ID = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "event: "):
				frame.Event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				dataLines = append(dataLines, strings.TrimPrefix(line, "data: "))
			case strings.HasPrefix(line, "retry: "):
			default:
				t.Fatalf("unexpected SSE line %q", line)
			}
		}
		frame.Data = strings.Join(dataLines, "\n")
		frames = append(frames, frame)
	}
	return frames
}

func getStream(t *testing.T, url, tenantID string, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("new stream request: %v", err)
	}
	req.Header.Set("X-Test-Tenant", tenantID)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("stream request: %v", err)
	}
	return resp
}

func TestSSEReplay(t *testing.T) {
	e := newTestEnv(t)
	created := createDirect(t, e, tenantA, "goal")
	for i := 1; i <= 3; i++ {
		appendDirect(t, e, tenantA, created.ID, "run.delta", map[string]int{"n": i})
	}
	server := httptest.NewServer(e.handler)
	defer server.Close()

	t.Run("after_sequence", func(t *testing.T) {
		resp := getStream(t, server.URL+"/v1/runs/"+created.ID+"/events?after_sequence=1&follow=false", tenantA,
			map[string]string{"Accept": "text/event-stream"})
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d", resp.StatusCode)
		}
		if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/event-stream") {
			t.Errorf("content type = %q, want text/event-stream", contentType)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read stream: %v", err)
		}
		frames := parseSSE(t, string(body))
		if len(frames) != 2 {
			t.Fatalf("frames = %d, want 2 (%s)", len(frames), string(body))
		}
		for i, want := range []int64{2, 3} {
			var event run.RunEvent
			if err := json.Unmarshal([]byte(frames[i].Data), &event); err != nil {
				t.Fatalf("decode event: %v", err)
			}
			if event.Sequence != want {
				t.Errorf("frame %d sequence = %d, want %d", i, event.Sequence, want)
			}
			if frames[i].ID != strconv.FormatInt(want, 10) {
				t.Errorf("frame %d id = %q, want %d", i, frames[i].ID, want)
			}
			if event.Type != "run.delta" {
				t.Errorf("frame %d type = %q, want run.delta", i, event.Type)
			}
		}
		if frames[0].ID == frames[1].ID {
			t.Error("duplicate SSE frame ids")
		}
	})

	t.Run("last_event_id", func(t *testing.T) {
		resp := getStream(t, server.URL+"/v1/runs/"+created.ID+"/events?follow=false", tenantA,
			map[string]string{"Accept": "text/event-stream", "Last-Event-ID": "2"})
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read stream: %v", err)
		}
		frames := parseSSE(t, string(body))
		if len(frames) != 1 || frames[0].ID != "3" {
			t.Fatalf("frames = %+v, want only sequence 3", frames)
		}
	})

	t.Run("default is SSE", func(t *testing.T) {
		resp := getStream(t, server.URL+"/v1/runs/"+created.ID+"/events?follow=false", tenantA, nil)
		defer resp.Body.Close()
		if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/event-stream") {
			t.Errorf("content type = %q, want text/event-stream", contentType)
		}
	})
}

func TestSSELiveEvent(t *testing.T) {
	e := newTestEnv(t, runs.WithPollInterval(5*time.Millisecond), runs.WithHeartbeatInterval(0))
	created := createDirect(t, e, tenantA, "goal")
	server := httptest.NewServer(e.handler)
	defer server.Close()

	resp := getStream(t, server.URL+"/v1/runs/"+created.ID+"/events?follow=true", tenantA,
		map[string]string{"Accept": "text/event-stream"})
	defer resp.Body.Close()

	appendDirect(t, e, tenantA, created.ID, "run.delta", map[string]int{"n": 1})

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var event run.RunEvent
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &event); err != nil {
			t.Fatalf("decode live event: %v", err)
		}
		if event.Sequence != 1 || event.Type != "run.delta" {
			t.Errorf("live event = %+v", event)
		}
		return
	}
	t.Fatalf("stream ended before a live event arrived: %v", scanner.Err())
}

func TestSSEHeartbeatAndDisconnect(t *testing.T) {
	e := newTestEnv(t, runs.WithHeartbeatInterval(10*time.Millisecond), runs.WithPollInterval(5*time.Millisecond))
	created := createDirect(t, e, tenantA, "goal")
	server := httptest.NewServer(e.handler)
	defer server.Close()

	resp := getStream(t, server.URL+"/v1/runs/"+created.ID+"/events?follow=true", tenantA,
		map[string]string{"Accept": "text/event-stream"})
	scanner := bufio.NewScanner(resp.Body)
	deadline := time.Now().Add(2 * time.Second)
	heartbeat := false
	for time.Now().Before(deadline) && scanner.Scan() {
		if scanner.Text() == ": heartbeat" {
			heartbeat = true
			break
		}
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatalf("close stream: %v", err)
	}
	if !heartbeat {
		t.Fatalf("no heartbeat before timeout (scan error: %v)", scanner.Err())
	}

	// A client disconnect stops the stream but must not cancel durable work.
	item, err := e.store.Get(context.Background(), tenantA, created.ID)
	if err != nil {
		t.Fatalf("get run after disconnect: %v", err)
	}
	if item.Status != run.StatusQueued {
		t.Errorf("run status after disconnect = %q, want queued", item.Status)
	}
}

func TestStreamStopsOnDisconnect(t *testing.T) {
	e := newTestEnv(t)
	created := createDirect(t, e, tenantA, "goal")

	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/runs/"+created.ID+"/events?follow=true", nil)
	req.Header.Set("X-Test-Tenant", tenantA)
	req.Header.Set("Accept", "text/event-stream")
	rec := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		e.handler.ServeHTTP(rec, req)
		close(done)
	}()
	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("stream handler did not stop after request context cancellation")
	}
}
