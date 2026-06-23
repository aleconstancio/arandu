/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

// Compressor merges multiple MemoryUnits into a single compressed unit.
type Compressor interface {
	Compress(ctx context.Context, units []MemoryUnit) (*MemoryUnit, error)
}

// CompressionSchema is the JSON schema for LLM-based compression.
var CompressionSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"summary": map[string]any{
			"type":        "string",
			"description": "A concise summary of the key information from the input memories",
		},
		"main_topic": map[string]any{
			"type":        "string",
			"description": "The primary topic shared across these memories",
		},
		"participants": map[string]any{
			"type":  "array",
			"items": map[string]any{"type": "string"},
		},
		"mood": map[string]any{
			"type": "string",
		},
		"typed_facts": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"events":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"traits":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"tensions":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"callbacks": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			},
		},
		"open_loops": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"label":     map[string]any{"type": "string"},
					"status":    map[string]any{"type": "string"},
					"owner":     map[string]any{"type": "string"},
					"next_step": map[string]any{"type": "string"},
				},
			},
		},
		"tags": map[string]any{
			"type":  "array",
			"items": map[string]any{"type": "string"},
		},
	},
	"required": []string{"summary", "main_topic"},
}

// LLMCompressor uses an LLM to summarize multiple memory units into one.
type LLMCompressor struct {
	client  llmiface.LLMClient
	model   string
	enforcer *SparsifyEnforcer
}

// NewLLMCompressor creates a compressor backed by the given LLM client.
func NewLLMCompressor(client llmiface.LLMClient, model string) *LLMCompressor {
	return &LLMCompressor{
		client:   client,
		model:    model,
		enforcer: DefaultSparsifyEnforcer(),
	}
}

func (c *LLMCompressor) Compress(ctx context.Context, units []MemoryUnit) (*MemoryUnit, error) {
	if len(units) == 0 {
		return nil, nil
	}
	if len(units) == 1 {
		u := units[0]
		return &u, nil
	}

	// Build the prompt from input units.
	var b strings.Builder
	b.WriteString("Compress the following memory units into a single concise summary.\n")
	b.WriteString("Merge duplicate facts, preserve important information (open loops, tensions, traits), and reduce token count.\n\n")

	for i, u := range units {
		b.WriteString(fmt.Sprintf("--- Memory %d ---\n", i+1))
		b.WriteString(fmt.Sprintf("Topic: %s\n", u.MainTopic))
		b.WriteString(fmt.Sprintf("Content: %s\n", u.Content))
		if u.Mood != "" {
			b.WriteString(fmt.Sprintf("Mood: %s\n", u.Mood))
		}
		if len(u.TypedFacts.Events) > 0 {
			b.WriteString(fmt.Sprintf("Events: %s\n", strings.Join(u.TypedFacts.Events, "; ")))
		}
		if len(u.TypedFacts.Traits) > 0 {
			b.WriteString(fmt.Sprintf("Traits: %s\n", strings.Join(u.TypedFacts.Traits, "; ")))
		}
		if len(u.TypedFacts.Tensions) > 0 {
			b.WriteString(fmt.Sprintf("Tensions: %s\n", strings.Join(u.TypedFacts.Tensions, "; ")))
		}
		if len(u.TypedFacts.Callbacks) > 0 {
			b.WriteString(fmt.Sprintf("Callbacks: %s\n", strings.Join(u.TypedFacts.Callbacks, "; ")))
		}
		if len(u.OpenLoops) > 0 {
			for _, ol := range u.OpenLoops {
				b.WriteString(fmt.Sprintf("OpenLoop: [%s] %s -> %s\n", ol.Status, ol.Label, ol.NextStep))
			}
		}
		if len(u.Tags) > 0 {
			b.WriteString(fmt.Sprintf("Tags: %s\n", strings.Join(u.Tags, ", ")))
		}
		b.WriteString("\n")
	}

	completion, err := c.client.Complete(ctx, []llmiface.Message{
		{Role: "system", Content: "You are a memory compression assistant. Given multiple memory units, produce a single compressed summary. Merge duplicates, preserve critical information (open loops, tensions, traits), and reduce verbosity. Output JSON matching the provided schema."},
		{Role: "user", Content: b.String()},
	}, nil, llmiface.RequestOptions{
		Model:            c.model,
		ResponseMimeType: "application/json",
		ResponseSchema:   CompressionSchema,
	})
	if err != nil {
		return nil, fmt.Errorf("llm compression failed: %w", err)
	}

	var result struct {
		Summary     string   `json:"summary"`
		MainTopic   string   `json:"main_topic"`
		Participants []string `json:"participants"`
		Mood        string   `json:"mood"`
		TypedFacts  struct {
			Events    []string `json:"events"`
			Traits    []string `json:"traits"`
			Tensions  []string `json:"tensions"`
			Callbacks []string `json:"callbacks"`
		} `json:"typed_facts"`
		OpenLoops []OpenLoop `json:"open_loops,omitempty"`
		Tags      []string   `json:"tags,omitempty"`
	}

	if err := json.Unmarshal([]byte(completion.Text), &result); err != nil {
		return nil, fmt.Errorf("failed to parse LLM compression output: %w", err)
	}

	// Merge provenance: earliest created, highest salience, total access count.
	var earliest time.Time
	var maxSalience float64
	var totalAccess int
	seenTags := make(map[string]bool)

	for _, u := range units {
		if earliest.IsZero() || u.CreatedAt.Before(earliest) {
			earliest = u.CreatedAt
		}
		if u.Salience > maxSalience {
			maxSalience = u.Salience
		}
		totalAccess += u.AccessCount
		for _, tag := range u.Tags {
			seenTags[tag] = true
		}
	}

	// Add tags from LLM output.
	for _, tag := range result.Tags {
		seenTags[tag] = true
	}
	mergedTags := make([]string, 0, len(seenTags))
	for tag := range seenTags {
		mergedTags = append(mergedTags, tag)
	}

	unit := &MemoryUnit{
		ID:           fmt.Sprintf("compressed-%d", time.Now().UnixNano()),
		Tier:         TierEpisodic,
		Kind:         KindTopicSummary,
		Content:      result.Summary,
		MainTopic:    result.MainTopic,
		Participants: result.Participants,
		Mood:         result.Mood,
		TypedFacts: TypedFacts{
			Events:    result.TypedFacts.Events,
			Traits:    result.TypedFacts.Traits,
			Tensions:  result.TypedFacts.Tensions,
			Callbacks: result.TypedFacts.Callbacks,
		},
		OpenLoops:   result.OpenLoops,
		Tags:        mergedTags,
		Salience:    math.Max(maxSalience, DefaultSalience),
		CreatedAt:   earliest,
		AccessedAt:  time.Now(),
		AccessCount: totalAccess,
	}

	unit.Kind = DetermineCapsuleKind(*unit, time.Now().Format("2006-01-02"))

	if c.enforcer != nil {
		c.enforcer.Enforce(unit)
	}

	return unit, nil
}

