package handler

import (
	"database/sql"

	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
)

type Config struct {
	DB               *sql.DB
	AuthService      *service.AuthService
	EventService     *service.EventService
	DossierService   *service.DossierService
	IngestionService *service.IngestionService
	AuditService     *service.AuditService
	SSEBroker        *sse.SSEBroker
}

type Handler struct {
	db        *sql.DB
	auth      *service.AuthService
	events    *service.EventService
	dossiers  *service.DossierService
	ingestion *service.IngestionService
	audit     *service.AuditService
	broker    *sse.SSEBroker
}

func New(cfg Config) *Handler {
	return &Handler{
		db:        cfg.DB,
		auth:      cfg.AuthService,
		events:    cfg.EventService,
		dossiers:  cfg.DossierService,
		ingestion: cfg.IngestionService,
		audit:     cfg.AuditService,
		broker:    cfg.SSEBroker,
	}
}
