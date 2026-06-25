// Package server assembles the HTTP server with middleware and routes.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel/attribute"

	"github.com/aleconstancio/minos/health"
	authmw "github.com/aleconstancio/minos/middleware/auth"
	"github.com/aleconstancio/minos/middleware/cors"
	"github.com/aleconstancio/minos/middleware/ratelimit"
	"github.com/aleconstancio/minos/middleware/rbac"
	"github.com/aleconstancio/minos/middleware/security"
	"github.com/aleconstancio/minos/sse"
	"github.com/aleconstancio/minos/tracing"
	"github.com/aleconstancio/minos/idgen"

	"github.com/aleconstancio/talos/apps/talos-agentd/handler"
	"github.com/aleconstancio/talos/apps/talos-agentd/service"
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

	// New route structure with agent_id path parameter
	r.Group(func(r chi.Router) {
		r.Use(authmw.Auth(cfg.JWTSecret))
		r.Use(authmw.RequireOrganization)
		r.Use(rbac.RequireRole("admin", "lawyer", "reviewer", "viewer"))
		r.Use(cfg.RateLimiter.Middleware)

		r.Route("/v1/agents/{agent_id}", func(r chi.Router) {
			r.Post("/chat", h.Chat)
			r.Get("/chat/{sessionID}/stream", h.Stream)
			r.Get("/sessions", h.ListSessions)
			r.Get("/sessions/{sessionID}", h.GetSession)
			r.Post("/tools/register", h.RegisterTool)
			r.Get("/tools", h.ListTools)
			r.Delete("/tools/{name}", h.DeleteTool)
		})
	})

	// Legacy routes with deprecation headers (backward compatibility)
	r.Group(func(r chi.Router) {
		r.Use(authmw.Auth(cfg.JWTSecret))
		r.Use(authmw.RequireOrganization)
		r.Use(rbac.RequireRole("admin", "lawyer", "reviewer", "viewer"))
		r.Use(cfg.RateLimiter.Middleware)
		r.Use(deprecationMiddleware)

		r.Post("/api/v1/agent/chat", h.Chat)
		r.Get("/api/v1/agent/chat/{sessionID}/stream", h.Stream)
		r.Get("/api/v1/agent/sessions", h.ListSessions)
		r.Get("/api/v1/agent/sessions/{sessionID}", h.GetSession)
		r.Post("/api/v1/agent/tools/register", h.RegisterTool)
		r.Get("/api/v1/agent/tools", h.ListTools)
		r.Delete("/api/v1/agent/tools/{name}", h.DeleteTool)
	})

	return &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  120 * time.Second,
	}
}

func deprecationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Deprecation", "true")
		w.Header().Set("Sunset", "Sat, 01 Jan 2027 00:00:00 GMT")
		// Note: Link header would need the new route path, but we don't have agent_id here
		// For now, just indicate deprecation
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
