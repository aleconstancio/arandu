package gateway

import (
	"testing"
	"time"
)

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
