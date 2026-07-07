package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/talos/v2/behavior/persona"
	"github.com/aleconstancio/talos/v2/talos"
)

func main() {
	// Persona agent: applies identity overlays and style guidelines to responses.
	// The resolver selects the appropriate persona based on channel, intent, and mode.
	// Pass nil for repo to use built-in defaults; provide a real PersonaRepository
	// for production use with custom identities and overlays.
	resolver := persona.NewResolver(nil)

	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithPersonaResolver(resolver),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
