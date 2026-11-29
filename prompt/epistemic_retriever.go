package prompt

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/memory"
)

// EpistemicRetriever recalls proof-carrying Tier 1 Claims from memory.EpistemicStore.
type EpistemicRetriever struct {
	Store    memory.EpistemicStore
	MinTrust arandu.TrustLevel
	Limit    int
}

// Name returns the retriever identifier.
func (r *EpistemicRetriever) Name() string { return "epistemic" }

// Retrieve queries memory.EpistemicStore within req.Scope and returns prompt Items.
func (r *EpistemicRetriever) Retrieve(ctx context.Context, req arandu.ContextRequest) ([]Item, error) {
	if r.Store == nil || req.Scope.TenantID == "" {
		return nil, nil
	}
	limit := r.Limit
	if limit <= 0 {
		limit = 12
	}
	bundle, err := r.Store.QueryMemory(ctx, memory.RecallQuery{
		Scope:    req.Scope,
		Text:     req.Query,
		MinTrust: r.MinTrust,
		AsOf:     req.AsOf,
		Limit:    limit,
	})
	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(bundle.Claims))
	for i := range bundle.Claims {
		cl := &bundle.Claims[i]
		items = append(items, Item{
			ID:        cl.ID,
			Layer:     "epistemic",
			Content:   fmt.Sprintf("[%s] %s (proof: %q)", cl.ID, cl.NaturalText, cl.Proof.Quote),
			Trust:     cl.Trust,
			SourceURI: cl.Proof.EvidenceID,
			Priority:  100 + int(cl.Trust),
		})
	}
	return items, nil
}
