// Command arandud runs the reference Arandu Runtime API HTTP/SSE daemon.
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

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/httpapi"
	"github.com/aleconstancio/arandu/memory"
	"github.com/aleconstancio/arandu/memory/memorypg"
	"github.com/aleconstancio/arandu/run"
	"github.com/aleconstancio/arandu/run/runpg"
)

// Version metadata injected by GoReleaser ldflags.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Info("arandud", "version", Version, "commit", Commit, "date", Date)
		return
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := runDaemon(logger); err != nil {
		logger.Error("arandud failed", "error", err)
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
		ScopeResolver: func(r *http.Request) (arandu.Scope, error) {
			tid := r.Header.Get("X-Tenant-ID")
			if tid == "" {
				return arandu.Scope{}, arandu.ErrValidation
			}
			return arandu.Scope{
				TenantID: tid,
				SpaceID:  r.Header.Get("X-Space-ID"),
				ActorID:  r.Header.Get("X-Actor-ID"),
			}, nil
		},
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
		logger.Info("arandud listening", "addr", addr)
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
