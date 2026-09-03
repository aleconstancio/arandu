package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/arandu/v2/arandu"
)

func main() {
	s := arandu.NewServer(
		arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		arandu.WithPack("./pack"),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
