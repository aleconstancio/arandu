/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package gateway

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/gateway/messaging"
)

func TestOutboundMessageSerialization(t *testing.T) {
	msg := OutboundMessage{
		ChannelID:   "ch-123",
		Content:     "hello world",
		Attachments: []string{"https://example.com/file.png"},
		Metadata:    map[string]any{"key": "value"},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded OutboundMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.ChannelID != msg.ChannelID {
		t.Errorf("ChannelID = %q, want %q", decoded.ChannelID, msg.ChannelID)
	}
	if decoded.Content != msg.Content {
		t.Errorf("Content = %q, want %q", decoded.Content, msg.Content)
	}
	if len(decoded.Attachments) != len(msg.Attachments) {
		t.Errorf("Attachments len = %d, want %d", len(decoded.Attachments), len(msg.Attachments))
	}
	if decoded.Metadata["key"] != "value" {
		t.Errorf("Metadata[key] = %v, want %q", decoded.Metadata["key"], "value")
	}
}

func TestOutboundMessageOmitEmpty(t *testing.T) {
	msg := OutboundMessage{
		ChannelID: "ch-1",
		Content:   "test",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal raw: %v", err)
	}

	if _, ok := raw["attachments"]; ok {
		t.Error("attachments should be omitted when nil")
	}
	if _, ok := raw["metadata"]; ok {
		t.Error("metadata should be omitted when nil")
	}
}

func TestBotProfileSerialization(t *testing.T) {
	profile := BotProfile{
		DisplayName: "TalosBot",
		AvatarURL:   "https://example.com/avatar.png",
	}

	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded BotProfile
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.DisplayName != profile.DisplayName {
		t.Errorf("DisplayName = %q, want %q", decoded.DisplayName, profile.DisplayName)
	}
	if decoded.AvatarURL != profile.AvatarURL {
		t.Errorf("AvatarURL = %q, want %q", decoded.AvatarURL, profile.AvatarURL)
	}
}

func TestBotProfileOmitEmptyAvatar(t *testing.T) {
	profile := BotProfile{
		DisplayName: "TalosBot",
	}

	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal raw: %v", err)
	}

	if _, ok := raw["avatar_url"]; ok {
		t.Error("avatar_url should be omitted when empty")
	}
}

// Mock implementations for compile-time interface checks

type MockMessenger struct{}

func (m *MockMessenger) SendMessage(ctx context.Context, msg messaging.OutboundMessage) (string, error) {
	return "", nil
}

var _ Messenger = (*MockMessenger)(nil)

type MockSendReply struct{}

func (m *MockSendReply) SendReply(ctx context.Context, msg messaging.OutboundMessage, replyTo string) (string, error) {
	return "", nil
}

var _ SendReply = (*MockSendReply)(nil)

type MockProfileSyncer struct{}

func (m *MockProfileSyncer) SyncProfile(ctx context.Context, channelID string, profile messaging.BotProfile) error {
	return nil
}

var _ ProfileSyncer = (*MockProfileSyncer)(nil)

type MockTypingIndicator struct{}

func (m *MockTypingIndicator) ShowTyping(ctx context.Context, channelID string) error {
	return nil
}

var _ TypingIndicator = (*MockTypingIndicator)(nil)

type MockReactionProvider struct{}

func (m *MockReactionProvider) SetReactions(ctx context.Context, messageID string, reactions []string) error {
	return nil
}

var _ ReactionProvider = (*MockReactionProvider)(nil)
