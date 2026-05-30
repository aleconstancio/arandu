package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aleconstancio/thoth/go-libs/db"
	"github.com/aleconstancio/thoth/go-libs/util/sse"

	"{{PROJECT_NAME}}/backend/internal/handler"
	"{{PROJECT_NAME}}/backend/internal/service"
)

func main() {
	cfg := config.Load()

	database, err := connectDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection: %v", err)
	}
	defer database.Close()

	if err := db.MigrateFromFS(database, migrations.FS, "."); err != nil {
		log.Fatalf("database migrations: %v", err)
	}

	broker := sse.NewSSEBroker(
		sse.WithHistoryLimit(500),
		sse.WithHeartbeat(25*time.Second),
	)

	mux := handler.NewRouter(handler.Config{
		JWTSecret: []byte(cfg.JWTSecret),
		DB:        database,
		Broker:    broker,
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig

		log.Println("shutting down...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()

	log.Printf("listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}
