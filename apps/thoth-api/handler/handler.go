package handler

import (
	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/go-libs/health"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
)

type Config struct {
	Health           health.Checker
	AuthService      *service.AuthService
	EventService     *service.EventService
	DossierService   *service.DossierService
	IngestionService *service.IngestionService
	AuditService     *service.AuditService
	SSEBroker        *sse.SSEBroker
}

type Handler struct {
	health    health.Checker
	auth      *service.AuthService
	events    *service.EventService
	dossiers  *service.DossierService
	ingestion *service.IngestionService
	audit     *service.AuditService
	broker    *sse.SSEBroker
}

func New(cfg Config) *Handler {
	return &Handler{
		health:    cfg.Health,
		auth:      cfg.AuthService,
		events:    cfg.EventService,
		dossiers:  cfg.DossierService,
		ingestion: cfg.IngestionService,
		audit:     cfg.AuditService,
		broker:    cfg.SSEBroker,
	}
}
