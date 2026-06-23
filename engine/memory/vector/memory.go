package vector

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync"
)

// InMemoryProvider is a brute-force in-memory vector store for dev/testing.
type InMemoryProvider struct {
	mu   sync.RWMutex
	docs map[string]VectorDocument
}

func NewInMemoryProvider() *InMemoryProvider {
	return &InMemoryProvider{docs: make(map[string]VectorDocument)}
}

func (p *InMemoryProvider) Store(ctx context.Context, docs []VectorDocument) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, doc := range docs {
		p.docs[doc.ID] = doc
	}
	return nil
}

func (p *InMemoryProvider) Search(ctx context.Context, query string, opts SearchOptions) ([]VectorResult, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	results := make([]VectorResult, 0)
	for _, doc := range p.docs {
		score := keywordScore(query, doc.Content)
		if score > 0 {
			results = append(results, VectorResult{Document: doc, Score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	topK := opts.TopK
	if topK <= 0 || topK > len(results) {
		topK = len(results)
	}
	return results[:topK], nil
}

func (p *InMemoryProvider) Delete(ctx context.Context, ids []string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, id := range ids {
		delete(p.docs, id)
	}
	return nil
}

func keywordScore(query, content string) float32 {
	queryWords := strings.Fields(strings.ToLower(query))
	contentLower := strings.ToLower(content)
	matches := 0
	for _, word := range queryWords {
		if strings.Contains(contentLower, word) {
			matches++
		}
	}
	if len(queryWords) == 0 {
		return 0
	}
	return float32(matches) / float32(len(queryWords))
}

// cosineSimilarity computes cosine similarity between two vectors.
func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return float32(dotProduct / (math.Sqrt(normA) * math.Sqrt(normB)))
}
