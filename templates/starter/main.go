package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/talos/talos"
)

func main() {
	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithPack("./pack"),
		talos.WithDefaults(),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
