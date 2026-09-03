// Package adapters provides shared pipeline stage adapters used by both the
// SDK (talos/) and application (apps/) layers. These adapters wire the agent
// library to specific concerns like sessions, LLM gateway, and tool execution.
package adapters

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

// StaticIngester converts a raw string input into a PipelineInput.
type StaticIngester struct{}

func (si *StaticIngester) Ingest(_ context.Context, raw any) (*agent.PipelineInput, error) {
	s, ok := raw.(string)
	if !ok {
		s = fmt.Sprintf("%v", raw)
	}
	return &agent.PipelineInput{Content: s}, nil
}
