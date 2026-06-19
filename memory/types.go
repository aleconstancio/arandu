/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import "time"

const (
	DefaultSalience float64 = 0.7
)

// MemoryTier represents the lifecycle stage of a memory unit.
type MemoryTier string

const (
	// TierWorking is current turn only.
	TierWorking MemoryTier = "working"
	// TierEpisodic holds session summaries.
	TierEpisodic MemoryTier = "episodic"
	// TierSemantic holds distilled facts.
	TierSemantic MemoryTier = "semantic"
	// TierProcedural holds extracted patterns.
	TierProcedural MemoryTier = "procedural"
)

// MemoryCapsuleKind classifies the type of a memory capsule.
type MemoryCapsuleKind string

const (
	// KindEpisodeSnapshot is a full episode snapshot.
	KindEpisodeSnapshot MemoryCapsuleKind = "episode_snapshot"
	// KindCaptureSlice is a raw capture slice.
	KindCaptureSlice MemoryCapsuleKind = "capture_slice"
	// KindDailySummary is a daily summary.
	KindDailySummary MemoryCapsuleKind = "daily_summary"
	// KindTopicSummary is a topic summary.
	KindTopicSummary MemoryCapsuleKind = "topic_summary"
	// KindCategorySummary is a category summary.
	KindCategorySummary MemoryCapsuleKind = "category_summary"
)

// TypedFacts holds structured facts extracted from memory.
type TypedFacts struct {
	Events    []string `json:"events,omitempty"`
	Traits    []string `json:"traits,omitempty"`
	Tensions  []string `json:"tensions,omitempty"`
	Callbacks []string `json:"callbacks,omitempty"`
}

// OpenLoop represents an unresolved thread or follow-up hint.
type OpenLoop struct {
	Label    string `json:"label"`
	Status   string `json:"status"`
	Owner    string `json:"owner"`
	NextStep string `json:"next_step"`
}

// MemoryUnit is the core memory record.
type MemoryUnit struct {
	ID           string            `json:"id"`
	Tier         MemoryTier        `json:"tier"`
	Kind         MemoryCapsuleKind `json:"kind"`
	Content      string            `json:"content"`
	MainTopic    string            `json:"main_topic"`
	Participants []string          `json:"participants"`
	Mood         string            `json:"mood,omitempty"`
	TypedFacts   TypedFacts        `json:"typed_facts"`
	OpenLoops    []OpenLoop        `json:"open_loops,omitempty"`
	Category     string            `json:"category,omitempty"`
	Tags         []string          `json:"tags,omitempty"`
	Source       string            `json:"source"`
	Salience     float64           `json:"salience"`
	CreatedAt    time.Time         `json:"created_at"`
	AccessedAt   time.Time         `json:"accessed_at"`
	AccessCount  int               `json:"access_count"`
	DecayedAt    *time.Time        `json:"decayed_at,omitempty"`
}

// Observation represents a raw observation to be compiled into memory.
type Observation struct {
	Kind      ObservationKind
	Content   string
	Metadata  map[string]any
	Timestamp time.Time
}

// ObservationKind classifies the type of an observation.
type ObservationKind string

const (
	// ObsTurn is a conversation turn.
	ObsTurn ObservationKind = "turn"
	// ObsToolCall is a tool invocation.
	ObsToolCall ObservationKind = "tool_call"
	// ObsDecision is a decision made.
	ObsDecision ObservationKind = "decision"
	// ObsStance is a stance or opinion.
	ObsStance ObservationKind = "stance"
	// ObsFeedback is feedback received.
	ObsFeedback ObservationKind = "feedback"
)

// Segment is a group of observations ready for compilation.
type Segment struct {
	ID           string
	Observations []Observation
	Reason       string
	StartTime    time.Time
	EndTime      time.Time
}
