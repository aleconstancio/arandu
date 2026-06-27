package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aleconstancio/talos/talos"
	"github.com/aleconstancio/talos/apps/talos-agentd/config"
	"github.com/aleconstancio/talos/apps/talos-agentd/server"
	"github.com/aleconstancio/talos/apps/talos-agentd/service"
	"github.com/aleconstancio/talos/behavior/session"
	"github.com/aleconstancio/talos/engine/core/gateway/mcp"
	"github.com/aleconstancio/minos/health"
	"github.com/aleconstancio/talos/behavior/learning"
	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
	_ "github.com/aleconstancio/talos/engine/providers/gemini"
	_ "github.com/aleconstancio/talos/engine/providers/openrouter"
	"github.com/aleconstancio/talos/engine/core/prompt"
	complianceext "github.com/aleconstancio/talos/extensions/compliance"
	memoryproviders "github.com/aleconstancio/talos/engine/memory/providers"
	"github.com/aleconstancio/talos/behavior/persona"
	"github.com/aleconstancio/minos/middleware/ratelimit"
	middlewaresentry "github.com/aleconstancio/minos/middleware/sentry"
	"github.com/aleconstancio/minos/sse"
	"github.com/aleconstancio/minos/tracing"
	"github.com/aleconstancio/minos/worker"
	_ "github.com/lib/pq"
	"github.com/spf13/cobra"
)

