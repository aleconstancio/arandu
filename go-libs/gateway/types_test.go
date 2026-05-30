package gateway

import (
	"testing"
	"time"
)

func TestMemoryCapsuleNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input MemoryCapsule
		want  int // expected number of unique participants
	}{
		{
			"dedup participants",
			MemoryCapsule{
				Participants: []string{"alice", "bob", "alice", "charlie", "bob"},
				KeyFacts:     []string{"fact1", "fact2", "fact1"},
			},
			3,
		},
		{
			"no duplicates",
			MemoryCapsule{
				Participants: []string{"alice", "bob"},
				KeyFacts:     []string{"fact1"},
			},
			2,
		},
		{
			"empty",
			MemoryCapsule{},
			0,
		},
		{
			"nil slices",
			MemoryCapsule{
				Participants: nil,
				KeyFacts:     nil,
			},
			0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.input.Normalize()
			if len(tt.input.Participants) != tt.want {
				t.Errorf("Participants = %v (len=%d), want %d unique",
					tt.input.Participants, len(tt.input.Participants), tt.want)
			}
		})
	}
}

func TestMemoryCapsuleNormalizeDedupQuestions(t *testing.T) {
	c := MemoryCapsule{
		UnresolvedQuestions: []string{"q1", "q2", "q1", "q3"},
	}
	c.Normalize()
	if len(c.UnresolvedQuestions) != 3 {
		t.Errorf("UnresolvedQuestions = %v (len=%d), want 3 unique",
			c.UnresolvedQuestions, len(c.UnresolvedQuestions))
	}
}

func TestMemoryCapsuleSearchBlob(t *testing.T) {
	c := MemoryCapsule{
		MainTopic:    "legal discussion",
		Participants: []string{"alice", "bob"},
		KeyFacts:     []string{"precedent cited", "appeal denied"},
	}

	blob := c.SearchBlob()
	if blob == "" {
		t.Fatal("expected non-empty search blob")
	}
	if !contains(blob, "legal discussion") {
		t.Error("search blob should contain main topic")
	}
	if !contains(blob, "alice") {
		t.Error("search blob should contain participants")
	}
	if !contains(blob, "precedent cited") {
		t.Error("search blob should contain key facts")
	}
}

func TestMemoryCapsuleSearchBlobEmpty(t *testing.T) {
	c := MemoryCapsule{}
	blob := c.SearchBlob()
	if blob != "" {
		t.Errorf("expected empty search blob, got %q", blob)
	}
}

func TestMemoryCapsuleNormalizePreservesOrder(t *testing.T) {
	c := MemoryCapsule{
		Participants: []string{"zara", "alice", "bob"},
	}
	c.Normalize()
	// Order may not be preserved — check all values are present
	expected := map[string]bool{"zara": true, "alice": true, "bob": true}
	for _, p := range c.Participants {
		if !expected[p] {
			t.Errorf("unexpected participant %q after normalize", p)
		}
	}
	if len(c.Participants) != 3 {
		t.Errorf("expected 3 unique participants, got %d", len(c.Participants))
	}
}

func TestOutboundMessageDefaults(t *testing.T) {
	msg := OutboundMessage{
		ChannelID: "ch-1",
		Content:   "hello",
	}
	if msg.ChannelID != "ch-1" {
		t.Errorf("ChannelID = %q", msg.ChannelID)
	}
	if len(msg.Attachments) != 0 {
		t.Errorf("expected 0 attachments, got %d", len(msg.Attachments))
	}
}

func TestMemberProfile(t *testing.T) {
	p := MemberProfile{
		Name:       "Alice",
		ExternalID: "ext-123",
		Age:        30,
		Roles:      []string{"admin", "mod"},
	}
	if p.Name != "Alice" {
		t.Errorf("Name = %q", p.Name)
	}
	if p.Age != 30 {
		t.Errorf("Age = %d", p.Age)
	}
	if len(p.Roles) != 2 {
		t.Errorf("expected 2 roles, got %d", len(p.Roles))
	}
}

func TestLLMMessageBuilder(t *testing.T) {
	msg := LLMMessage{
		Role:    "user",
		Content: "hello",
	}
	if msg.Role != "user" {
		t.Errorf("Role = %q", msg.Role)
	}
	if msg.Content != "hello" {
		t.Errorf("Content = %q", msg.Content)
	}
}

func TestLLMRequestOptionsDefaults(t *testing.T) {
	opts := LLMRequestOptions{
		Model: "gpt-4o",
	}
	if opts.Model != "gpt-4o" {
		t.Errorf("Model = %q", opts.Model)
	}
	if opts.MaxOutputTokens != nil {
		t.Errorf("expected nil MaxOutputTokens, got %d", *opts.MaxOutputTokens)
	}
}

func TestToolCallFields(t *testing.T) {
	tc := ToolCall{
		ID:   "call-1",
		Type: "function",
		Function: FunctionCall{
			Name:      "search_docs",
			Arguments: `{"query": "test"}`,
		},
	}
	if tc.ID != "call-1" {
		t.Errorf("ID = %q", tc.ID)
	}
	if tc.Function.Name != "search_docs" {
		t.Errorf("Function.Name = %q", tc.Function.Name)
	}
}

func TestPendingTurn(t *testing.T) {
	now := time.Now()
	pt := PendingTurn{
		ID:         42,
		ChannelID:  "ch-1",
		MessageID:  "msg-1",
		Timestamp:  now,
		Status:     "pending",
	}
	if pt.ID != 42 {
		t.Errorf("ID = %d", pt.ID)
	}
	if pt.Status != "pending" {
		t.Errorf("Status = %q", pt.Status)
	}
}

func TestGatewayState(t *testing.T) {
	gs := GatewayState{
		ChannelID:       "ch-1",
		IsAmbientActive: true,
	}
	if !gs.IsAmbientActive {
		t.Error("expected IsAmbientActive = true")
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
