package server

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/aleconstancio/thoth/go-libs/util/middleware/cors"
	"github.com/aleconstancio/thoth/go-libs/util/middleware/security"
	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
	"github.com/aleconstancio/thoth/go-libs/util/middleware/rbac"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
	"github.com/aleconstancio/thoth/go-libs/util/idgen"

	"github.com/aleconstancio/thoth/apps/thoth-api/handler"
	"github.com/aleconstancio/thoth/apps/thoth-api/service"
)

type Config struct {
	Port      string
	JWTSecret []byte
	DB        *sql.DB
	Broker    *sse.SSEBroker
}

func New(cfg Config) *http.Server {
	authSvc := service.NewAuthService(cfg.DB, cfg.JWTSecret)
	eventSvc := service.NewEventService(cfg.DB)
	dossierSvc := service.NewDossierService(cfg.DB)
	ingestionSvc := service.NewIngestionService(cfg.DB)
	auditSvc := service.NewAuditService(cfg.DB)

	h := handler.New(handler.Config{
		AuthService:      authSvc,
		EventService:     eventSvc,
		DossierService:   dossierSvc,
		IngestionService: ingestionSvc,
		AuditService:     auditSvc,
		SSEBroker:        cfg.Broker,
		DB:               cfg.DB,
	})

	r := chi.NewRouter()

	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)
	r.Use(security.Headers)
	r.Use(security.RequestID(func() string { return idgen.NewID() }))
	r.Use(cors.Middleware(cors.DefaultOptions()))

	r.Get("/health", h.Health)

	r.Post("/api/auth/login", h.Login)
	r.Post("/api/auth/refresh", h.Refresh)

	r.Group(func(r chi.Router) {
		r.Use(authmw.Auth(cfg.JWTSecret))
		r.Use(rbac.RequireRole("admin", "lawyer", "reviewer", "viewer"))

		r.Get("/api/events", h.ListEvents)
		r.Post("/api/events/promote", h.PromoteEvent)
		r.Get("/api/dossiers", h.ListDossiers)
		r.Get("/api/ingestion", h.GetIngestion)
		r.Get("/api/audit/logs", h.ListAuditLogs)
		r.Get("/api/v1/realtime/stream", h.SSEStream)
	})

	return &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}
