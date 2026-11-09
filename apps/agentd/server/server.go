// Package server assembles the HTTP server with middleware and routes.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel/attribute"

	"github.com/urupedev/arandu/v2/infra/health"
	"github.com/urupedev/arandu/v2/infra/idgen"
	authmw "github.com/urupedev/arandu/v2/infra/middleware/auth"
	"github.com/urupedev/arandu/v2/infra/middleware/cors"
	"github.com/urupedev/arandu/v2/infra/middleware/ratelimit"
	"github.com/urupedev/arandu/v2/infra/middleware/rbac"
	"github.com/urupedev/arandu/v2/infra/middleware/security"
	"github.com/urupedev/arandu/v2/infra/sse"
	"github.com/urupedev/arandu/v2/infra/tracing"

	"github.com/urupedev/arandu/v2/apps/agentd/handler"
	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/apps/agentd/service"
	runstore "github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/engine/core/agent/control"
)

type Config struct {
	Port        string
	JWTSecret   []byte
	Broker      *sse.SSEBroker
	CORSOrigins []string
	RateLimiter *ratelimit.RateLimiter
	Logger      *slog.Logger
	Health      health.Checker
	RunService  *runs.Service
	// GoalStore enables the goal endpoints. Nil answers 503 GOALS_DISABLED.
	GoalStore runs.GoalStore
	// Usage enables GET /v1/usage. Nil answers 503 USAGE_DISABLED.
	Usage runs.UsageQuerier
	// Providers enables the provider setup endpoints. Nil answers 503
	// PROVIDERS_DISABLED. These endpoints never start auth during a read.
	Providers runs.ProviderRegistry
	// Control is injected into the agent service when non-nil. Control tools
	// are agent-callable only; the runtime never exposes them over HTTP.
	Control *control.Service
}

func New(cfg Config, agentSvc *service.AgentService) *http.Server {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	h := handler.New(handler.Config{
		AgentService: agentSvc,
		SSEBroker:    cfg.Broker,
		Logger:       logger,
		Health:       cfg.Health,
	})
	runService := cfg.RunService
	if runService == nil {
		runService = runs.NewService(runstore.NewMemoryStore(), runs.WithLogger(logger))
		logger.Warn("run service not configured; using an in-memory store")
	}
	if cfg.Control != nil && agentSvc != nil {
		agentSvc.WithControl(cfg.Control)
	}
	runHandler := runs.NewHandler(runs.HandlerConfig{
		Service:   runService,
		Goals:     cfg.GoalStore,
		Usage:     cfg.Usage,
		Providers: cfg.Providers,
		Logger:    logger,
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

	r.Route("/v1/runs", func(r chi.Router) {
		r.Use(authMiddleware(cfg)...)
		r.NotFound(runHandler.NotFound)
		r.MethodNotAllowed(runHandler.MethodNotAllowed)
		r.Post("/", runHandler.Create)
		r.Get("/{runID}", runHandler.Get)
		r.Get("/{runID}/events", runHandler.Events)
		r.Post("/{runID}/cancel", runHandler.Cancel)
		r.Post("/{runID}/resume", runHandler.Resume)
		r.Post("/{runID}/steer", runHandler.Steer)
		r.Get("/{runID}/checkpoints", runHandler.Checkpoints)
	})

	r.Route("/v1/goals", func(r chi.Router) {
		r.Use(authMiddleware(cfg)...)
		r.NotFound(runHandler.NotFound)
		r.MethodNotAllowed(runHandler.MethodNotAllowed)
		r.Get("/{runID}", runHandler.GetGoal)
		r.Post("/{runID}/pause", runHandler.PauseGoal)
		r.Post("/{runID}/resume", runHandler.ResumeGoal)
	})

	r.Route("/v1/usage", func(r chi.Router) {
		r.Use(authMiddleware(cfg)...)
		r.NotFound(runHandler.NotFound)
		r.MethodNotAllowed(runHandler.MethodNotAllowed)
		r.Get("/", runHandler.Usage)
	})

	r.Route("/v1/providers", func(r chi.Router) {
		r.Use(authMiddleware(cfg)...)
		r.NotFound(runHandler.NotFound)
		r.MethodNotAllowed(runHandler.MethodNotAllowed)
		r.Get("/", runHandler.ListProviders)
		r.Post("/{instance}/auth/start", runHandler.StartProviderAuth)
		r.Post("/{instance}/auth/complete", runHandler.CompleteProviderAuth)
		r.Post("/{instance}/auth/cancel", runHandler.CancelProviderAuth)
		r.Post("/{instance}/logout", runHandler.LogoutProvider)
	})

	r.Route("/v1/agents/{agent_id}", func(r chi.Router) {
		r.Use(authMiddleware(cfg)...)
		r.Post("/chat", h.Chat)
		r.Get("/chat/{sessionID}/stream", h.Stream)
		r.Get("/sessions", h.ListSessions)
		r.Get("/sessions/{sessionID}", h.GetSession)
		r.Post("/tools/register", h.RegisterTool)
		r.Get("/tools", h.ListTools)
		r.Delete("/tools/{name}", h.DeleteTool)
	})

	// Legacy routes with deprecation headers (backward compatibility)
	r.Route("/api/v1/agent", func(r chi.Router) {
		r.Use(authMiddleware(cfg)...)
		r.Use(deprecationMiddleware)
		r.Post("/chat", h.Chat)
		r.Get("/chat/{sessionID}/stream", h.Stream)
		r.Get("/sessions", h.ListSessions)
		r.Get("/sessions/{sessionID}", h.GetSession)
		r.Post("/tools/register", h.RegisterTool)
		r.Get("/tools", h.ListTools)
		r.Delete("/tools/{name}", h.DeleteTool)
	})

	return &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  120 * time.Second,
	}
}

func authMiddleware(cfg Config) []func(http.Handler) http.Handler {
	return []func(http.Handler) http.Handler{
		authmw.Auth(cfg.JWTSecret),
		authmw.RequireOrganization,
		rbac.RequireRole("admin", "lawyer", "reviewer", "viewer"),
		cfg.RateLimiter.Middleware,
	}
}

func deprecationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Deprecation", "true")
		w.Header().Set("Sunset", "Sat, 01 Jan 2027 00:00:00 GMT")
		// Link header intentionally omitted — the new route requires agent_id
		// in the path, so a static link cannot be meaningful here.
		next.ServeHTTP(w, r)
	})
}

func corsOptions(origins []string) cors.Options {
	opts := cors.DefaultOptions()
	if len(origins) > 0 {
		opts.AllowedOrigins = origins
	}
	return opts
}
