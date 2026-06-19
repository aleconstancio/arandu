// Package server assembles the HTTP server with middleware and routes.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel/attribute"

	"github.com/aleconstancio/thoth/go-libs/health"
	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
	"github.com/aleconstancio/thoth/go-libs/util/middleware/cors"
	"github.com/aleconstancio/thoth/go-libs/util/middleware/ratelimit"
	"github.com/aleconstancio/thoth/go-libs/util/middleware/rbac"
	"github.com/aleconstancio/thoth/go-libs/util/middleware/security"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
	"github.com/aleconstancio/thoth/go-libs/util/tracing"
	"github.com/aleconstancio/thoth/go-libs/util/idgen"

	"github.com/aleconstancio/thoth/apps/thoth-agentd/handler"
	"github.com/aleconstancio/thoth/apps/thoth-agentd/service"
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

	r.Group(func(r chi.Router) {
		r.Use(authmw.Auth(cfg.JWTSecret))
		r.Use(authmw.RequireTenant)
		r.Use(rbac.RequireRole("admin", "lawyer", "reviewer", "viewer"))
		r.Use(cfg.RateLimiter.Middleware)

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

func corsOptions(origins []string) cors.Options {
	opts := cors.DefaultOptions()
	if len(origins) > 0 {
		opts.AllowedOrigins = origins
	}
	return opts
}
