package service

import (
	"context"
	"database/sql"
)

type IngestionService struct {
	db *sql.DB
}

func NewIngestionService(db *sql.DB) *IngestionService {
	return &IngestionService{db: db}
}

var mockIngestion = &IngestionData{
	Sources: []EmailSource{
		{
			ID:          "SRC-001",
			Address:     "ale.adv@thoth.adv.br",
			Provider:    "gmail",
			Status:      "connected",
			LastSuccess: "2026-05-19T19:25:00Z",
			Mode:        "push",
			Ownership:   "individual",
		},
		{
			ID:          "SRC-002",
			Address:     "contato@bancada.adv.br",
			Provider:    "outlook",
			Status:      "error",
			LastSuccess: "2026-05-18T10:00:00Z",
			Mode:        "poll",
			Ownership:   "compartilhada",
		},
	},
	Metrics: IngestionMetrics{
		PendingTriage: 12,
		EventsPerDay:  47,
		ParseFailures: 3,
		AvgLatency:    "2.3s",
	},
	Alerts: []IngestionAlert{
		{
			ID:          "ALERT-001",
			Severity:    "warning",
			Title:       "Outlook rate limit detected",
			Description: "Microsoft Graph API returned 429 Too Many Requests. Retry in 60s.",
			Source:      "SRC-002",
			CreatedAt:   "2026-05-19T18:30:00Z",
		},
		{
			ID:          "ALERT-002",
			Severity:    "info",
			Title:       "New email source detected",
			Description: "Unrecognized sender domain 'advocacia.xyz' — review allowlist.",
			Source:      "system",
			CreatedAt:   "2026-05-19T14:15:00Z",
		},
	},
}

func (s *IngestionService) Get(ctx context.Context) (*IngestionData, error) {
	return mockIngestion, nil
}
