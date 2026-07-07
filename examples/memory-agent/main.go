package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/talos/v2/talos"
)

func main() {
	// Memory agent: learns from conversations and persists context across sessions.
	// Requires a PostgreSQL database for session and memory storage.
	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithLearning(),
		talos.WithDatabase(os.Getenv("TALOS_DATABASE_URL")),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
