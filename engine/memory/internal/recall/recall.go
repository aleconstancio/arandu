package recall

import (
	"context"
	"sort"
	"sync"

	"github.com/aleconstancio/arandu/v2/engine/memory"
)

// Result is a single recalled memory with its score from a specific strategy.
// The Source field identifies which strategy produced this result.
type Result struct {
	Unit   memory.MemoryUnit
	Score  float64
	Source string
}

// Recaller is a single recall strategy. Each strategy returns scored results
// independently. The Score field is strategy-specific (ts_rank for FTS,
// cosine similarity for vector, etc.).
type Recaller interface {
	Recall(ctx context.Context, query string, opts memory.RecallOptions) ([]Result, error)
}

// HybridRecaller combines multiple recall strategies using Reciprocal Rank
// Fusion (RRF). Each strategy runs independently, and their results are merged
// by ID. RRF gives high weight to items that appear high in multiple result
// sets, which effectively boosts consensus results while suppressing noise.
//
// This mirrors ai-memory's memory_query pattern: FTS5 + graph + vector + fallback.
// Just add the strategies you need.
//
// Usage:
//
//	recaller := recall.HybridRecaller{
//	    K: 60, // RRF constant
//	    Strategies: []recall.Recaller{
//	        ftsRecaller,       // tsvector keyword matching
//	        vectorRecaller,    // pgvector semantic search (when available)
//	    },
//	}
//	results, err := recaller.Recall(ctx, "user preferences", opts)
type HybridRecaller struct {
	// K is the RRF ranking constant. Higher values give more weight to
	// consensus across strategies. Default 60 (standard value).
	K          int
	Strategies []Recaller
}

func (h *HybridRecaller) k() int {
	if h.K > 0 {
		return h.K
	}
	return 60
}

func (h *HybridRecaller) Recall(ctx context.Context, query string, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	if len(h.Strategies) == 0 {
		return nil, nil
	}

	type scoredResult struct {
		unit  memory.MemoryUnit
		total float64
	}

	rrfScores := make(map[string]*scoredResult)
	var mu sync.Mutex
	var wg sync.WaitGroup
	errCh := make(chan error, len(h.Strategies))

	for _, strategy := range h.Strategies {
		wg.Add(1)
		go func(s Recaller) {
			defer wg.Done()
			results, err := s.Recall(ctx, query, opts)
			if err != nil {
				errCh <- err
				return
			}
			mu.Lock()
			for rank, r := range results {
				existing, ok := rrfScores[r.Unit.ID]
				if !ok {
					existing = &scoredResult{unit: r.Unit}
					rrfScores[r.Unit.ID] = existing
				}
				existing.total += 1.0 / (float64(rank) + float64(h.k()))
			}
			mu.Unlock()
		}(strategy)
	}

	wg.Wait()
	close(errCh)

	if len(errCh) > 0 {
		return nil, <-errCh
	}

	if len(rrfScores) == 0 {
		return nil, nil
	}

	scored := make([]*scoredResult, 0, len(rrfScores))
	for _, s := range rrfScores {
		scored = append(scored, s)
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].total > scored[j].total
	})

	limit := 20
	if opts.Limit > 0 {
		limit = opts.Limit
	}
	if limit > len(scored) {
		limit = len(scored)
	}

	units := make([]memory.MemoryUnit, limit)
	for i := 0; i < limit; i++ {
		units[i] = scored[i].unit
	}
	return units, nil
}

// FTSCaller is a Recaller that uses a MemoryProvider's FTS-based Recall.
// This wraps any existing MemoryProvider (PostgresProvider, etc.) that
// already implements FTS search in its Recall method.
//
// The Score returned is the provider's native relevance (ts_rank, etc.)
// or 0 if the provider doesn't return relevance scores.
type FTSCaller struct {
	Provider memory.MemoryProvider
}

func (f *FTSCaller) Recall(ctx context.Context, query string, opts memory.RecallOptions) ([]Result, error) {
	units, err := f.Provider.Recall(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	results := make([]Result, len(units))
	for i, u := range units {
		results[i] = Result{Unit: u, Score: float64(len(units) - i), Source: "fts"}
	}
	return results, nil
}

// ScoreFunc is a function that computes a relevance score for a memory unit
// given a query. Used by VectorCaller and custom strategies.
type ScoreFunc func(query string, unit memory.MemoryUnit) float64

// VectorCaller is a Recaller that scores all available units by some
// similarity function (cosine, dot product, etc.) and returns the top N.
// This is a stub for when pgvector or an external embedding API is available.
//
// Until then, use it with a simple ScoreFunc:
//
//	caller := recall.VectorCaller{
//	    Provider: provider,
//	    ScoreFn: func(query string, unit memory.MemoryUnit) float64 {
//	        // placeholder — return 0 until embeddings are ready
//	        return 0
//	    },
//	}
type VectorCaller struct {
	Provider memory.MemoryProvider
	ScoreFn  ScoreFunc
}

func (v *VectorCaller) Recall(ctx context.Context, query string, opts memory.RecallOptions) ([]Result, error) {
	units, err := v.Provider.Recall(ctx, "", opts)
	if err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(units))
	for _, u := range units {
		score := v.ScoreFn(query, u)
		if score > 0 {
			results = append(results, Result{Unit: u, Score: score, Source: "vector"})
		}
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	return results, nil
}
