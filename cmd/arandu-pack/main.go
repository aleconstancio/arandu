// arandu-pack is the Domain Pack CLI.
//
//	arandu-pack validate <dir>   load a pack, report any errors
//	arandu-pack dump <dir>       print a structured summary of the pack
//	arandu-pack eval <dir>      run a pack's eval fixtures through the
//	                           static eval harness; prints a pass/fail
//	                           report and exits non-zero on any failure
//	arandu-pack schema           print the pack.yaml JSON Schema
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urupedev/arandu/v2/extensions/packs/cli"
)

const usage = `arandu-pack — Arandu Domain Pack CLI

Usage:
  arandu-pack validate <dir>   Load and validate a pack
  arandu-pack dump <dir>       Print a structured summary
  arandu-pack eval <dir>       Run a pack's eval fixtures (static harness)
  arandu-pack schema           Print the pack.yaml JSON Schema
  arandu-pack -h | --help      Show this help

Examples:
  arandu-pack validate domains/discord-cognitive
  arandu-pack eval    domains/customer-support
  arandu-pack dump    domains/discord-cognitive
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
			fmt.Fprintf(os.Stderr, "arandu-pack: %v\n", err)
			os.Exit(1)
		}
	case "dump":
		if err := runDump(ctx, os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "arandu-pack: %v\n", err)
			os.Exit(1)
		}
	case "eval":
		if err := runEval(ctx, os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "arandu-pack: %v\n", err)
			os.Exit(1)
		}
	case "schema":
		if err := runSchema(); err != nil {
			fmt.Fprintf(os.Stderr, "arandu-pack: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "arandu-pack: unknown command %q\n\n%s", os.Args[1], usage)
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
