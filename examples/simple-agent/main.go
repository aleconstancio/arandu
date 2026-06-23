package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/talos/talos"
)

func main() {
	// For multi-agent orchestration:
	// import "github.com/aleconstancio/talos/engine/core/agent/orchestrate"
	// swarm := orchestrate.NewSwarmOrchestrator(orchestrate.VotingMerge(), slog.Default())
	// swarm.AddAgent("agent1", agent1)
	// s := talos.NewServer(talos.WithOrchestrator(swarm), ...)

	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithDefaults(),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
