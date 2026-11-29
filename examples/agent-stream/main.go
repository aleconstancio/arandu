package main

import (
	"context"
	"fmt"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/flow"
	"github.com/aleconstancio/arandu/prompt"
)

type streamEchoModel struct{}

func (streamEchoModel) Complete(_ context.Context, req arandu.CompletionRequest) (arandu.Completion, error) {
	last := req.Messages[len(req.Messages)-1].Content
	return arandu.Completion{Text: "echo: " + last}, nil
}

func (streamEchoModel) Stream(ctx context.Context, req arandu.CompletionRequest) (<-chan arandu.StreamChunk, error) {
	if len(req.Messages) == 0 {
		return nil, fmt.Errorf("no messages")
	}
	last := req.Messages[len(req.Messages)-1].Content
	ch := make(chan arandu.StreamChunk, 4)
	go func() {
		defer close(ch)
		for _, tok := range []string{"echo: ", last, " (streamed)"} {
			select {
			case <-ctx.Done():
				return
			case ch <- arandu.StreamChunk{TextDelta: tok}:
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()
	return ch, nil
}

type stdoutObserver struct{}

func (stdoutObserver) Emit(_ context.Context, ev arandu.Event) {
	if ev.Type == arandu.EventTextDelta {
		if p, err := arandu.DecodeEvent[arandu.TextDeltaPayload](ev); err == nil {
			fmt.Print(p.Content)
		}
	}
}

func main() {
	eng := prompt.NewEngine(prompt.WithSystemPrompt("Be concise."))
	g := flow.StandardPipeline(
		eng,
		nil,
		flow.LLMNodeConfig{Model: streamEchoModel{}},
		flow.WithObserver(stdoutObserver{}),
	)
	if _, err := g.Execute(context.Background(), arandu.Scope{TenantID: "demo"}, flow.PipelineState{Input: "hello"}); err != nil {
		panic(err)
	}
	fmt.Println()
}
