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

func (s *EventService) List(ctx context.Context, organizationID string, limit, offset int) ([]Event, error) {
	if organizationID == "" {
		return nil, errors.New("missing organization")
	}
	return s.repo.List(ctx, organizationID, limit, offset)
}

func (s *EventService) Promote(ctx context.Context, organizationID string, req PromoteRequest) error {
	if organizationID == "" {
		return errors.New("missing organization")
	}
	return s.repo.Promote(ctx, req.EventID, req.CNJ, organizationID)
}
