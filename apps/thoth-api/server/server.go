package server

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel/attribute"

	"github.com/aleconstancio/thoth/infra/health"
	"github.com/aleconstancio/thoth/util/middleware/cors"
	"github.com/aleconstancio/thoth/util/middleware/ratelimit"
	"github.com/aleconstancio/thoth/util/middleware/security"
	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/middleware/rbac"
	"github.com/aleconstancio/thoth/util/sse"
	"github.com/aleconstancio/thoth/util/tracing"
	"github.com/aleconstancio/thoth/util/idgen"

	"github.com/aleconstancio/thoth/apps/thoth-api/handler"
	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/siren/posts"
)

type Config struct {
	Port            string
	JWTSecret       []byte
	DB              *sql.DB
	Broker          *sse.SSEBroker
	CORSOrigins     []string
	RateLimiter     *ratelimit.RateLimiter
	AuthRateLimiter *ratelimit.RateLimiter
}

func New(cfg Config) *http.Server {
	eventRepo := repository.NewEventRepository(cfg.DB)
	dossierRepo := repository.NewDossierRepository(cfg.DB)
	ingestionRepo := repository.NewIngestionRepository(cfg.DB)
	auditRepo := repository.NewAuditRepository(cfg.DB)
	authRepo := repository.NewAuthRepository(cfg.DB)

	authSvc := service.NewAuthService(authRepo, cfg.JWTSecret)
	eventSvc := service.NewEventService(eventRepo)
	dossierSvc := service.NewDossierService(dossierRepo)
	ingestionSvc := service.NewIngestionService(ingestionRepo)
	auditSvc := service.NewAuditService(auditRepo)

	h := handler.New(handler.Config{
		Health:           &health.DBChecker{DB: cfg.DB},
		AuthService:      authSvc,
		EventService:     eventSvc,
		DossierService:   dossierSvc,
		IngestionService: ingestionSvc,
		AuditService:     auditSvc,
		SSEBroker:        cfg.Broker,
	})

	r := chi.NewRouter()

	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)
	r.Use(security.Headers)
	r.Use(security.RequestID(func() string { return idgen.NewID() }))
	r.Use(cors.Middleware(corsOptions(cfg.CORSOrigins)))
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, span := tracing.StartSpan(r.Context(), r.Method+" "+r.URL.Path)
			defer span.End()
			span.SetAttributes(
				attribute.String("http.method", r.Method),
				attribute.String("http.url", r.URL.String()),
			)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})

	r.Get("/health", h.Health)

	r.With(cfg.AuthRateLimiter.Middleware).Post("/api/auth/login", h.Login)
	r.With(cfg.AuthRateLimiter.Middleware).Post("/api/auth/refresh", h.Refresh)

	r.Group(func(r chi.Router) {
		r.Use(authmw.Auth(cfg.JWTSecret))
		r.Use(authmw.RequireOrganization)
		r.Use(rbac.RequireRole("admin", "lawyer", "reviewer", "viewer"))
		r.Use(cfg.RateLimiter.Middleware)

		r.Get("/api/events", h.ListEvents)
		r.Post("/api/events/promote", h.PromoteEvent)
		r.Get("/api/dossiers", h.ListDossiers)
		r.Get("/api/ingestion", h.GetIngestion)
		r.Get("/api/audit/logs", h.ListAuditLogs)
		r.Post("/api/auth/logout", h.Logout)
		r.Get("/api/v1/realtime/stream", h.SSEStream)

		postsRepo := posts.NewRepository(cfg.DB)
		postsHandler := posts.NewHandler(postsRepo)
		r.Mount("/api/posts", postsHandler.Routes())
	})

	return &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  120 * time.Second,
	}
}

func corsOptions(origins []string) cors.Options {
	opts := cors.DefaultOptions()
	if len(origins) > 0 {
		opts.AllowedOrigins = origins
	}
	return opts
}
