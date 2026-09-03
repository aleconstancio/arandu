package steps

import (
	"context"
	"fmt"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/errors"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// RetrieveStep retrieves context items for each layer.
type RetrieveStep struct {
	RetrieverTimeout time.Duration
}

func (s *RetrieveStep) Name() string { return "retrieve" }

func (s *RetrieveStep) Run(ctx context.Context, state *AssemblyState) error {
	timeout := s.RetrieverTimeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	state.Retrieved = make(map[string][]promptcore.ContextItem, len(state.Blueprint.Layers))
	for _, layer := range state.Blueprint.Layers {
		if layer.Retriever == nil {
			state.Retrieved[layer.Name] = nil
			continue
		}

		retrieveCtx, cancel := context.WithTimeout(ctx, timeout)
		items, err := layer.Retriever.Retrieve(retrieveCtx, state.Params, layer.MaxTokens)
		cancel()

		if err != nil {
			if retrieveCtx.Err() == context.DeadlineExceeded {
				state.Retrieved[layer.Name] = nil
				continue
			}
			return errors.E("RetrieveStep.Run", fmt.Sprintf("retrieve layer %q", layer.Name), err)
		}

		state.Retrieved[layer.Name] = items
	}
	return nil
}
