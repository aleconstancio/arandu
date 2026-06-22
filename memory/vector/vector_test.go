package vector

import (
	"context"
	"testing"
)

func TestInMemoryProviderStoreSearch(t *testing.T) {
	p := NewInMemoryProvider()
	ctx := context.Background()

	docs := []VectorDocument{
		{ID: "1", Content: "machine learning is a subset of AI"},
		{ID: "2", Content: "deep learning uses neural networks"},
		{ID: "3", Content: "cooking recipes for beginners"},
	}

	err := p.Store(ctx, docs)
	if err != nil {
		t.Fatal(err)
	}

	results, err := p.Search(ctx, "machine learning", SearchOptions{TopK: 2})
	if err != nil {
		t.Fatal(err)
	}

	if len(results) == 0 {
		t.Error("expected results")
	}
	if results[0].Document.ID != "1" {
		t.Errorf("expected doc 1, got %s", results[0].Document.ID)
	}
}

func TestInMemoryProviderDelete(t *testing.T) {
	p := NewInMemoryProvider()
	ctx := context.Background()

	p.Store(ctx, []VectorDocument{
		{ID: "1", Content: "test"},
		{ID: "2", Content: "test2"},
	})

	p.Delete(ctx, []string{"1"})

	results, _ := p.Search(ctx, "test", SearchOptions{TopK: 10})
	if len(results) != 1 {
		t.Errorf("expected 1 result after delete, got %d", len(results))
	}
}

func TestCosineSimilarity(t *testing.T) {
	a := []float32{1, 0, 0}
	b := []float32{1, 0, 0}
	score := cosineSimilarity(a, b)
	if score < 0.99 {
		t.Errorf("expected ~1.0, got %f", score)
	}
}
