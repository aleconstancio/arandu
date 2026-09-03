package messaging

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/domain"
)

// Mock implementation for testing interfaces
type mockMessenger struct{}

func (m *mockMessenger) SendMessage(ctx context.Context, msg OutboundMessage) (string, error) {
	return "msg-123", nil
}

type mockSendReply struct{}

func (m *mockSendReply) SendReply(ctx context.Context, msg OutboundMessage, replyTo string) (string, error) {
	return "reply-123", nil
}

type mockProfileSyncer struct{}

func (m *mockProfileSyncer) SyncProfile(ctx context.Context, channelID string, profile BotProfile) error {
	return nil
}

type mockTypingIndicator struct{}

func (m *mockTypingIndicator) ShowTyping(ctx context.Context, channelID string) error {
	return nil
}

type mockReactionProvider struct{}

func (m *mockReactionProvider) SetReactions(ctx context.Context, messageID string, reactions []string) error {
	return nil
}

func TestMessengerInterface(t *testing.T) {
	var _ Messenger = (*mockMessenger)(nil)
}

func TestSendReplyInterface(t *testing.T) {
	var _ SendReply = (*mockSendReply)(nil)
}

func TestProfileSyncerInterface(t *testing.T) {
	var _ ProfileSyncer = (*mockProfileSyncer)(nil)
}

func TestTypingIndicatorInterface(t *testing.T) {
	var _ TypingIndicator = (*mockTypingIndicator)(nil)
}

func TestReactionProviderInterface(t *testing.T) {
	var _ ReactionProvider = (*mockReactionProvider)(nil)
}

func TestOutboundMessageAlias(t *testing.T) {
	// Verify OutboundMessage is an alias for domain.OutboundMessage
	msg := OutboundMessage{
		ChannelID: "ch-123",
		Content:   "hello",
	}

	// Should work as domain.OutboundMessage
	var _ domain.OutboundMessage = msg
}

func TestBotProfileAlias(t *testing.T) {
	// Verify BotProfile is an alias for domain.BotProfile
	profile := BotProfile{
		DisplayName: "TestBot",
	}

	// Should work as domain.BotProfile
	var _ domain.BotProfile = profile
}
