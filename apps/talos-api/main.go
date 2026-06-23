package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aleconstancio/minos/db"
	"github.com/aleconstancio/talos/util/middleware/ratelimit"
	middlewaresentry "github.com/aleconstancio/talos/util/middleware/sentry"
	"github.com/aleconstancio/talos/util/sse"
	"github.com/aleconstancio/talos/util/tracing"
	"github.com/aleconstancio/minos/worker"
	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
	"github.com/aleconstancio/talos/engine/providers/telegram"
	"github.com/aleconstancio/talos/engine/providers/twitter"
	"github.com/aleconstancio/talos/engine/providers/bluesky"

	"github.com/aleconstancio/talos/apps/talos-api/config"
	appDB "github.com/aleconstancio/talos/apps/talos-api/db"
	"github.com/aleconstancio/talos/apps/talos-api/db/migrations"
	"github.com/aleconstancio/talos/apps/talos-api/seed"
	"github.com/aleconstancio/talos/apps/talos-api/server"
)

var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func main() {
	cfg := config.Load()

	if err := middlewaresentry.Init(middlewaresentry.Config{
		DSN:         os.Getenv("SENTRY_DSN"),
		Environment: os.Getenv("ENV"),
		ServiceName: "talos-api",
	}); err != nil {
		log.Printf("sentry init failed: %v", err)
	}
	defer middlewaresentry.Flush()

	slog.SetDefault(slog.New(middlewaresentry.NewSlogErrorHandler(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
	)))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdownTracing, err := tracing.InitExporterFromEnv(ctx)
	if err != nil {
		slog.Warn("tracing exporter init failed", "error", err)
	}
	if shutdownTracing != nil {
		defer func() {
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()
			if err := shutdownTracing(shutdownCtx); err != nil {
				slog.Warn("tracing shutdown error", "error", err)
			}
		}()
	}

	database, err := appDB.Connect(cfg.DatabaseURL, appDB.WithPool(cfg.DBMaxOpenConns, cfg.DBMaxIdleConns))
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	if err := db.MigrateFromFS(database, migrations.FS, "."); err != nil {
		slog.Error("database migrations failed", "error", err)
		os.Exit(1)
	}

	if err := seed.Run(ctx, database, seed.Config{
		AdminEmail:    cfg.AdminEmail,
		AdminPassword: cfg.AdminPassword,
	}); err != nil {
		slog.Warn("seed warning", "error", err)
	}

	broker := sse.NewSSEBroker(
		sse.WithHistoryLimit(500),
		sse.WithHeartbeat(25*time.Second),
	)

	limiter := ratelimit.New(100)
	authRateLimiter := ratelimit.New(5)

	cleanupWorker := worker.NewBackgroundWorker("rate-limiter-cleanup", 5*time.Minute, func(ctx context.Context) {
		limiter.CleanupExpired()
		authRateLimiter.CleanupExpired()
	})
	go cleanupWorker.Run(ctx)

	var llmGateway *gateway.Gateway
	if cfg.LLMAPIKey != "" {
		llmClient, err := llmiface.NewProvider(llmiface.ProviderConfig{
			Type:   cfg.LLMProvider,
			APIKey: cfg.LLMAPIKey,
		})
		if err != nil {
			slog.Warn("failed to create LLM provider", "error", err)
		} else {
			llmGateway = gateway.NewGateway(llmClient)
		}
	}

	// Initialize social media providers
	if p := telegram.New(); p != nil {
		slog.Info("telegram provider initialized")
	}
	if p := twitter.New(); p != nil {
		slog.Info("twitter provider initialized")
	}
	if p := bluesky.New(); p != nil {
		slog.Info("bluesky provider initialized")
	}

	srv := server.New(server.Config{
		Port:            cfg.Port,
		JWTSecret:       []byte(cfg.JWTSecret),
		DB:              database,
		Broker:          broker,
		CORSOrigins:     cfg.CORSOrigins,
		RateLimiter:     limiter,
		AuthRateLimiter: authRateLimiter,
		LLMGateway:      llmGateway,
	})

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig

		slog.Info("shutting down")
		cancel()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()
		srv.Shutdown(shutdownCtx)
	}()

	slog.Info("listening", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
