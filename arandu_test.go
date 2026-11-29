package arandu_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aleconstancio/arandu"
)

func TestScopeContextPropagation(t *testing.T) {
	if _, ok := arandu.ScopeFrom(context.Background()); ok {
		t.Fatal("expected no scope in background context")
	}
	if err := (arandu.Scope{}).Validate(); err == nil {
		t.Fatal("expected empty scope validation error")
	}
	want := arandu.Scope{TenantID: "t1", SpaceID: "s1", AgentID: "a1", ActorID: "u1"}
	ctx := arandu.WithScope(context.Background(), want)
	got, ok := arandu.ScopeFrom(ctx)
	if !ok || got != want {
		t.Fatalf("got (%+v, %v), want (%+v, true)", got, ok, want)
	}
}

func TestMinTrustMonotonic(t *testing.T) {
	if got := arandu.MinTrust(arandu.TrustHumanArbitrated, arandu.TrustUntrustedExternal); got != arandu.TrustUntrustedExternal {
		t.Fatalf("MinTrust = %v, want untrusted_external", got)
	}
}

func TestApplyPatch(t *testing.T) {
	doc := json.RawMessage(`{"title":"Draft","meta":{"status":"open"}}`)
	patched, err := arandu.ApplyPatch(doc, []arandu.PatchOp{
		{Op: arandu.PatchReplace, Path: "/title", Value: json.RawMessage(`"Final"`)},
		{Op: arandu.PatchAdd, Path: "/meta/owner", Value: json.RawMessage(`"u1"`)},
		{Op: arandu.PatchRemove, Path: "/meta/status"},
	})
	if err != nil {
		t.Fatalf("ApplyPatch error: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(patched, &m); err != nil {
		t.Fatal(err)
	}
	if m["title"] != "Final" {
		t.Fatalf("title = %v, want Final", m["title"])
	}
	meta := m["meta"].(map[string]any)
	if meta["owner"] != "u1" {
		t.Fatalf("owner = %v, want u1", meta["owner"])
	}
	if _, exists := meta["status"]; exists {
		t.Fatal("expected status removed")
	}
}

func TestEventRoundTrip(t *testing.T) {
	ev, err := arandu.NewEvent(arandu.EventTextDelta, arandu.TextDeltaPayload{Content: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := arandu.DecodeEvent[arandu.TextDeltaPayload](ev)
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "hello" {
		t.Fatalf("got %q, want hello", got.Content)
	}
}