var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "talos-agentd",
		Short: "Talos Agent Daemon",
		RunE:  runServer,
	}
	rootCmd.AddCommand(config.SchemaCommand())
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func runServer(cmd *cobra.Command, args []string) error {
	var cfg *config.AgentConfig
	var err error

	configPath := os.Getenv("TALOS_AGENT_CONFIG")
	if configPath != "" {
		cfg, err = config.Load(configPath)
		if err != nil {
			slog.Default().Warn("failed to load config file, falling back to env", "path", configPath, "error", err)
			cfg, err = config.LoadFromEnv()
			if err != nil {
				return err
			}
		} else {
			jwtSecret := os.Getenv("TALOS_JWT_SECRET")
			if jwtSecret == "" {
				return fmt.Errorf("TALOS_JWT_SECRET environment variable is required")
			}
			cfg.JWTSecret = []byte(jwtSecret)
		}
	} else {
		cfg, err = config.LoadFromEnv()
		if err != nil {
			return err
		}
	}

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("config validation: %w", err)
	}

	if err := middlewaresentry.Init(middlewaresentry.Config{
		DSN:         os.Getenv("SENTRY_DSN"),
		Environment: os.Getenv("ENV"),
		ServiceName: "talos-agentd",
	}); err != nil {
		slog.Default().Warn("sentry init failed", "error", err)
	}
	defer middlewaresentry.Flush()

	if cfg.Debug {
		slog.SetDefault(slog.New(middlewaresentry.NewSlogErrorHandler(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	} else {
		slog.SetDefault(slog.New(middlewaresentry.NewSlogErrorHandler(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdownTracing, err := tracing.InitExporterFromEnv(ctx)
	if err != nil {
		slog.Default().Warn("failed to init tracing exporter", "error", err)
	}
	if shutdownTracing != nil {
		defer func() {
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()
			if err := shutdownTracing(shutdownCtx); err != nil {
				slog.Default().Warn("tracing shutdown error", "error", err)
			}
		}()
	}

	// Initialize session store — prefer Postgres when DATABASE_URL is set
	var sessionStore session.Store
	var memStore domain.MemoryProvider
	var db *sql.DB
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		var err error
		db, err = sql.Open("postgres", dsn)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer db.Close()
		if err := db.PingContext(ctx); err != nil {
			return fmt.Errorf("failed to ping database: %w", err)
		}

		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(5 * time.Minute)
		db.SetConnMaxIdleTime(3 * time.Minute)

		pgSessionStore := &session.PostgresStore{DB: db}
		if err := pgSessionStore.EnsureSchema(ctx); err != nil {
			return fmt.Errorf("failed to ensure session schema: %w", err)
		}
		sessionStore = pgSessionStore
		slog.Default().Info("session store: postgres")

		pg := &memoryproviders.PostgresProvider{DB: db}
		if err := pg.EnsureSchema(ctx); err != nil {
			return fmt.Errorf("failed to ensure memory schema: %w", err)
		}
		memStore = pg
		slog.Default().Info("memory store: postgres")
	} else {
		sessionStore = session.NewMemoryStore()
		memStore = memoryproviders.NewInMemoryProvider()
		slog.Default().Info("session store: in-memory (set DATABASE_URL for persistence)")
		slog.Default().Info("memory store: in-memory (set DATABASE_URL for persistence)")
	}

	// Create prompt engine for budgeted context assembly
	promptEngine := prompt.NewEngineWithOptions(nil, prompt.WithAnonymizer(complianceext.NewAnonymizer(nil)))

	// Create persona resolver (nil repo = uses fallback defaults)
	personaResolver := persona.NewResolver(nil)

	// Create MCP registry
	mcpRegistry := mcp.NewMCPRegistry()

	// Build SDK options for common wiring
	port := 8081
	fmt.Sscanf(cfg.Port, "%d", &port)

	sdkOpts := []talos.Option{
		talos.WithPort(port),
		talos.WithSessionStore(sessionStore),
		talos.WithMemoryStore(memStore),
		talos.WithPromptEngine(promptEngine),
		talos.WithPersonaResolver(personaResolver),
		talos.WithMCPRegistry(mcpRegistry),
	}

	// Add providers to SDK
	for name, providerCfg := range cfg.Providers {
		sdkOpts = append(sdkOpts, talos.WithProvider(name, talos.ProviderConfig{
			Type:    providerCfg.Type,
			BaseURL: providerCfg.BaseURL,
			APIKey:  providerCfg.APIKey,
		}))
	}

	// Create SDK server (triggers wire on first use)
	talosSrv := talos.NewServer(sdkOpts...)

	// Extract wired components from SDK
	broker := talosSrv.Broker()
	if broker == nil {
		broker = sse.NewSSEBroker(
			sse.WithHistoryLimit(500),
			sse.WithHeartbeat(25*time.Second),
		)
	}

	// Create learning executor with consolidation and eviction
	_, dispatcher := learning.SetupExecutor(memStore, slog.Default())

	// Initialize providers map for AgentService
	providers := make(map[string]domain.LLMClient)
	for name, providerCfg := range cfg.Providers {
		providerCfg.Name = name
		client, err := llmiface.NewProvider(providerCfg)
		if err != nil {
			slog.Default().Warn("failed to initialize provider", "provider", name, "error", err)
			continue
		}
		providers[name] = client
		slog.Default().Info("provider initialized", "name", name, "type", providerCfg.Type)
	}

	if len(providers) == 0 {
		return fmt.Errorf("no providers configured. Set OPENROUTER_API_KEY or GEMINI_API_KEY")
	}

	agentSvc := service.NewAgentService(
		sessionStore,
		providers,
		cfg.DefaultModel,
		cfg.DefaultProvider,
		slog.Default(),
	).WithLearningDispatcher(dispatcher).
		WithPromptEngine(promptEngine).
		WithPersonaResolver(personaResolver).
		WithMemoryStore(memStore).
		WithBroker(broker).
		WithMaxTurns(cfg.MaxTurns).
		WithMCPRegistry(mcpRegistry)

	// Wire MCP servers
	if len(cfg.MCP) > 0 {
		if err := agentSvc.LoadMCP(ctx, cfg.MCP); err != nil {
			slog.Default().Error("MCP loading failed", "error", err)
		}
	}

	if cfg.PackPath != "" {
		if err := agentSvc.LoadPack(ctx, cfg.PackPath); err != nil {
			return fmt.Errorf("load domain pack %q: %w", cfg.PackPath, err)
		}
		slog.Default().Info("domain pack loaded", "path", cfg.PackPath)
	}

	limiter := ratelimit.New(100)

	cleanupWorker := worker.NewBackgroundWorker("rate-limiter-cleanup", 5*time.Minute, func(ctx context.Context) {
		limiter.CleanupExpired()
	})
	go cleanupWorker.Run(ctx)

	// Parse MaxSessionAge and start session cleanup worker
	maxSessionAge, err := time.ParseDuration(cfg.MaxSessionAge)
	if err != nil {
		slog.Default().Warn("invalid MaxSessionAge, defaulting to 24h", "value", cfg.MaxSessionAge, "error", err)
		maxSessionAge = 24 * time.Hour
	}
	sessionCleanupWorker := worker.NewBackgroundWorker("session-cleanup", 1*time.Hour, func(ctx context.Context) {
		removed, err := sessionStore.CleanupExpired(ctx, maxSessionAge)
		if err != nil {
			slog.Default().Error("session cleanup failed", "error", err)
		} else if removed > 0 {
			slog.Default().Info("session cleanup completed", "removed", removed)
		}
	})
	go sessionCleanupWorker.Run(ctx)

	// Create health checker
	var healthChecker health.Checker
	if db != nil {
		healthChecker = &health.DBChecker{DB: db}
	}

	srv := server.New(server.Config{
		Port:        cfg.Port,
		JWTSecret:   cfg.JWTSecret,
		Broker:      broker,
		RateLimiter: limiter,
		CORSOrigins: cfg.CORSOrigins,
		Logger:      slog.Default(),
		Health:      healthChecker,
	}, agentSvc)

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig

		slog.Default().Info("shutting down...")
		cancel()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()
		srv.Shutdown(shutdownCtx)
	}()

	slog.Default().Info("talos-agentd starting",
		"port", cfg.Port,
		"providers", len(providers),
		"default_model", cfg.DefaultModel,
		"default_provider", cfg.DefaultProvider,
	)

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Default().Error("server error", "error", err)
		return err
	}
	return nil
}
