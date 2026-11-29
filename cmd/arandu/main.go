// Command arandu provides the offline compliance demo, Domain Pack validation/inspection, and version utilities.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/aleconstancio/arandu/pack"
)

var version = "dev"

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Printf("arandu %s\n", version)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "demo" {
		if err := runDemo(); err != nil {
			fmt.Fprintf(os.Stderr, "demo failed: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: arandu <demo | pack <validate|dump> <dir> | version>")
		os.Exit(2)
	}
	if os.Args[1] != "pack" || len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: arandu <demo | pack <validate|dump> <dir> | version>")
		os.Exit(2)
	}

	sub := os.Args[2]
	dir := os.Args[3]
	_ = flag.CommandLine.Parse(os.Args[4:])

	p, err := pack.LoadFromDir(context.Background(), dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load pack: %v\n", err)
		os.Exit(1)
	}

	switch sub {
	case "validate":
		if err := p.Validate(); err != nil {
			fmt.Fprintf(os.Stderr, "validate pack: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("pack %s (%s): valid\n", p.Manifest.ID, p.Manifest.Version)
	case "dump":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(p.Manifest); err != nil {
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n", sub)
		os.Exit(2)
	}
}
