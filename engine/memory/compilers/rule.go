/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package compilers

import (
	"context"
	"strings"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/memory"
)

// RuleBasedCompiler implements Compiler without LLM calls.
type RuleBasedCompiler struct{}

// NewRuleBasedCompiler creates a new RuleBasedCompiler.
func NewRuleBasedCompiler() *RuleBasedCompiler {
	return &RuleBasedCompiler{}
}

// Compile extracts key facts from a segment using simple heuristics.
func (c *RuleBasedCompiler) Compile(_ context.Context, segment memory.Segment) (*memory.MemoryUnit, error) {
	participants := extractParticipants(segment.Observations)
	topic := mostCommonTopic(segment.Observations)
	content := buildContent(segment.Observations)
	facts := extractFacts(segment.Observations)

	return &memory.MemoryUnit{
		ID:           segment.ID,
		Tier:         memory.TierEpisodic,
		Kind:         memory.KindEpisodeSnapshot,
		Content:      content,
		MainTopic:    topic,
		Participants: participants,
		Mood:         "neutral",
		TypedFacts:   facts,
		CreatedAt:    time.Now(),
		AccessedAt:   time.Now(),
		Source:       "rule_compiler",
		Salience:     memory.DefaultSalience,
	}, nil
}

func extractParticipants(observations []memory.Observation) []string {
	seen := make(map[string]bool)
	var result []string
	for _, obs := range observations {
		if name, ok := obs.Metadata["author"]; ok {
			if s, ok := name.(string); ok && s != "" && !seen[s] {
				seen[s] = true
				result = append(result, s)
			}
		}
	}
	return result
}

func mostCommonTopic(observations []memory.Observation) string {
	kindCount := make(map[memory.ObservationKind]int)
	for _, obs := range observations {
		kindCount[obs.Kind]++
	}
	best := memory.ObsTurn
	bestCount := 0
	for k, v := range kindCount {
		if v > bestCount {
			best = k
			bestCount = v
		}
	}
	return string(best)
}

func buildContent(observations []memory.Observation) string {
	var parts []string
	for _, obs := range observations {
		if obs.Content != "" {
			parts = append(parts, obs.Content)
		}
	}
	return strings.Join(parts, " ")
}

func extractFacts(observations []memory.Observation) memory.TypedFacts {
	var events []string
	for _, obs := range observations {
		if obs.Kind == memory.ObsTurn && obs.Content != "" {
			events = append(events, obs.Content)
		}
	}
	if len(events) > 3 {
		events = events[:3]
	}
	return memory.TypedFacts{
		Events: events,
	}
}

// Ensure RuleBasedCompiler implements Compiler.
var _ memory.Compiler = (*RuleBasedCompiler)(nil)
