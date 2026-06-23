package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel/attribute"

	"github.com/aleconstancio/minos/health"
	"github.com/aleconstancio/talos/util/middleware/cors"
	"github.com/aleconstancio/talos/util/middleware/ratelimit"
	"github.com/aleconstancio/talos/util/middleware/security"
	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/middleware/rbac"
	"github.com/aleconstancio/talos/util/sse"
	"github.com/aleconstancio/talos/util/tracing"
	"github.com/aleconstancio/talos/util/idgen"

	"log/slog"

	"github.com/aleconstancio/talos/apps/talos-api/handler"
	"github.com/aleconstancio/talos/apps/talos-api/repository"
	"github.com/aleconstancio/talos/apps/talos-api/service"
	"github.com/aleconstancio/siren/talos-domain/admin"
	"github.com/aleconstancio/siren/talos-domain/billing"
	"github.com/aleconstancio/siren/talos-domain/copilot"
	"github.com/aleconstancio/siren/talos-domain/integrations"
	"github.com/aleconstancio/siren/talos-domain/media"
	"github.com/aleconstancio/siren/talos-domain/notifications"
	"github.com/aleconstancio/siren/talos-domain/posts"
	"github.com/aleconstancio/siren/talos-domain/scheduler"
	sirenv "github.com/aleconstancio/siren/talos-domain/video"
	"github.com/aleconstancio/siren/talos-domain/webhooks"
	"github.com/aleconstancio/siren/talos-domain/user"
	"github.com/aleconstancio/siren/talos-domain/projects"
	"github.com/aleconstancio/siren/talos-domain/settings"
	"github.com/aleconstancio/siren/talos-domain/analytics"
	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/minos/worker"
)

type Config struct {
	Port            string
	JWTSecret       []byte
	DB              *sql.DB
	Broker          *sse.SSEBroker
	CORSOrigins     []string
	RateLimiter     *ratelimit.RateLimiter
	AuthRateLimiter *ratelimit.RateLimiter
	LLMGateway      *gateway.Gateway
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

	r.Post("/api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&struct{}{})
		json.NewEncoder(w).Encode(map[string]string{"status": "registered"})
	})
	r.Post("/api/auth/forgot", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "sent"})
	})
	r.Get("/api/auth/can-register", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]bool{"canRegister": true})
	})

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

		videoRepo := sirenv.NewRepository(cfg.DB)
		videoHandler := sirenv.NewHandler(videoRepo)
		r.Mount("/api/video", videoHandler.Routes())

		integrationsRepo := integrations.NewRepository(cfg.DB)
		integrationsHandler := integrations.NewHandler(integrationsRepo)
		r.Mount("/api/integrations", integrationsHandler.Routes())

		mediaRepo := media.NewRepository(cfg.DB)
		mediaHandler := media.NewHandler(mediaRepo, "/uploads")
		r.Mount("/api/media", mediaHandler.Routes())

		billingRepo := billing.NewRepository(cfg.DB)
		billingHandler := billing.NewHandler(billingRepo)
		r.Mount("/api/billing", billingHandler.Routes())

		webhooksRepo := webhooks.NewRepository(cfg.DB)
		webhooksHandler := webhooks.NewHandler(webhooksRepo)
		r.Mount("/api/webhooks", webhooksHandler.Routes())

		notificationsRepo := notifications.NewRepository(cfg.DB)
		notificationsHandler := notifications.NewHandler(notificationsRepo)
		r.Mount("/api/notifications", notificationsHandler.Routes())

		adminRepo := admin.NewRepository(cfg.DB)
		adminHandler := admin.NewHandler(adminRepo)
		r.Mount("/api/admin", adminHandler.Routes())

		userRepo := user.NewRepository(cfg.DB)
		userHandler := user.NewHandler(userRepo)
		r.Mount("/api/user", userHandler.Routes())

		projectsRepo := projects.NewRepository(cfg.DB)
		projectsHandler := projects.NewHandler(projectsRepo)
		r.Mount("/api/projects", projectsHandler.Routes())

		settingsRepo := settings.NewRepository(cfg.DB)
		settingsHandler := settings.NewHandler(settingsRepo)
		r.Mount("/api/settings", settingsHandler.Routes())

		analyticsRepo := analytics.NewRepository(cfg.DB)
		analyticsHandler := analytics.NewHandler(analyticsRepo)
		r.Mount("/api/analytics", analyticsHandler.Routes())

		if cfg.LLMGateway != nil {
			agentRunner := copilot.NewTalosAgentRunner(cfg.LLMGateway)
			copilotHandler := copilot.NewHandler(agentRunner)
			r.Mount("/api/copilot", copilotHandler.Routes())
		}
	})

	// Event worker for outbox processing
	logger := slog.Default().With("component", "talos-api")
	eventRouter := &scheduler.SimpleRouter{}
	eventWorker := worker.NewWorker(make(chan worker.Event, 100), eventRouter, worker.WithLogger(logger))

	postScheduler := scheduler.NewPostScheduler(cfg.DB, eventWorker, logger)
	postPublishHandler := scheduler.NewPostPublishHandler(postScheduler, logger)
	tokenRefreshHandler := scheduler.NewTokenRefreshHandler(postScheduler, logger)
	emailSendHandler := scheduler.NewEmailSendHandler(postScheduler, logger)

	eventWorker.Register("post.publish", postPublishHandler)
	eventWorker.Register("integration.refresh_token", tokenRefreshHandler)
	eventWorker.Register("email.send", emailSendHandler)

	// Start background workers
	go eventWorker.Run(context.Background())

	outboxProcessor := worker.NewOutboxProcessor(cfg.DB, func(ctx context.Context, event worker.Event) error {
		_, err := eventWorker.ProcessEvent(ctx, event)
		return err
	}, 5*time.Second)
	go outboxProcessor.Run(context.Background())

	missingPostsWorker := worker.NewBackgroundWorker("missing-posts-checker", 1*time.Hour, func(ctx context.Context) {
		postScheduler.CheckMissingPosts(ctx)
	})
	go missingPostsWorker.Run(context.Background())

	return &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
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
