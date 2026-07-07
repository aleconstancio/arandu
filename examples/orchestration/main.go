package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/aleconstancio/talos/v2/engine/core/agent"
	"github.com/aleconstancio/talos/v2/engine/core/agent/orchestrate"
	"github.com/aleconstancio/talos/v2/talos"
)

func main() {
	// Multi-agent orchestration: runs multiple agents concurrently and merges results.
	// Each agent gets the same input; the merge strategy picks the final output.

	// Create individual agents (in practice each would have different system prompts/tools).
	analyzer := &agent.Agent{Logger: slog.Default().With("agent", "analyzer")}
	summarizer := &agent.Agent{Logger: slog.Default().With("agent", "summarizer")}

	// Swarm orchestrator runs all agents in parallel and merges via voting.
	swarm := orchestrate.NewSwarmOrchestrator(orchestrate.VotingMerge(), slog.Default())
	swarm.AddAgent("analyzer", analyzer)
	swarm.AddAgent("summarizer", summarizer)

	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithOrchestrator(swarm),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
