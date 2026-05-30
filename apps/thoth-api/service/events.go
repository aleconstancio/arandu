package service

import (
	"context"
	"errors"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
)

type EventService struct {
	repo repository.EventRepository
}

func NewEventService(repo repository.EventRepository) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) List(ctx context.Context, tenantID string, limit, offset int) ([]Event, error) {
	if tenantID == "" {
		return nil, errors.New("missing tenant")
	}
	return s.repo.List(ctx, tenantID, limit, offset)
}

func (s *EventService) Promote(ctx context.Context, tenantID string, req PromoteRequest) error {
	if tenantID == "" {
		return errors.New("missing tenant")
	}
	return s.repo.Promote(ctx, req.EventID, req.CNJ, tenantID)
}
