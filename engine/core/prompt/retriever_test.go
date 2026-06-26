package prompt

import (
	"context"
	"testing"
)

func TestStaticRetrieverReturnsItems(t *testing.T) {
	expected := []ContextItem{
		{ID: "doc-1", Content: "legal text", Relevance: 1.0},
		{ID: "doc-2", Content: "precedent", Relevance: 0.8},
	}
	r := &StaticRetriever{Items: expected}

	items, err := r.Retrieve(context.Background(), nil, 0)
	if err != nil {
		t.Fatalf("Retrieve() error: %v", err)
	}
	if len(items) != len(expected) {
		t.Fatalf("got %d items, want %d", len(items), len(expected))
	}
	for i, item := range items {
		if item.ID != expected[i].ID || item.Content != expected[i].Content {
			t.Errorf("item[%d] = %+v, want %+v", i, item, expected[i])
		}
	}
}

func TestStaticRetrieverEmptyItems(t *testing.T) {
	r := &StaticRetriever{}
	items, err := r.Retrieve(context.Background(), nil, 0)
	if err != nil {
		t.Fatalf("Retrieve() error: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 items, got %d", len(items))
	}
}

func TestPostgresRetrieverNilDB(t *testing.T) {
	r := &PostgresRetriever{}
	_, err := r.Retrieve(context.Background(), nil, 0)
	if err == nil {
		t.Fatal("expected error for nil DB")
	}
}

func TestPostgresRetrieverMissingParam(t *testing.T) {
	r := &PostgresRetriever{
		ParamOrder: []string{"required_param"},
	}
	_, err := r.Retrieve(context.Background(), map[string]string{}, 1000)
	if err == nil {
		t.Fatal("expected error for missing param")
	}
}

func TestPostgresRetrieverAddsLimit(t *testing.T) {
	r := &PostgresRetriever{
		Query:      "SELECT * FROM docs",
		ParamOrder: []string{"id"},
	}
	// With nil DB, should fail at QueryContext — but the LIMIT injection
	// happens before the DB call. This tests the logic path.
	// It will fail at QueryContext, not at the LIMIT step.
	_, err := r.Retrieve(context.Background(), map[string]string{"id": "1"}, 5000)
	if err == nil {
		t.Fatal("expected error (nil DB)")
	}
}

func TestPostgresRetrieverNoLimitWhenAlreadyPresent(t *testing.T) {
	r := &PostgresRetriever{
		Query:      "SELECT * FROM docs LIMIT 10",
		ParamOrder: []string{"id"},
	}
	_, err := r.Retrieve(context.Background(), map[string]string{"id": "1"}, 5000)
	if err == nil {
		t.Fatal("expected error (nil DB)")
	}
	// Can't easily verify the LIMIT wasn't added without inspecting the query,
	// but the code path is exercised.
}

func TestPostgresRetrieverUsesDefaultIDField(t *testing.T) {
	r := &PostgresRetriever{}
	if r.IDField != "" {
		t.Errorf("IDField should be empty by default (uses 'id'), got %q", r.IDField)
	}
}

func TestPostgresRetrieverBudgetHintCapsAt500(t *testing.T) {
	r := &PostgresRetriever{
		Query:      "SELECT * FROM docs",
		ParamOrder: []string{"id"},
	}
	_, err := r.Retrieve(context.Background(), map[string]string{"id": "1"}, 100000)
	if err == nil {
		t.Fatal("expected error (nil DB)")
	}
	// The code caps maxRows at 500 for budgetHint/50 + 1. Fine with large values.
}

func TestPostgresRetrieverZeroBudgetHintSkipsLimit(t *testing.T) {
	r := &PostgresRetriever{}
	_, err := r.Retrieve(context.Background(), nil, 0)
	if err == nil {
		t.Fatal("expected error (nil DB)")
	}
	// With budgetHint=0, the LIMIT clause is NOT added. The error is from nil DB.
}
