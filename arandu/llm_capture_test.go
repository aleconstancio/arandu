package arandu

import (
	"context"
	"sync"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/agent/adapters"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
)

// captureLLM records every request the pipeline sends and replies with a
// fixed text. It lets tests assert on the exact context that reaches the
// generator, not on intermediate assembler state.
type captureLLM struct {
	mu    sync.Mutex
	seen  [][]domain.Message
	reply string
}

func (c *captureLLM) Complete(_ context.Context, messages []domain.Message, _ []string, _ domain.RequestOptions) (domain.Completion, error) {
	c.record(messages)
	return domain.Completion{Text: c.reply}, nil
}

func (c *captureLLM) CompleteStream(_ context.Context, messages []domain.Message, _ []string, _ domain.RequestOptions) (<-chan domain.StreamChunk, error) {
	c.record(messages)
	ch := make(chan domain.StreamChunk, 1)
	ch <- domain.StreamChunk{Delta: c.reply, FinishReason: "stop"}
	close(ch)
	return ch, nil
}

func (c *captureLLM) record(messages []domain.Message) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seen = append(c.seen, append([]domain.Message(nil), messages...))
}

// requests returns every message from every captured request, flattened.
func (c *captureLLM) requests() []domain.Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	var all []domain.Message
	for _, req := range c.seen {
		all = append(all, req...)
	}
	return all
}

// installCaptureLLM swaps the gateway and the generator after wire() so Chat
// reaches the fake instead of an HTTP provider. The agent holds the generator
// it was built with, so both must be replaced.
func installCaptureLLM(s *Server, llm domain.LLMClient) {
	s.gw = gateway.NewGateway(llm)
	s.agent.Generator = &adapters.GatewayGenerator{
		Gateway:   s.gw,
		ToolExec:  s.toolRegistry,
		ToolDefs:  s.toolRegistry.ListTools(),
		MaxRounds: 10,
	}
}
