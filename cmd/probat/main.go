// Command probat provides the offline compliance demo, offline AuditBundle
// cryptographic verifier, MCP stdio server, and compliance pack tools.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
	"github.com/aleconstancio/probat/ledger"
	"github.com/aleconstancio/probat/mcp"
	"github.com/aleconstancio/probat/pack"
)

var version = "dev"

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Printf("probat %s\n", version)
		return
	}
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "demo":
		if err := runDemo(); err != nil {
			fmt.Fprintf(os.Stderr, "demo failed: %v\n", err)
			os.Exit(1)
		}
	case "verify":
		if err := runVerify(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "verify failed: %v\n", err)
			os.Exit(1)
		}
	case "mcp":
		if err := runMCP(); err != nil {
			fmt.Fprintf(os.Stderr, "mcp failed: %v\n", err)
			os.Exit(1)
		}
	case "pack":
		if len(os.Args) < 4 {
			usage()
			os.Exit(2)
		}
		runPack(os.Args[2], os.Args[3], os.Args[4:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: probat <demo | verify <bundle.json> [--pubkey <hex>] | mcp | pack <validate|dump> <dir> | version>")
}

func runVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	pubHex := fs.String("pubkey", "", "optional Ed25519 public key hex")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("bundle file path is required")
	}
	// #nosec G304 -- CLI user explicitly passes the audit bundle path
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	var bundle ledger.AuditBundle
	if err := json.Unmarshal(data, &bundle); err != nil {
		return err
	}
	var verifyErr error
	if *pubHex != "" {
		b, decErr := hex.DecodeString(*pubHex)
		if decErr != nil {
			return fmt.Errorf("decode pubkey: %w", decErr)
		}
		verifyErr = ledger.VerifyBundle(bundle, ed25519.PublicKey(b))
	} else {
		verifyErr = ledger.VerifyBundleWithEmbeddedKey(bundle)
	}
	if verifyErr != nil {
		return verifyErr
	}
	fmt.Printf("verified: work=%s entries=%d hash=%s\n", bundle.WorkID, len(bundle.Entries), bundle.BundleHash[:16])
	return nil
}

func runMCP() error {
	tenant := os.Getenv("PROBAT_TENANT_ID")
	if tenant == "" {
		tenant = "default"
	}
	scope := probat.Scope{
		TenantID: tenant,
		SpaceID:  os.Getenv("PROBAT_SPACE_ID"),
		ActorID:  os.Getenv("PROBAT_ACTOR_ID"),
	}

	if remoteURL := os.Getenv("PROBAT_URL"); remoteURL != "" {
		srv := mcp.NewRemoteServer(remoteURL, scope)
		return srv.ServeStdio(context.Background(), os.Stdin, os.Stdout)
	}

	var opts []engine.Option
	if packDir := os.Getenv("PROBAT_PACK_DIR"); packDir != "" {
		p, err := pack.LoadFromDir(context.Background(), packDir)
		if err != nil {
			return err
		}
		opts = append(opts, engine.WithGate(p.BuildGate()), engine.WithAnonymizer(p.BuildAnonymizer()))
	}

	eng, err := engine.New(opts...)
	if err != nil {
		return err
	}
	srv := mcp.NewServer(eng, scope)
	return srv.ServeStdio(context.Background(), os.Stdin, os.Stdout)
}

func runPack(sub, dir string, rest []string) {
	_ = flag.NewFlagSet("pack", flag.ContinueOnError).Parse(rest)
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