// Observer monitors accumulated token volume and signals when compression should run.
type Observer struct {
	// TokenThreshold is the token count at which compression is triggered.
	TokenThreshold int
	// UnitThreshold is the max number of memory units before forcing compression.
	UnitThreshold int
	// EstTokensPerChar is the estimated tokens per character of content.
	EstTokensPerChar float64
}

// DefaultObserver returns an Observer with sensible defaults.
func DefaultObserver() *Observer {
	return &Observer{
		TokenThreshold:   8000,
		UnitThreshold:    20,
		EstTokensPerChar: 0.25,
	}
}

// EstimateTokens estimates the token count of a memory unit's content.
func (o *Observer) EstimateTokens(unit MemoryUnit) int {
	tokens := int(float64(len(unit.Content)) * o.EstTokensPerChar)
	tokens += len(unit.TypedFacts.Events) * 5
	tokens += len(unit.TypedFacts.Traits) * 5
	tokens += len(unit.TypedFacts.Tensions) * 5
	tokens += len(unit.TypedFacts.Callbacks) * 5
	tokens += len(unit.OpenLoops) * 8
	return tokens
}

// ShouldCompress returns true if the given units exceed the observer's thresholds.
func (o *Observer) ShouldCompress(units []MemoryUnit) bool {
	if len(units) >= o.UnitThreshold {
		return true
	}
	totalTokens := 0
	for _, u := range units {
		totalTokens += o.EstimateTokens(u)
	}
	return totalTokens >= o.TokenThreshold
}

