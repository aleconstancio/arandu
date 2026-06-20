package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/thoth/thoth"
)

func main() {
	s := thoth.NewServer(
		thoth.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		thoth.WithPack("./pack"),
		thoth.WithDefaults(),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
