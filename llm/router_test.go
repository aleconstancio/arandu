package llm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/llm"
)

type fakeModel struct {
	name string
	err  error
}

func (f fakeModel) Complete(_ context.Context, _ arandu.CompletionRequest) (arandu.Completion, error) {
	if f.err != nil {
		return arandu.Completion{}, f.err
	}
	return arandu.Completion{Text: f.name}, nil
}

func (f fakeModel) Stream(_ context.Context, _ arandu.CompletionRequest) (<-chan arandu.StreamChunk, error) {
	ch := make(chan arandu.StreamChunk, 1)
	ch <- arandu.StreamChunk{TextDelta: f.name, FinishReason: "stop"}
	close(ch)
	return ch, nil
}

func TestRouterSelectsByTierCategoryAndCost(t *testing.T) {
	reg := llm.NewRegistry()
	reg.RegisterModel(llm.ModelSpec{
		ID: "fast-cheap", Tier: llm.TierFast, CanCallTools: true,
		CostPer1MInMicro: 1000, CostPer1MOutMicro: 2000,
	}, fakeModel{name: "fast-cheap"})
	reg.RegisterModel(llm.ModelSpec{
		ID: "deep-reasoner", Tier: llm.TierReasoning, CanReason: true, CanCallTools: true,
		CostPer1MInMicro: 500_000, CostPer1MOutMicro: 1_500_000,
	}, fakeModel{name: "deep-reasoner"})

	router := llm.NewRouter(reg)
	router.BindCategory("extract", llm.TierFast)
	router.BindCategory("plan", llm.TierReasoning)

	got, err := router.Select(llm.RouteRequest{Category: "extract", RequireTools: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.Spec.ID != "fast-cheap" {
		t.Fatalf("got %s, want fast-cheap", got.Spec.ID)
	}

	got, err = router.Select(llm.RouteRequest{Category: "plan", RequireReasoning: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.Spec.ID != "deep-reasoner" {
		t.Fatalf("got %s, want deep-reasoner", got.Spec.ID)
	}

	_, err = router.Select(llm.RouteRequest{
		Tier: llm.TierReasoning, MaxCostMicro: 10, EstimatedTokens: 10000,
	})
	if err == nil {
		t.Fatal("expected cost cap rejection")
	}
}

func TestCompleteWithFallback(t *testing.T) {
	resp, err := llm.CompleteWithFallback(context.Background(), []arandu.Model{
		fakeModel{err: errors.New("503")},
		fakeModel{name: "backup-ok"},
	}, arandu.CompletionRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "backup-ok" {
		t.Fatalf("got %q, want backup-ok", resp.Text)
	}
}
