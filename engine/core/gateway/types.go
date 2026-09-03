/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package gateway

import "github.com/aleconstancio/arandu/v2/domain"

// LLM-related types (Message, RequestOptions, StreamChunk, LLMClient) are defined
// in gateway.go to avoid importing llmiface for domain-level types.

type WorkingMessage = domain.WorkingMessage
type MemberProfile = domain.MemberProfile
type GatewayState = domain.GatewayState
type PendingTurn = domain.PendingTurn
type OutboundMessage = domain.OutboundMessage
type BotProfile = domain.BotProfile
type GateResponse = domain.GateResponse
type ReplyInternalMonologue = domain.ReplyInternalMonologue
type ReplyResponse = domain.ReplyResponse
type MessageDiagnostic = domain.MessageDiagnostic

var ParseGateResponse = domain.ParseGateResponse
var ParseReplyResponse = domain.ParseReplyResponse
