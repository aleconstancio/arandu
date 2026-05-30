package handler

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/aleconstancio/thoth/go-libs/util/middleware/cors"
	"github.com/aleconstancio/thoth/go-libs/util/middleware/security"
	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
	"github.com/aleconstancio/thoth/go-libs/util/middleware/rbac"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
	"github.com/aleconstancio/thoth/go-libs/util/idgen"

	"{{PROJECT_NAME}}/backend/internal/service"
)

type Config struct {
	JWTSecret []byte
	DB        *sql.DB
	Broker    *sse.SSEBroker
}

func NewRouter(cfg Config) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)
	r.Use(security.Headers)
	r.Use(security.RequestID(func() string { return idgen.NewID() }))
	r.Use(cors.Middleware(cors.DefaultOptions()))

	healthSvc := service.NewHealthService(cfg.DB)

	r.Get("/health", healthSvc.Health)

	r.Group(func(r chi.Router) {
		r.Use(authmw.Auth(cfg.JWTSecret))
		r.Use(rbac.RequireRole("admin", "user", "viewer"))

		// Add your protected routes here
	})

	return r
}
