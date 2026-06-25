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
	"fmt"
	"os"

	"github.com/aleconstancio/talos/extensions/packs/cli"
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
	switch os.Args[1] {
	case "-h", "--help", "help":
		fmt.Print(usage)
	case "validate":
		if err := runValidate(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "talos-pack: %v\n", err)
			os.Exit(1)
		}
	case "dump":
		if err := runDump(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "talos-pack: %v\n", err)
			os.Exit(1)
		}
	case "eval":
		if err := runEval(os.Args[2:]); err != nil {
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

func runValidate(args []string) error {
	dir, err := cli.RequireDir(args)
	if err != nil {
		return err
	}
	return cli.RunValidate(dir)
}

func runDump(args []string) error {
	dir, err := cli.RequireDir(args)
	if err != nil {
		return err
	}
	return cli.RunDump(dir)
}

func runEval(args []string) error {
	dir, err := cli.RequireDir(args)
	if err != nil {
		return err
	}
	return cli.RunEval(dir)
}

func runSchema() error {
	return cli.RunSchema()
}
