/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package gateway

import (
	"context"

	"github.com/aleconstancio/thoth/go-libs/persona"
)

// GatewayRepository defines the data access layer for the gateway.
// It composes focused repository interfaces following Interface Segregation.
// Consumers that only need a subset can depend on the individual interfaces
// (MemoryRepository, MessageRepository, ConfigRepository, etc.).
type GatewayRepository interface {
	MemoryRepository
	MessageRepository
	StateRepository
	ConfigRepository
	BudgetRepository
	TurnRepository
	ProfileRepository

	// Persona repository (for resolver)
	GetCoreIdentityProfile(id string) (persona.CoreIdentityProfile, error)
	GetPersonaOverlay(id string) (persona.PersonaOverlay, error)
	GetPersonaPolicy(channelID string) (persona.PersonaPolicy, error)
	ListPersonaOverlays(identityID string) ([]persona.PersonaOverlay, error)
	ListAdaptivePersonaMemories(channelID string) ([]persona.AdaptivePersonaMemory, error)
}

// LLMClient defines the interface for LLM completion providers.
type LLMClient interface {
	Complete(ctx context.Context, messages []LLMMessage, stop []string, opts LLMRequestOptions) (LLMCompletion, error)
}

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
