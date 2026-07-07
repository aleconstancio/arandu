package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/talos/v2/talos"
)

func main() {
	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithPack("./pack"),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
