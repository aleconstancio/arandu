package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/talos/v2/talos"
)

func main() {
	// Compliance agent: automatically anonymizes PII (emails, CPFs, phones, names)
	// before sending to the LLM and after receiving responses.
	// Supported profiles: "lgpd" (Brazilian LGPD), "vico" (extended patterns).
	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithCompliance("lgpd"),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
