/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import "github.com/aleconstancio/talos/v2/domain"

const DefaultSalience = domain.DefaultSalience

type MemoryTier = domain.MemoryTier

const (
	TierWorking    = domain.TierWorking
	TierEpisodic   = domain.TierEpisodic
	TierSemantic   = domain.TierSemantic
	TierProcedural = domain.TierProcedural
)

type MemoryCapsuleKind = domain.MemoryCapsuleKind

const (
	KindEpisodeSnapshot = domain.KindEpisodeSnapshot
	KindCaptureSlice    = domain.KindCaptureSlice
	KindDailySummary    = domain.KindDailySummary
	KindTopicSummary    = domain.KindTopicSummary
	KindCategorySummary = domain.KindCategorySummary
)

type TypedFacts = domain.TypedFacts

type OpenLoop = domain.OpenLoop

type MemoryUnit = domain.MemoryUnit

type Observation = domain.Observation

type ObservationKind = domain.ObservationKind

const (
	ObsTurn     = domain.ObsTurn
	ObsToolCall = domain.ObsToolCall
	ObsDecision = domain.ObsDecision
	ObsStance   = domain.ObsStance
	ObsFeedback = domain.ObsFeedback
)

type Segment = domain.Segment
