// talos-pack is the Domain Pack CLI.
//
//	talos-pack validate <dir>   load a pack, report any errors
//	talos-pack dump <dir>       print a structured summary of the pack
//	talos-pack eval <dir>      run a pack's eval fixtures through the
//	                           static eval harness; prints a pass/fail
//	                           report and exits non-zero on any failure
//	talos-pack schema           print the pack.yaml JSON Schema
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aleconstancio/arandu/v2/extensions/packs/cli"
)

const usage = `talos-pack — Talos Domain Pack CLI

Usage:
  talos-pack validate <dir>   Load and validate a pack
  talos-pack dump <dir>       Print a structured summary
  talos-pack eval <dir>       Run a pack's eval fixtures (static harness)
  talos-pack schema           Print the pack.yaml JSON Schema
  talos-pack -h | --help      Show this help

Examples:
  talos-pack validate domains/discord-cognitive
  talos-pack eval    domains/customer-support
  talos-pack dump    domains/discord-cognitive
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "-h", "--help", "help":
		fmt.Print(usage)
	case "validate":
		if err := runValidate(ctx, os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "talos-pack: %v\n", err)
			os.Exit(1)
		}
	case "dump":
		if err := runDump(ctx, os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "talos-pack: %v\n", err)
			os.Exit(1)
		}
	case "eval":
		if err := runEval(ctx, os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "talos-pack: %v\n", err)
			os.Exit(1)
		}
	case "schema":
		if err := runSchema(); err != nil {
			fmt.Fprintf(os.Stderr, "talos-pack: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "talos-pack: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}

func runValidate(ctx context.Context, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing pack directory argument")
	}
	return cli.RunValidate(ctx, args[0])
}

func runDump(ctx context.Context, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing pack directory argument")
	}
	return cli.RunDump(ctx, args[0])
}

func runEval(ctx context.Context, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing pack directory argument")
	}
	return cli.RunEval(ctx, args[0])
}

func runSchema() error {
	return cli.RunSchema()
}
