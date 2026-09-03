package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/arandu/v2/behavior/persona"
	"github.com/aleconstancio/arandu/v2/arandu"
)

func main() {
	// Persona agent: applies identity overlays and style guidelines to responses.
	// The resolver selects the appropriate persona based on channel, intent, and mode.
	// Pass nil for repo to use built-in defaults; provide a real PersonaRepository
	// for production use with custom identities and overlays.
	resolver := persona.NewResolver(nil)

	s := arandu.NewServer(
		arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		arandu.WithPersonaResolver(resolver),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
