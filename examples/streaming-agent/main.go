package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aleconstancio/talos/talos"
)

func main() {
	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithDefaults(),
	)

	events, err := s.Stream(context.Background(), "", "What is the capital of France?")
	if err != nil {
		log.Fatal(err)
	}

	for event := range events {
		switch event.Type {
		case "chunk":
			fmt.Print(event.Content)
		case "done":
			fmt.Println("\n--- Stream complete ---")
		case "error":
			log.Fatalf("stream error: %s", event.Content)
		}
	}
}
