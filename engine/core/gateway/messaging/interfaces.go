/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package messaging

import (
	"context"

	"github.com/aleconstancio/talos/v2/domain"
)

// Gateway-level interfaces for messaging and platform interactions.

// Messenger sends messages to channels.
type Messenger interface {
	SendMessage(ctx context.Context, msg OutboundMessage) (string, error)
}

// SendReply sends a reply to a specific message.
type SendReply interface {
	SendReply(ctx context.Context, msg OutboundMessage, replyTo string) (string, error)
}

// ProfileSyncer syncs the bot's profile on the platform.
type ProfileSyncer interface {
	SyncProfile(ctx context.Context, channelID string, profile BotProfile) error
}

// TypingIndicator shows typing status.
type TypingIndicator interface {
	ShowTyping(ctx context.Context, channelID string) error
}

// ReactionProvider manages message reactions.
type ReactionProvider interface {
	SetReactions(ctx context.Context, messageID string, reactions []string) error
}

// OutboundMessage is a platform-agnostic message envelope.
type OutboundMessage = domain.OutboundMessage

// BotProfile is the bot's display identity.
type BotProfile = domain.BotProfile
