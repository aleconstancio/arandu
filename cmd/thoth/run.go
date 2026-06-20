package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	thoth "github.com/aleconstancio/thoth/thoth"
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

	var opts []thoth.Option

	if port := os.Getenv("THOTH_PORT"); port != "" {
		var p int
		if _, err := fmt.Sscanf(port, "%d", &p); err == nil {
			opts = append(opts, thoth.WithPort(p))
		}
	}

	if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
		opts = append(opts, thoth.WithOpenRouter(key))
	}

	if key := os.Getenv("GEMINI_API_KEY"); key != "" {
		opts = append(opts, thoth.WithGemini(key))
	}

	if model := os.Getenv("THOTH_MODEL"); model != "" {
		opts = append(opts, thoth.WithModel(model))
	}

	if packPath := os.Getenv("THOTH_PACK"); packPath != "" {
		opts = append(opts, thoth.WithPack(packPath))
	}

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		opts = append(opts, thoth.WithDatabase(dbURL))
	}

	if os.Getenv("THOTH_DEBUG") == "true" {
		opts = append(opts, thoth.WithDebug())
	}

	opts = append(opts, thoth.WithDefaults())

	s := thoth.NewServer(opts...)
	fmt.Println("Starting Thoth agent daemon...")
	return s.Run(ctx)
}
