/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
// Package identity implements the event-sourced participant identity system.
// Instead of storing mutable profile blobs, it maintains an append-only log of
// StanceEvents and computes ParticipantProjections deterministically via a reducer.
package identity

import (
	"math"
	"sort"
	"strings"
	"time"
)

// EvidenceType classifies how a stance was expressed.
type EvidenceType string

const (
	EvidenceExplicitClaim EvidenceType = "EXPLICIT_CLAIM"
	EvidenceArgument      EvidenceType = "ARGUMENT"
	EvidenceJoke          EvidenceType = "JOKE"
	EvidenceSarcasm       EvidenceType = "SARCASM"
	EvidenceConcession    EvidenceType = "CONCESSION"
	EvidenceRetraction    EvidenceType = "RETRACTION"
)

// StanceAction maps to the LLM synthesis output actions.
type StanceAction string

const (
	ActionAdd    StanceAction = "ADD"
	ActionUpdate StanceAction = "UPDATE"
	ActionRefute StanceAction = "REFUTE"
	ActionNone   StanceAction = "NONE"
)

// StanceEvent is an immutable, append-only record of a participant expressing
// a position on a topic. This is the atomic unit of the identity ledger.
type StanceEvent struct {
	ID            int64        `json:"id"`
	ChannelID     string       `json:"channel_id"`
	ParticipantID string       `json:"participant_id"` // Discord author ID
	Topic         string       `json:"topic"`          // Normalized topic key
	Position      string       `json:"position"`       // The claim/belief expressed
	Action        StanceAction `json:"action"`         // ADD, UPDATE, REFUTE
	EvidenceType  EvidenceType `json:"evidence_type"`  // How the stance was expressed
	Confidence    float64      `json:"confidence"`     // 0.0–1.0, classifier confidence
	SourceMsgID   string       `json:"source_msg_id"`  // Discord message ID (provenance)
	EpisodeID     int64        `json:"episode_id"`     // Link to episodic memory that generated this
	Validated     bool         `json:"validated"`      // Has System 2 confirmed this classification?
	CreatedAt     time.Time    `json:"created_at"`
}

// BehaviorEvent captures behavioral observations (archetype, rhetorical style)
// that can be folded into the projection during synthesis cycles.
type BehaviorEvent struct {
	ID              int64
	ChannelID       string
	ParticipantID   string
	EpisodeID       int64
	AuthorName      string `json:"author_name"`
	Archetype       string `json:"archetype"`        // "provocador", "mediador", "analítico", etc.
	RhetoricalStyle string `json:"rhetorical_style"` // "socrático", "assertivo", "evasivo"
	Status          string `json:"status"`           // "pending", "approved"
	CreatedAt       time.Time
}

// ParticipantProjection is a read-only view of a participant's current beliefs
// and behavioral traits, derived by reducing their StanceEvent log.
type ParticipantProjection struct {
	AuthorID        string
	DisplayName     string
	ActiveStances   []ProjectedStance
	Archetype       string
	RhetoricalStyle string
	TopicAuthority  map[string]float64 // Topic -> authority score
	LastSeenAt      time.Time
}

// ProjectedStance is a single resolved stance after reduction.
type ProjectedStance struct {
	Topic      string
	Position   string
	Confidence float64
	LastUpdate time.Time
}

// ProjectionConfig controls the reduction algorithm.
type ProjectionConfig struct {
	MinConfidence float64       // Minimum confidence to include a stance (default: 0.5)
	RecencyWindow time.Duration // How far back to consider stances (default: 90 days)
	MaxStances    int           // Maximum stances per participant (default: 8)
	DecayHalfLife time.Duration // Half-life for temporal decay (default: 30 days)
}

// DefaultProjectionConfig returns calibrated defaults.
func DefaultProjectionConfig() ProjectionConfig {
	return ProjectionConfig{
		MinConfidence: 0.5,
		RecencyWindow: 90 * 24 * time.Hour,
		MaxStances:    8,
		DecayHalfLife: 30 * 24 * time.Hour,
	}
}

