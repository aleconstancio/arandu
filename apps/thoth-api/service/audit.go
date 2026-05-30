package service

import (
	"context"
	"errors"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
)

type AuditService struct {
	repo repository.AuditRepository
}

func NewAuditService(repo repository.AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) List(ctx context.Context, tenantID string, limit, offset int) ([]AuditLog, error) {
	if tenantID == "" {
		return nil, errors.New("missing tenant")
	}
	return s.repo.List(ctx, tenantID, limit, offset)
}
