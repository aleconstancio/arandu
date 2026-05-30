package handler

import (
	"database/sql"

	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
)

type Config struct {
	AuthService      *service.AuthService
	EventService     *service.EventService
	DossierService   *service.DossierService
	IngestionService *service.IngestionService
	AuditService     *service.AuditService
	SSEBroker        *sse.SSEBroker
	DB               *sql.DB
}

type Handler struct {
	auth      *service.AuthService
	events    *service.EventService
	dossiers  *service.DossierService
	ingestion *service.IngestionService
	audit     *service.AuditService
	broker    *sse.SSEBroker
	db        *sql.DB
}

func New(cfg Config) *Handler {
	return &Handler{
		auth:      cfg.AuthService,
		events:    cfg.EventService,
		dossiers:  cfg.DossierService,
		ingestion: cfg.IngestionService,
		audit:     cfg.AuditService,
		broker:    cfg.SSEBroker,
		db:        cfg.DB,
	}
}
