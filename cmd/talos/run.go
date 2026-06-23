package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	talos "github.com/aleconstancio/talos/talos"
)

func runServer() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	var opts []talos.Option

	if port := os.Getenv("TALOS_PORT"); port != "" {
		var p int
		if _, err := fmt.Sscanf(port, "%d", &p); err == nil {
			opts = append(opts, talos.WithPort(p))
		}
	}

	if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
		opts = append(opts, talos.WithOpenRouter(key))
	}

	if key := os.Getenv("GEMINI_API_KEY"); key != "" {
		opts = append(opts, talos.WithGemini(key))
	}

	if model := os.Getenv("TALOS_MODEL"); model != "" {
		opts = append(opts, talos.WithModel(model))
	}

	if packPath := os.Getenv("TALOS_PACK"); packPath != "" {
		opts = append(opts, talos.WithPack(packPath))
	}

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		opts = append(opts, talos.WithDatabase(dbURL))
	}

	if os.Getenv("TALOS_DEBUG") == "true" {
		opts = append(opts, talos.WithDebug())
	}

	opts = append(opts, talos.WithDefaults())

	s := talos.NewServer(opts...)
	fmt.Println("Starting Talos agent daemon...")
	return s.Run(ctx)
}