// SelectCompressionBatch returns the subset of units to compress.
// It picks units sorted by salience ascending (lowest salience first) to preserve
// high-salience memories, bounded by MaxBatchSize.
func (o *Observer) SelectCompressionBatch(units []MemoryUnit, maxBatch int) []MemoryUnit {
	if len(units) == 0 {
		return nil
	}

	sorted := make([]MemoryUnit, len(units))
	copy(sorted, units)

	// Sort ascending by salience — lowest first so we compress the least important.
	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Salience < sorted[i].Salience {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	if len(sorted) > maxBatch {
		sorted = sorted[:maxBatch]
	}

	return sorted
}

// Reflector merges duplicate facts and achieves semantic compression without an LLM.
type Reflector struct {
	// SimilarityThreshold is the minimum string similarity to consider two facts as duplicates.
	SimilarityThreshold float64
}

// DefaultReflector returns a Reflector with standard settings.
func DefaultReflector() *Reflector {
	return &Reflector{
		SimilarityThreshold: 0.7,
	}
}

// Deduplicate removes near-duplicate strings from a slice.
func (r *Reflector) Deduplicate(items []string) []string {
	if len(items) <= 1 {
		return items
	}

	result := make([]string, 0, len(items))
	seen := make([]bool, len(items))

	for i, a := range items {
		if seen[i] {
			continue
		}
		result = append(result, a)
		for j := i + 1; j < len(items); j++ {
			if seen[j] {
				continue
			}
			if r.similarity(a, items[j]) >= r.SimilarityThreshold {
				seen[j] = true
			}
		}
	}
	return result
}

// MergeUnits performs rule-based (non-LLM) compression by deduplicating facts
// across multiple memory units and returning a single merged unit.
func (r *Reflector) MergeUnits(units []MemoryUnit) (*MemoryUnit, error) {
	if len(units) == 0 {
		return nil, nil
	}
	if len(units) == 1 {
		u := units[0]
		return &u, nil
	}

	// Start from the highest-salience unit.
	sorted := make([]MemoryUnit, len(units))
	copy(sorted, units)
	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Salience > sorted[i].Salience {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	base := cloneUnit(sorted[0])

	// Merge all facts.
	var allEvents, allTraits, allTensions, allCallbacks []string
	var allParticipants, allTags []string
	var allLoops []OpenLoop
	var earliest time.Time
	var maxSalience float64
	var totalAccess int

	for _, u := range sorted {
		if earliest.IsZero() || u.CreatedAt.Before(earliest) {
			earliest = u.CreatedAt
		}
		if u.Salience > maxSalience {
			maxSalience = u.Salience
		}
		totalAccess += u.AccessCount
		allEvents = append(allEvents, u.TypedFacts.Events...)
		allTraits = append(allTraits, u.TypedFacts.Traits...)
		allTensions = append(allTensions, u.TypedFacts.Tensions...)
		allCallbacks = append(allCallbacks, u.TypedFacts.Callbacks...)
		allParticipants = append(allParticipants, u.Participants...)
		allTags = append(allTags, u.Tags...)
		allLoops = append(allLoops, u.OpenLoops...)
	}

	// Deduplicate everything.
	base.TypedFacts.Events = r.Deduplicate(allEvents)
	base.TypedFacts.Traits = r.Deduplicate(allTraits)
	base.TypedFacts.Tensions = r.Deduplicate(allTensions)
	base.TypedFacts.Callbacks = r.Deduplicate(allCallbacks)
	base.Participants = r.Deduplicate(allParticipants)
	base.Tags = r.Deduplicate(allTags)
	base.OpenLoops = r.deduplicateLoops(allLoops)

	base.CreatedAt = earliest
	base.AccessedAt = time.Now()
	base.Salience = math.Max(maxSalience, DefaultSalience)
	base.AccessCount = totalAccess

	return base, nil
}

func (r *Reflector) deduplicateLoops(loops []OpenLoop) []OpenLoop {
	if len(loops) <= 1 {
		return loops
	}

	result := make([]OpenLoop, 0, len(loops))
	seen := make(map[string]bool)

	for _, ol := range loops {
		if !seen[ol.Label] {
			result = append(result, ol)
			seen[ol.Label] = true
		}
	}
	return result
}

// similarity computes a simple character-level Jaccard similarity between two strings.
func (r *Reflector) similarity(a, b string) float64 {
	if a == b {
		return 1.0
	}
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}

	setA := make(map[rune]bool)
	for _, ch := range strings.ToLower(a) {
		setA[ch] = true
	}
	setB := make(map[rune]bool)
	for _, ch := range strings.ToLower(b) {
		setB[ch] = true
	}

	intersection := 0
	for ch := range setA {
		if setB[ch] {
			intersection++
		}
	}

	union := len(setA) + len(setB) - intersection
	if union == 0 {
		return 0.0
	}
	return float64(intersection) / float64(union)
}

// GetObservationsAsOf returns all memory units created at or before the given time.
// This enables temporal replay — reconstructing the memory state as it was at a past point.
func GetObservationsAsOf(ctx context.Context, provider MemoryProvider, t time.Time) ([]MemoryUnit, error) {
	units, err := provider.Recall(ctx, "", RecallOptions{
		Before: &t,
		Limit:  0, // no limit — return all
	})
	if err != nil {
		return nil, fmt.Errorf("temporal replay failed: %w", err)
	}
	return units, nil
}
