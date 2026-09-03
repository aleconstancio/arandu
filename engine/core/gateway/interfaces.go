/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package gateway

import "github.com/aleconstancio/arandu/v2/engine/core/gateway/messaging"

// Re-export messaging interfaces for backward compatibility.

// Messenger sends messages to channels.
type Messenger = messaging.Messenger

// SendReply sends a reply to a specific message.
type SendReply = messaging.SendReply

// ProfileSyncer syncs the bot's profile on the platform.
type ProfileSyncer = messaging.ProfileSyncer

// TypingIndicator shows typing status.
type TypingIndicator = messaging.TypingIndicator

// ReactionProvider manages message reactions.
type ReactionProvider = messaging.ReactionProvider
