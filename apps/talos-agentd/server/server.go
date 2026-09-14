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

	"github.com/urupedev/arandu/v2/apps/talos-agentd/handler"
	"github.com/urupedev/arandu/v2/apps/talos-agentd/service"
)

type Config struct {
	Port        string
	JWTSecret   []byte
	Broker      *sse.SSEBroker
	CORSOrigins []string
	RateLimiter *ratelimit.RateLimiter
	Logger      *slog.Logger
	Health      health.Checker
}

func New(cfg Config, agentSvc *service.AgentService) *http.Server {
	h := handler.New(handler.Config{
		AgentService: agentSvc,
		SSEBroker:    cfg.Broker,
		Logger:       cfg.Logger,
		Health:       cfg.Health,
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
