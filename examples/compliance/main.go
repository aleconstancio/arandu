package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/arandu/v2/arandu"
)

func main() {
	// Compliance agent: automatically anonymizes PII (emails, CPFs, phones, names)
	// before sending to the LLM and after receiving responses.
	// Supported profiles: "lgpd" (Brazilian LGPD), "vico" (extended patterns).
	s := arandu.NewServer(
		arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		arandu.WithCompliance("lgpd"),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
