// Command probatd runs the reference Probat Runtime API HTTP/SSE daemon.
package main

import (
	"context"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
	"github.com/aleconstancio/probat/engine/enginepg"
	"github.com/aleconstancio/probat/guard"
	"github.com/aleconstancio/probat/httpapi"
	"github.com/aleconstancio/probat/ledger"
	"github.com/aleconstancio/probat/ledger/ledgerpg"
	"github.com/aleconstancio/probat/memory"
	"github.com/aleconstancio/probat/memory/memorypg"
	"github.com/aleconstancio/probat/pack"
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

	var opts []engine.Option
	var runStore run.Store = run.NewMemoryStore()
	memStore := memory.NewInMemoryStore()
	var epStore memory.EpistemicStore = memStore
	var digest memory.DigestSink = memStore

	if hexKey := os.Getenv("PROBAT_SIGNING_KEY_HEX"); hexKey != "" {
		signer, err := ledger.LoadEd25519SignerFromHex(hexKey)
		if err != nil {
			return err
		}
		opts = append(opts, engine.WithSigner(signer))
	}

	if packDir := os.Getenv("PROBAT_PACK_DIR"); packDir != "" {
		p, err := pack.LoadFromDir(context.Background(), packDir)
		if err != nil {
			return fmt.Errorf("load pack %q: %w", packDir, err)
		}
		opts = append(opts,
			engine.WithGate(p.BuildGate()),
			engine.WithAnonymizer(p.BuildAnonymizer()),
		)
		logger.Info("probatd loaded compliance pack", "id", p.Manifest.ID, "version", p.Manifest.Version, "domain", p.Manifest.Domain)
	}

	var vaultOpts []guard.KeyringOption
	if masterHex := os.Getenv("PROBAT_VAULT_MASTER_KEY_HEX"); masterHex != "" {
		kek, err := hex.DecodeString(masterHex)
		if err != nil || len(kek) != 32 {
			return fmt.Errorf("%w: PROBAT_VAULT_MASTER_KEY_HEX must be 64 hex chars (32 bytes)", probat.ErrValidation)
		}
		vaultOpts = append(vaultOpts, guard.WithMasterKey(kek))
	}

	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		if os.Getenv("PROBAT_SIGNING_KEY_HEX") == "" {
			return fmt.Errorf("%w: PROBAT_SIGNING_KEY_HEX is required when DATABASE_URL is set", probat.ErrValidation)
		}
		signer, err := ledger.LoadEd25519SignerFromHex(os.Getenv("PROBAT_SIGNING_KEY_HEX"))
		if err != nil {
			return err
		}
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			return err
		}
		defer func() { _ = db.Close() }()

		pgEng := enginepg.NewPostgresStore(db)
		if err := pgEng.EnsureSchema(context.Background()); err != nil {
			return err
		}
		pgLedger := ledgerpg.NewPostgresStore(db, signer)
		vaultOpts = append(vaultOpts, guard.WithSubjectKeyStore(pgEng))
		opts = append(opts,
			engine.WithSigner(signer),
			engine.WithStore(pgEng),
			engine.WithLedger(pgLedger),
			engine.WithVault(guard.NewKeyringVault(vaultOpts...)),
		)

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
	} else if len(vaultOpts) > 0 {
		opts = append(opts, engine.WithVault(guard.NewKeyringVault(vaultOpts...)))
	}

	eng, err := engine.New(opts...)
	if err != nil {
		return err
	}

	srv := httpapi.NewServer(httpapi.ServerConfig{
		ScopeResolver: func(r *http.Request) (probat.Scope, error) {
			tid := r.Header.Get("X-Tenant-ID")
			if tid == "" {
				return probat.Scope{}, probat.ErrValidation
			}
			return probat.Scope{
				TenantID:    tid,
				SpaceID:     r.Header.Get("X-Space-ID"),
				ActorID:     r.Header.Get("X-Actor-ID"),
				DelegatedBy: r.Header.Get("X-Delegated-By"),
				MandateID:   r.Header.Get("X-Mandate-ID"),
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
