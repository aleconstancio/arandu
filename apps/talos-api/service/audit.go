package service

import (
	"context"
	"errors"

	"github.com/aleconstancio/talos/apps/talos-api/repository"
)

type AuditService struct {
	repo repository.AuditRepository
}

func NewAuditService(repo repository.AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) List(ctx context.Context, organizationID string, limit, offset int) ([]AuditLog, error) {
	if organizationID == "" {
		return nil, errors.New("missing organization")
	}
	return s.repo.List(ctx, organizationID, limit, offset)
}
