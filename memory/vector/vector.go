package vector

import (
	"context"
)

// VectorProvider is the interface for vector-based memory storage and retrieval.
type VectorProvider interface {
	Store(ctx context.Context, docs []VectorDocument) error
	Search(ctx context.Context, query string, opts SearchOptions) ([]VectorResult, error)
	Delete(ctx context.Context, ids []string) error
}

// VectorDocument is a document with an embedding vector.
type VectorDocument struct {
	ID        string
	Content   string
	Embedding []float32
	Metadata  map[string]any
}

// SearchOptions configures vector search behavior.
type SearchOptions struct {
	TopK   int
	Filter map[string]any
}

// VectorResult is a search result with similarity score.
type VectorResult struct {
	Document VectorDocument
	Score    float32
}
