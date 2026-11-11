package arandu

import (
	"context"
	"strings"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
)

// queryRetriever surfaces the current user message as a context layer.
//
// A prompt engine assembles a Blueprint, not a raw string: without a retriever
// for the turn's content the generator would receive an empty prompt. This is
// the smallest retriever that keeps a host-supplied engine usable.
type queryRetriever struct{}

func (queryRetriever) Retrieve(_ context.Context, params map[string]string, _ int) ([]prompt.ContextItem, error) {
	query := params["query"]
	if query == "" {
		return nil, nil
	}
	return []prompt.ContextItem{{
		ID:         "user-input",
		Content:    query,
		Relevance:  1,
		TokenCount: int(float64(len(strings.Fields(query))) * prompt.DefaultTokenRatio),
	}}, nil
}

// defaultBlueprint is the façade's context strategy. A host that supplies a
// prompt engine with WithPromptEngine gets this blueprint instead of the zero
// value, which the engine rejects.
//
// When a memory provider is configured, a memory layer recalls units through
// prompt.MemoryRetriever, so WithMemoryStore reaches the context instead of
// only setting a field.
func defaultBlueprint(mem domain.MemoryProvider) prompt.Blueprint {
	layers := []prompt.Layer{
		{
			Name:      "user_input",
			Priority:  80,
			MaxTokens: 8000,
			Usage:     "user_message",
			Retriever: queryRetriever{},
		},
	}
	if mem != nil {
		layers = append(layers, prompt.Layer{
			Name:      "memory",
			Priority:  40,
			MaxTokens: 2000,
			Usage:     "recalled_memory",
			Retriever: &prompt.MemoryRetriever{Provider: mem, MaxItems: 10},
		})
	}

	return prompt.Blueprint{
		Name: "arandu-default",
		Preamble: prompt.Preamble{
			Role:     "assistant",
			Audience: "user",
			Style:    "helpful, concise",
		},
		Layers: layers,
	}
}
