package service

import (
	"context"
	"errors"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
)

type IngestionService struct {
	repo repository.IngestionRepository
}

func NewIngestionService(repo repository.IngestionRepository) *IngestionService {
	return &IngestionService{repo: repo}
}

func (s *IngestionService) Get(ctx context.Context, tenantID string) (*IngestionData, error) {
	if tenantID == "" {
		return nil, errors.New("missing tenant")
	}

	sources, err := s.repo.ListSources(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	alerts, err := s.repo.ListAlerts(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	pendingTriage, err := s.repo.CountPendingTriage(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	eventsPerDay, err := s.repo.CountEventsPerDay(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	return &IngestionData{
		Sources: sources,
		Alerts:  alerts,
		Metrics: IngestionMetrics{
			PendingTriage: pendingTriage,
			EventsPerDay:  eventsPerDay,
			ParseFailures: 0,
			AvgLatency:    "< 1s",
		},
	}, nil
}
