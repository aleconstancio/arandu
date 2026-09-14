package main

import (
	"context"
	"log"
	"os"

	"github.com/urupedev/arandu/v2/arandu"
)

func main() {
	// Memory agent: learns from conversations and persists context across sessions.
	// Requires a PostgreSQL database for session and memory storage.
	s := arandu.NewServer(
		arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		arandu.WithLearning(),
		arandu.WithDatabase(os.Getenv("ARANDU_DATABASE_URL")),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
