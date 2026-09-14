package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	arandu "github.com/urupedev/arandu/v2/arandu"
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

	var opts []arandu.Option

	if port := os.Getenv("ARANDU_PORT"); port != "" {
		var p int
		if _, err := fmt.Sscanf(port, "%d", &p); err == nil {
			opts = append(opts, arandu.WithPort(p))
		}
	}

	if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
		opts = append(opts, arandu.WithOpenRouter(key))
	}

	if key := os.Getenv("GEMINI_API_KEY"); key != "" {
		opts = append(opts, arandu.WithGemini(key))
	}

	if model := os.Getenv("ARANDU_MODEL"); model != "" {
		opts = append(opts, arandu.WithModel(model))
	}

	if packPath := os.Getenv("ARANDU_PACK"); packPath != "" {
		opts = append(opts, arandu.WithPack(packPath))
	}

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		opts = append(opts, arandu.WithDatabase(dbURL))
	}

	if os.Getenv("ARANDU_DEBUG") == "true" {
		opts = append(opts, arandu.WithDebug())
	}

	s := arandu.NewServer(opts...)
	fmt.Println("Starting Arandu agent daemon...")
	return s.Run(ctx)
}
