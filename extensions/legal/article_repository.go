package legal

import "context"

// ArticleRepository provides access to legal article databases.
// VICO implements this with its CPC/CLT/CCB/CP/CF databases.
type ArticleRepository interface {
	GetByLawAndNumber(ctx context.Context, law string, number string) (map[string]any, error)
	Search(ctx context.Context, query string, law string) ([]map[string]any, error)
	SearchByCategory(ctx context.Context, law string, category string) ([]map[string]any, error)
	SearchByTags(ctx context.Context, tags []string) ([]map[string]any, error)
	ListAll(ctx context.Context, law string) ([]map[string]any, error)
	Count(ctx context.Context, law string) (int, error)
}
