package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "arandu",
	Short: "Arandu — Agentic Framework CLI",
	Long:  `Arandu is a Go-based agentic framework for building production-ready LLM agents.`,
}

func init() {
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(packCmd)
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("arandu %s\n", version)
	},
}

// --- new command ---

var newCmd = &cobra.Command{
	Use:   "new <project-name>",
	Short: "Scaffold a new agent project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runNew(args[0])
	},
}

// --- run command ---

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start the agent daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runServer()
	},
}

// --- pack command ---

var packCmd = &cobra.Command{
	Use:   "pack",
	Short: "Domain Pack operations",
}

func init() {
	packCmd.AddCommand(packValidateCmd)
	packCmd.AddCommand(packDumpCmd)
	packCmd.AddCommand(packEvalCmd)
	packCmd.AddCommand(packSchemaCmd)
}

var packValidateCmd = &cobra.Command{
	Use:   "validate <dir>",
	Short: "Load and validate a pack",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runValidate(cmd.Context(), args[0])
	},
}

var packDumpCmd = &cobra.Command{
	Use:   "dump <dir>",
	Short: "Print a structured summary",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runDump(cmd.Context(), args[0])
	},
}

var packEvalCmd = &cobra.Command{
	Use:   "eval <dir>",
	Short: "Run a pack's eval fixtures",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runEval(cmd.Context(), args[0])
	},
}

var packSchemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Print the pack.yaml JSON Schema",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSchema()
	},
}
