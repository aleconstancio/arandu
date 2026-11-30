// Command probatd runs the reference Probat Runtime API HTTP/SSE daemon.
package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
	"github.com/aleconstancio/probat/httpapi"
	"github.com/aleconstancio/probat/memory"
	"github.com/aleconstancio/probat/memory/memorypg"
	"github.com/aleconstancio/probat/run"
	"github.com/aleconstancio/probat/run/runpg"
)

// Version metadata injected by GoReleaser ldflags.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Info("probatd", "version", Version, "commit", Commit, "date", Date)
		return
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := runDaemon(logger); err != nil {
		logger.Error("probatd failed", "error", err)
		os.Exit(1)
	}
}

func runDaemon(logger *slog.Logger) error {
	addr := os.Getenv("PORT")
	if addr == "" {
		addr = ":8080"
	} else if addr[0] != ':' {
		addr = ":" + addr
	}

	eng, err := engine.New()
	if err != nil {
		return err
	}

	var runStore run.Store = run.NewMemoryStore()
	memStore := memory.NewInMemoryStore()
	var epStore memory.EpistemicStore = memStore
	var digest memory.DigestSink = memStore

	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			return err
		}
		defer func() { _ = db.Close() }()
		pgRuns := runpg.NewPostgresStore(db)
		if err := pgRuns.Migrate(context.Background()); err != nil {
			return err
		}
		runStore = pgRuns
		pgMem := memorypg.NewPostgresStore(db)
		if err := pgMem.EnsureSchema(context.Background()); err != nil {
			return err
		}
		epStore = pgMem
		digest = pgMem
	}

	srv := httpapi.NewServer(httpapi.ServerConfig{
		ScopeResolver: func(r *http.Request) (probat.Scope, error) {
			tid := r.Header.Get("X-Tenant-ID")
			if tid == "" {
				return probat.Scope{}, probat.ErrValidation
			}
			return probat.Scope{
				TenantID: tid,
				SpaceID:  r.Header.Get("X-Space-ID"),
				ActorID:  r.Header.Get("X-Actor-ID"),
			}, nil
		},
		Engine: eng,
		Runs:   runStore,
		Memory: epStore,
		Digest: digest,
	})

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("probatd listening", "addr", addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh:
		return err
	case <-stop:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return httpSrv.Shutdown(ctx)
}
