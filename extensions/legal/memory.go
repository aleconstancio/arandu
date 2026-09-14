package legal

import (
	"context"

	"github.com/urupedev/arandu/v2/domain"
)

// LegalMemoryUnit extends MemoryUnit with law-domain fields.
type LegalMemoryUnit struct {
	domain.MemoryUnit
	LawCode       string `json:"law_code"`               // "cpc", "clt", "ccb", "cp", "cf"
	ArticleNumber string `json:"article_number"`         // e.g., "85", "477"
	Prazo         string `json:"prazo,omitempty"`        // e.g., "15 dias"
	Category      string `json:"category"`               // e.g., "honorarios", "contestacao"
	Jurisdiction  string `json:"jurisdiction,omitempty"` // e.g., "TJSP"
	ProcessNumber string `json:"process_number,omitempty"`
}

// LegalMemoryProvider extends MemoryProvider with law-specific queries.
type LegalMemoryProvider interface {
	domain.MemoryProvider
	SearchByLaw(ctx context.Context, law string, query string) ([]LegalMemoryUnit, error)
	SearchByArticle(ctx context.Context, law string, number string) (*LegalMemoryUnit, error)
	SearchByCategory(ctx context.Context, law string, category string) ([]LegalMemoryUnit, error)
	SearchByTags(ctx context.Context, tags []string) ([]LegalMemoryUnit, error)
}
