package compilers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/memory"
)

// LLMCompiler implements memory.Compiler using an LLM client.
// It uses the CapsuleSchema to produce structured memory units from observation segments.
type LLMCompiler struct {
	client    gateway.LLMClient
	model     string
	systemP   string
	Enforcer  *memory.SparsifyEnforcer
}

// NewLLMCompiler creates a compiler that uses the given LLM client.
// If systemPrompt is empty, a default memory compilation prompt is used.
func NewLLMCompiler(client gateway.LLMClient, model, systemPrompt string) *LLMCompiler {
	if systemPrompt == "" {
		systemPrompt = `You are a memory compilation assistant. Given raw conversation observations, extract a structured memory capsule. Focus on: main topic discussed, participants involved, emotional mood, key events and facts, interpersonal tensions or patterns, unresolved threads (open loops), and personality traits observed. Be concise and factual — one sentence per fact is sufficient.`
	}
	return &LLMCompiler{
		client:   client,
		model:    model,
		systemP:  systemPrompt,
		Enforcer: memory.DefaultSparsifyEnforcer(),
	}
}

// Compile implements memory.Compiler by calling the LLM with CapsuleSchema.
func (c *LLMCompiler) Compile(ctx context.Context, segment memory.Segment) (*memory.MemoryUnit, error) {
	userPrompt := fmt.Sprintf(
		"Compile the following conversation segment into a structured memory capsule.\n\n"+
			"Time range: %s — %s\nObservations (%d):\n",
		segment.StartTime.Format(time.RFC3339),
		segment.EndTime.Format(time.RFC3339),
		len(segment.Observations),
	)

	for i, obs := range segment.Observations {
		userPrompt += fmt.Sprintf("\n[%d] [%s] %s", i+1, obs.Kind, obs.Content)
		if author, ok := obs.Metadata["author"].(string); ok {
			userPrompt += fmt.Sprintf(" (by %s)", author)
		}
	}

	completion, err := c.client.Complete(ctx, []gateway.LLMMessage{
		{Role: "system", Content: c.systemP},
		{Role: "user", Content: userPrompt},
	}, nil, gateway.LLMRequestOptions{
		Model:            c.model,
		ResponseMimeType: "application/json",
		ResponseSchema:   memory.CapsuleSchema,
	})
	if err != nil {
		return nil, fmt.Errorf("llm compilation failed: %w", err)
	}

	// Parse the structured response.
	var capsule struct {
		MainTopic    string   `json:"main_topic"`
		Participants []string `json:"participants"`
		Mood         string   `json:"mood"`
		TypedFacts   struct {
			Events    []string `json:"events"`
			Traits    []string `json:"traits"`
			Tensions  []string `json:"tensions"`
			Callbacks []string `json:"callbacks"`
		} `json:"typed_facts"`
		OpenLoops []memory.OpenLoop `json:"open_loops,omitempty"`
	}

	if err := json.Unmarshal([]byte(completion.Text), &capsule); err != nil {
		return nil, fmt.Errorf("failed to parse LLM compilation output: %w", err)
	}

	unit := &memory.MemoryUnit{
		ID:        fmt.Sprintf("llm-%d", time.Now().UnixNano()),
		Tier:      memory.TierEpisodic,
		Kind:      memory.KindEpisodeSnapshot,
		Content:   userPrompt,
		MainTopic: capsule.MainTopic,
		Participants: capsule.Participants,
		Mood:      capsule.Mood,
		TypedFacts: memory.TypedFacts{
			Events:    capsule.TypedFacts.Events,
			Traits:    capsule.TypedFacts.Traits,
			Tensions:  capsule.TypedFacts.Tensions,
			Callbacks: capsule.TypedFacts.Callbacks,
		},
		OpenLoops:  capsule.OpenLoops,
		Salience:   0.8,
		CreatedAt:  time.Now(),
		AccessedAt: time.Now(),
	}

	// Re-classify kind based on signal.
	unit.Kind = memory.DetermineCapsuleKind(*unit, time.Now().Format("2006-01-02"))

	// Enforce sparsification limits.
	if c.Enforcer != nil {
		c.Enforcer.Enforce(unit)
	}

	return unit, nil
}
