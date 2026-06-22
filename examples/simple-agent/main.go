package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/thoth/thoth"
)

func main() {
	// For multi-agent orchestration:
	// import "github.com/aleconstancio/thoth/core/agent/orchestrate"
	// swarm := orchestrate.NewSwarmOrchestrator(orchestrate.VotingMerge(), slog.Default())
	// swarm.AddAgent("agent1", agent1)
	// s := thoth.NewServer(thoth.WithOrchestrator(swarm), ...)

	s := thoth.NewServer(
		thoth.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		thoth.WithDefaults(),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
