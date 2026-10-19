package arandu

import (
	"encoding/json"
	"strings"
	"testing"
)

// raw marshals a payload into the json.RawMessage a StreamEvent would carry.
func raw(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return b
}

func TestStreamEventAsConnected(t *testing.T) {
	e := StreamEvent{Type: StreamEventConnected, Payload: raw(t, ConnectedPayload{SessionID: "s1"})}
	got, err := e.AsConnected()
	if err != nil {
		t.Fatalf("AsConnected: %v", err)
	}
	if got.SessionID != "s1" {
		t.Errorf("SessionID: got %q want %q", got.SessionID, "s1")
	}
}

func TestStreamEventAsChunk(t *testing.T) {
	e := StreamEvent{Type: StreamEventChunk, Payload: raw(t, ChunkPayload{Content: "hello"})}
	got, err := e.AsChunk()
	if err != nil {
		t.Fatalf("AsChunk: %v", err)
	}
	if got.Content != "hello" {
		t.Errorf("Content: got %q want %q", got.Content, "hello")
	}
}

func TestStreamEventAsDone(t *testing.T) {
	e := StreamEvent{Type: StreamEventDone, Payload: raw(t, DonePayload{SessionID: "s1", Text: "full"})}
	got, err := e.AsDone()
	if err != nil {
		t.Fatalf("AsDone: %v", err)
	}
	if got.SessionID != "s1" || got.Text != "full" {
		t.Errorf("got %+v want {SessionID:s1 Text:full}", got)
	}
}

func TestStreamEventAsError(t *testing.T) {
	e := StreamEvent{Type: StreamEventError, Payload: raw(t, ErrorPayload{Message: "boom"})}
	got, err := e.AsError()
	if err != nil {
		t.Fatalf("AsError: %v", err)
	}
	if got.Message != "boom" {
		t.Errorf("Message: got %q want %q", got.Message, "boom")
	}
}

func TestStreamEventAsToolCallStart(t *testing.T) {
	e := StreamEvent{Type: StreamEventToolCallStart, Payload: raw(t, ToolCallStartPayload{ID: "c1", Name: "search"})}
	got, err := e.AsToolCallStart()
	if err != nil {
		t.Fatalf("AsToolCallStart: %v", err)
	}
	if got.ID != "c1" || got.Name != "search" {
		t.Errorf("got %+v want {ID:c1 Name:search}", got)
	}
}

func TestStreamEventAsToolCallDelta(t *testing.T) {
	e := StreamEvent{Type: StreamEventToolCallDelta, Payload: raw(t, ToolCallDeltaPayload{ID: "c1", Arguments: `{"q":`})}
	got, err := e.AsToolCallDelta()
	if err != nil {
		t.Fatalf("AsToolCallDelta: %v", err)
	}
	if got.ID != "c1" || got.Arguments != `{"q":` {
		t.Errorf("got %+v", got)
	}
}

func TestStreamEventAsToolCallEnd(t *testing.T) {
	e := StreamEvent{Type: StreamEventToolCallEnd, Payload: raw(t, ToolCallEndPayload{ID: "c1", Name: "search", Arguments: `{"q":"*"}`})}
	got, err := e.AsToolCallEnd()
	if err != nil {
		t.Fatalf("AsToolCallEnd: %v", err)
	}
	if got.ID != "c1" || got.Name != "search" || got.Arguments != `{"q":"*"}` {
		t.Errorf("got %+v", got)
	}
}

func TestStreamEventAsToolResult(t *testing.T) {
	payload := ToolResultPayload{ID: "c1", Name: "search", Output: json.RawMessage(`{"count":5}`), IsError: true}
	e := StreamEvent{Type: StreamEventToolResult, Payload: raw(t, payload)}
	got, err := e.AsToolResult()
	if err != nil {
		t.Fatalf("AsToolResult: %v", err)
	}
	if got.ID != "c1" || got.Name != "search" || !got.IsError {
		t.Errorf("got %+v", got)
	}
	if string(got.Output) != `{"count":5}` {
		t.Errorf("Output: got %s want %s", got.Output, `{"count":5}`)
	}
}

func TestStreamEventAsMemoryRef(t *testing.T) {
	e := StreamEvent{Type: StreamEventMemoryRef, Payload: raw(t, MemoryRefPayload{ID: "m1", Preview: "ctx", EstimatedTokens: 42, Pinned: true})}
	got, err := e.AsMemoryRef()
	if err != nil {
		t.Fatalf("AsMemoryRef: %v", err)
	}
	if got.ID != "m1" || got.Preview != "ctx" || got.EstimatedTokens != 42 || !got.Pinned {
		t.Errorf("got %+v", got)
	}
}

func TestStreamEventAsReasoning(t *testing.T) {
	e := StreamEvent{Type: StreamEventReasoning, Payload: raw(t, ReasoningPayload{Text: "think", Confidence: 0.75})}
	got, err := e.AsReasoning()
	if err != nil {
		t.Fatalf("AsReasoning: %v", err)
	}
	if got.Text != "think" || got.Confidence != 0.75 {
		t.Errorf("got %+v", got)
	}
}

func TestStreamEventHelpers_EmptyPayload(t *testing.T) {
	e := StreamEvent{Type: StreamEventToolCallStart}
	if _, err := e.AsToolCallStart(); err == nil {
		t.Fatal("expected error for empty payload, got nil")
	}
}

func TestStreamEventHelpers_MalformedPayload(t *testing.T) {
	e := StreamEvent{Type: StreamEventToolResult, Payload: json.RawMessage(`{not json`)}
	if _, err := e.AsToolResult(); err == nil {
		t.Fatal("expected error for malformed payload, got nil")
	}
}

// TestStreamEventJSONShape locks the public JSON contract: the typed helpers
// must not have changed how a StreamEvent marshals on the wire.
func TestStreamEventJSONShape(t *testing.T) {
	e := StreamEvent{Type: StreamEventToolCallStart, Payload: raw(t, ToolCallStartPayload{ID: "c1", Name: "search"})}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal StreamEvent: %v", err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal StreamEvent: %v", err)
	}
	if _, ok := m["type"]; !ok {
		t.Error(`missing "type" key`)
	}
	if _, ok := m["payload"]; !ok {
		t.Error(`missing "payload" key`)
	}
	if _, ok := m["content"]; ok {
		t.Error(`unexpected "content" key when Content is empty`)
	}
	if !strings.Contains(string(m["payload"]), `"name":"search"`) {
		t.Errorf("payload not preserved: %s", m["payload"])
	}
}

// TestStreamEventJSONShape_ContentIncluded verifies content survives when set.
func TestStreamEventJSONShape_ContentIncluded(t *testing.T) {
	e := StreamEvent{Type: StreamEventChunk, Content: "hi"}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal StreamEvent: %v", err)
	}
	if !strings.Contains(string(b), `"content":"hi"`) {
		t.Errorf("content missing from JSON: %s", b)
	}
}
