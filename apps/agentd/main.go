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

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/cobra"
	"github.com/urupedev/arandu/v2/apps/agentd/config"
	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/apps/agentd/server"
	"github.com/urupedev/arandu/v2/apps/agentd/service"
	"github.com/urupedev/arandu/v2/arandu"
	"github.com/urupedev/arandu/v2/behavior/goal"
	"github.com/urupedev/arandu/v2/behavior/learning"
	"github.com/urupedev/arandu/v2/behavior/persona"
	runstore "github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/behavior/session"
	"github.com/urupedev/arandu/v2/behavior/usage"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/agent/provider"
	"github.com/urupedev/arandu/v2/engine/core/gateway/mcp"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
	memoryproviders "github.com/urupedev/arandu/v2/engine/memory/providers"
	_ "github.com/urupedev/arandu/v2/engine/providers/gemini"
	"github.com/urupedev/arandu/v2/engine/providers/llmiface"
	_ "github.com/urupedev/arandu/v2/engine/providers/openrouter"
	complianceext "github.com/urupedev/arandu/v2/extensions/compliance"
	"github.com/urupedev/arandu/v2/infra/db"
	"github.com/urupedev/arandu/v2/infra/health"
	"github.com/urupedev/arandu/v2/infra/middleware/ratelimit"
	middlewaresentry "github.com/urupedev/arandu/v2/infra/middleware/sentry"
	"github.com/urupedev/arandu/v2/infra/sse"
	"github.com/urupedev/arandu/v2/infra/tracing"
	"github.com/urupedev/arandu/v2/infra/worker"
)

var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "agentd",
		Short: "Arandu Agent Daemon",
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

	configPath := os.Getenv("ARANDU_AGENT_CONFIG")
	if configPath != "" {
		cfg, err = config.Load(configPath)
		if err != nil {
			slog.Default().Warn("failed to load config file, falling back to env", "path", configPath, "error", err)
			cfg, err = config.LoadFromEnv()
			if err != nil {
				return err
			}
		} else {
			jwtSecret := os.Getenv("ARANDU_JWT_SECRET")
			if jwtSecret == "" {
				return fmt.Errorf("ARANDU_JWT_SECRET environment variable is required")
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
		ServiceName: "agentd",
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
	var runStore runstore.Store
	var dbConn *sql.DB
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		var err error
		dbConn, err = db.Connect(dsn,
			db.WithPool(25, 5),
		)
		if err != nil {
			return fmt.Errorf("failed to connect database: %w", err)
		}
		defer db.Close(dbConn)

		pgSessionStore := &session.PostgresStore{DB: dbConn}
		if err := pgSessionStore.EnsureSchema(ctx); err != nil {
			return fmt.Errorf("failed to ensure session schema: %w", err)
		}
		sessionStore = pgSessionStore
		slog.Default().Info("session store: postgres")

		pgRunStore := runstore.NewPostgresStore(dbConn)
		if err := pgRunStore.EnsureSchema(ctx); err != nil {
			return fmt.Errorf("failed to ensure run schema: %w", err)
		}
		runStore = pgRunStore
		slog.Default().Info("run store: postgres")

		pg := &memoryproviders.PostgresProvider{DB: dbConn}
		if err := pg.EnsureSchema(ctx); err != nil {
			return fmt.Errorf("failed to ensure memory schema: %w", err)
		}
		memStore = pg
		slog.Default().Info("memory store: postgres")
	} else {
		sessionStore = session.NewMemoryStore()
		runStore = runstore.NewMemoryStore()
		memStore = memoryproviders.NewInMemoryProvider()
		slog.Default().Info("session store: in-memory (set DATABASE_URL for persistence)")
		slog.Default().Info("run store: in-memory (set DATABASE_URL for persistence)")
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

	sdkOpts := []arandu.Option{
		arandu.WithPort(port),
		arandu.WithSessionStore(sessionStore),
		arandu.WithMemoryStore(memStore),
		arandu.WithPromptEngine(promptEngine),
		arandu.WithPersonaResolver(personaResolver),
		arandu.WithMCPRegistry(mcpRegistry),
	}

	// Add providers to SDK
	for name, providerCfg := range cfg.Providers {
		sdkOpts = append(sdkOpts, arandu.WithProvider(name, arandu.ProviderConfig{
			Type:    providerCfg.Type,
			BaseURL: providerCfg.BaseURL,
			APIKey:  providerCfg.APIKey,
		}))
	}

	// Create SDK server (triggers wire on first use)
	aranduSrv := arandu.NewServer(sdkOpts...)

	// Extract wired components from SDK
	broker := aranduSrv.Broker()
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

	runService := runs.NewService(runStore, runs.WithLogger(slog.Default()))
	defer runService.Close()

	goalEngine := goal.NewEngine()
	usageAggregator, err := usage.NewAggregator(usage.NewMemoryStore())
	if err != nil {
		return fmt.Errorf("initialize usage aggregator: %w", err)
	}
	providerRegistry := provider.NewRegistry()
	slog.Default().Info("runtime api: /v1/runs /v1/goals /v1/usage /v1/providers")
	slog.Default().Info("provider registry initialized", "instances", len(providerRegistry.List()))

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
	if dbConn != nil {
		healthChecker = &health.DBChecker{DB: dbConn}
	}

	srv := server.New(server.Config{
		Port:        cfg.Port,
		JWTSecret:   cfg.JWTSecret,
		Broker:      broker,
		RateLimiter: limiter,
		CORSOrigins: cfg.CORSOrigins,
		Logger:      slog.Default(),
		Health:      healthChecker,
		RunService:  runService,
		GoalStore:   goalEngine,
		Usage:       usageAggregator,
		Providers:   providerRegistry,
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

	slog.Default().Info("agentd starting",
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
