package service

import (
	"context"
	"errors"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
)

type DossierService struct {
	repo repository.DossierRepository
}

func NewDossierService(repo repository.DossierRepository) *DossierService {
	return &DossierService{repo: repo}
}

func (s *DossierService) List(ctx context.Context, tenantID string, limit, offset int) ([]Dossier, error) {
	if tenantID == "" {
		return nil, errors.New("missing tenant")
	}
	return s.repo.List(ctx, tenantID, limit, offset)
}
