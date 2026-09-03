package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/arandu/v2/arandu"
)

func main() {
	// For multi-agent orchestration:
	// import "github.com/aleconstancio/arandu/v2/engine/core/agent/orchestrate"
	// swarm := orchestrate.NewSwarmOrchestrator(orchestrate.VotingMerge(), slog.Default())
	// swarm.AddAgent("agent1", agent1)
	// s := arandu.NewServer(arandu.WithOrchestrator(swarm), ...)

	s := arandu.NewServer(
		arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
