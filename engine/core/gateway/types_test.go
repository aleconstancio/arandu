package gateway

import (
	"encoding/json"
	"testing"
	"time"
)

func TestOutboundMessageJSON(t *testing.T) {
	msg := OutboundMessage{
		ChannelID:   "ch-1",
		Content:     "hello",
		Attachments: []string{"file1.pdf"},
		Metadata:    map[string]any{"key": "value"},
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	var decoded OutboundMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if decoded.ChannelID != "ch-1" {
		t.Errorf("ChannelID = %q", decoded.ChannelID)
	}
	if len(decoded.Attachments) != 1 {
		t.Errorf("expected 1 attachment, got %d", len(decoded.Attachments))
	}
	if decoded.Metadata["key"] != "value" {
		t.Errorf("Metadata = %v", decoded.Metadata)
	}
}

func TestOutboundMessageRoundTrip(t *testing.T) {
	original := OutboundMessage{
		ChannelID: "ch-1",
		Content:   "test content",
	}
	data, _ := json.Marshal(original)
	var restored OutboundMessage
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if restored.ChannelID != original.ChannelID {
		t.Errorf("ChannelID mismatch")
	}
	if restored.Content != original.Content {
		t.Errorf("Content mismatch")
	}
}

func TestWorkingMessageWithMetadata(t *testing.T) {
	msg := WorkingMessage{
		ID:        1,
		Content:   "test",
		ChannelID: "ch-1",
		Timestamp: time.Now(),
		Metadata: map[string]any{
			"diagnostic": MessageDiagnostic{
				InternalMonologue: "thinking...",
			},
		},
	}
	if msg.ID != 1 {
		t.Errorf("ID = %d", msg.ID)
	}
	if msg.Metadata["diagnostic"] == nil {
		t.Errorf("expected diagnostic in metadata")
	}
}

func TestMemberProfileSerialization(t *testing.T) {
	profile := MemberProfile{
		Name:       "Alice",
		ExternalID: "ext-123",
		Age:        30,
		Roles:      []string{"admin", "mod"},
	}
	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	var decoded MemberProfile
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if decoded.Name != "Alice" {
		t.Errorf("Name = %q", decoded.Name)
	}
	if decoded.Age != 30 {
		t.Errorf("Age = %d", decoded.Age)
	}
	if len(decoded.Roles) != 2 {
		t.Errorf("expected 2 roles, got %d", len(decoded.Roles))
	}
}

func TestGatewayStateSerialization(t *testing.T) {
	now := time.Now()
	state := GatewayState{
		ChannelID:       "ch-1",
		IsAmbientActive: true,
	}
	data, _ := json.Marshal(state)
	var decoded GatewayState
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if !decoded.IsAmbientActive {
		t.Error("expected IsAmbientActive = true")
	}
	_ = now
}