// Project reduces a set of StanceEvents into a ParticipantProjection.
// This is the core deterministic algorithm — pure Go, no LLM needed.
//
// Reduction rules (per topic):
// 1. Group events by (ParticipantID, Topic), sort by CreatedAt descending.
// 2. Walk the sorted events:
//   - REFUTE → mark topic as "no known stance", stop.
//   - JOKE/SARCASM → skip (evidence weight = 0).
//   - CONCESSION → use the conceded position, stop.
//   - EXPLICIT_CLAIM or ARGUMENT → use this position with temporal decay.
//
// 3. Only emit stances where aggregate confidence > MinConfidence.
func Project(
	participantID string,
	displayName string,
	stances []StanceEvent,
	behaviors []BehaviorEvent,
	now time.Time,
	config ...ProjectionConfig,
) ParticipantProjection {
	cfg := DefaultProjectionConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	cutoff := now.Add(-cfg.RecencyWindow)

	projection := ParticipantProjection{
		AuthorID:       participantID,
		DisplayName:    displayName,
		TopicAuthority: make(map[string]float64),
	}

	// Group stances by topic
	topicGroups := make(map[string][]StanceEvent)
	for _, s := range stances {
		if s.CreatedAt.Before(cutoff) {
			continue
		}
		key := normalizeTopicKey(s.Topic)
		topicGroups[key] = append(topicGroups[key], s)
	}

	// Reduce each topic group
	for topic, events := range topicGroups {
		// Sort by CreatedAt descending (most recent first)
		sort.SliceStable(events, func(i, j int) bool {
			return events[i].CreatedAt.After(events[j].CreatedAt)
		})

		stance := reduceTopic(topic, events, cfg, now)
		if stance != nil {
			projection.ActiveStances = append(projection.ActiveStances, *stance)
			// Authority = number of validated stances on this topic
			validated := 0
			for _, e := range events {
				if e.Validated {
					validated++
				}
			}
			projection.TopicAuthority[topic] = float64(validated) / float64(len(events))
		}
	}

	// Sort stances by confidence descending, cap at MaxStances
	sort.SliceStable(projection.ActiveStances, func(i, j int) bool {
		return projection.ActiveStances[i].Confidence > projection.ActiveStances[j].Confidence
	})
	if len(projection.ActiveStances) > cfg.MaxStances {
		projection.ActiveStances = projection.ActiveStances[:cfg.MaxStances]
	}

	// Resolve behavioral profile from most recent approved behavior event
	if len(behaviors) > 0 {
		sort.SliceStable(behaviors, func(i, j int) bool {
			return behaviors[i].CreatedAt.After(behaviors[j].CreatedAt)
		})
		for _, b := range behaviors {
			if b.Status == "approved" {
				projection.Archetype = b.Archetype
				projection.RhetoricalStyle = b.RhetoricalStyle
				break
			}
		}
		// Fallback to most recent pending if no approved
		if projection.Archetype == "" {
			projection.Archetype = behaviors[0].Archetype
			projection.RhetoricalStyle = behaviors[0].RhetoricalStyle
		}
	}

	// LastSeenAt from most recent stance event
	for _, s := range stances {
		if s.CreatedAt.After(projection.LastSeenAt) {
			projection.LastSeenAt = s.CreatedAt
		}
	}
	for _, b := range behaviors {
		if b.CreatedAt.After(projection.LastSeenAt) {
			projection.LastSeenAt = b.CreatedAt
		}
	}

	return projection
}

// reduceTopic applies the reduction algorithm to a single topic's events.
func reduceTopic(topic string, events []StanceEvent, cfg ProjectionConfig, now time.Time) *ProjectedStance {
	for _, e := range events {
		if e.Action == ActionRefute {
			return nil
		}

		switch e.EvidenceType {
		case EvidenceRetraction:
			// Retraction nullifies the topic — no known stance.
			return nil

		case EvidenceJoke, EvidenceSarcasm:
			// Skip jokes and sarcasm — zero weight.
			continue

		case EvidenceConcession:
			// Concession: use the conceded position.
			decayed := applyTemporalDecay(e.Confidence, e.CreatedAt, now, cfg.DecayHalfLife)
			if decayed >= cfg.MinConfidence {
				return &ProjectedStance{
					Topic:      topic,
					Position:   e.Position,
					Confidence: decayed,
					LastUpdate: e.CreatedAt,
				}
			}
			return nil

		case EvidenceExplicitClaim, EvidenceArgument:
			decayed := applyTemporalDecay(e.Confidence, e.CreatedAt, now, cfg.DecayHalfLife)
			if decayed >= cfg.MinConfidence {
				return &ProjectedStance{
					Topic:      topic,
					Position:   e.Position,
					Confidence: decayed,
					LastUpdate: e.CreatedAt,
				}
			}
			// If decay pushed it below threshold, try the next event
			continue

		default:
			continue
		}
	}
	return nil
}

// applyTemporalDecay reduces confidence based on the age of the event.
// Uses exponential decay with the configured half-life.
func applyTemporalDecay(confidence float64, eventTime, now time.Time, halfLife time.Duration) float64 {
	if halfLife <= 0 {
		return confidence
	}
	age := now.Sub(eventTime)
	if age <= 0 {
		return confidence
	}
	// decay = 0.5 ^ (age / halfLife)
	halfLives := float64(age) / float64(halfLife)
	return confidence * math.Pow(0.5, halfLives)
}

// normalizeTopicKey lowercases and trims a topic string for grouping.
func normalizeTopicKey(topic string) string {
	return strings.ToLower(strings.TrimSpace(topic))
}
