// Package boundary enforces Arandu's import boundary as a test.
//
// It parses import declarations across the tree with go/parser, so it needs no
// network, no build and no new dependency. Test files are included: a test that
// imports a product package couples the engine to that product just the same.
//
// The test lives in its own root-level package rather than in engine/ because
// it governs four surfaces at once: engine/, domain/, the arandu/ façade and
// extensions/legal. A test under engine/ would understate that scope and would
// imply an engine package that does not exist.
package boundary

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/urupedev/arandu/v2"

// productImportPrefixes are the module paths owned by Arandu's consumers.
// Verified against their go.mod files on 2026-11-11:
//
//	vico:      vico-backend            (not github.com/urupedev/vico)
//	jatai:     github.com/urupedev/jatai
//	faro:      github.com/aleconstancio/faro/api
//	sauva:     no go.mod yet; declared path assumed
//	ibis:      no go.mod yet; declared path assumed
//	hub-urupe: SvelteKit, no Go module; declared path retained for a future Go service
//
// The declared github.com/urupedev/{vico,faro} paths are kept as aliases so a
// module rename cannot silently reopen the boundary.
var productImportPrefixes = []string{
	"vico-backend",
	"github.com/urupedev/vico",
	"github.com/urupedev/jatai",
	"github.com/aleconstancio/faro",
	"github.com/urupedev/faro",
	"github.com/urupedev/sauva",
	"github.com/urupedev/ibis",
	"github.com/urupedev/hub-urupe",
}

// scopes that must be present for the test to be meaningful. A boundary test
// that silently scans nothing is worse than no boundary test.
var requiredScopes = []string{"engine", "domain", "behavior", "infra", "arandu", "extensions/legal"}

func TestImportBoundary(t *testing.T) {
	root := repoRoot(t)
	scanned := make(map[string]int)
	var files int
	var violations []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == root {
				return nil
			}
			// testdata is not compiled by the go tool and may hold
			// deliberately broken fixtures; vendor is third-party code.
			if name := d.Name(); strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		dir := "."
		if i := strings.LastIndex(rel, "/"); i >= 0 {
			dir = rel[:i]
		}
		for _, scope := range requiredScopes {
			if isUnder(dir, scope) {
				scanned[scope]++
			}
		}

		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse %s: %w", rel, err)
		}
		files++
		for _, spec := range f.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return fmt.Errorf("parse %s: unquote import %s: %w", rel, spec.Path.Value, err)
			}
			violations = append(violations, check(rel, dir, imp)...)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan repository: %v", err)
	}

	for _, scope := range requiredScopes {
		if scanned[scope] == 0 {
			t.Errorf("scanned no Go files under %s/; the boundary test is not covering the tree", scope)
		}
	}

	if len(violations) > 0 {
		sort.Strings(violations)
		t.Fatalf("import boundary violated (%d):\n\n%s\n\nSee docs/adr/0002-engine-boundary-and-facade.md.",
			len(violations), strings.Join(violations, "\n"))
	}

	t.Logf("import boundary holds across %d Go files", files)
}

// check returns one violation message per broken rule for a single import.
func check(file, dir, imp string) []string {
	var out []string

	// 1. The engine and its supporting layers never name a product.
	if isUnder(dir, "engine") || isUnder(dir, "domain") || isUnder(dir, "behavior") || isUnder(dir, "infra") {
		if prefix, ok := productPrefix(imp); ok {
			out = append(out, fmt.Sprintf(
				"%s: imports product package %q (prefix %q); engine/, domain/, behavior/ and infra/ must not depend on a product",
				file, imp, prefix))
		}
	}

	// 2. The façade is the contract; it may not expose or consume the deep
	// product-specific extensions or a product package.
	if isUnder(dir, "arandu") {
		if isUnder(imp, modulePath+"/extensions/legal") {
			out = append(out, fmt.Sprintf(
				"%s: imports %q; the arandu/ façade must not import extensions/legal", file, imp))
		}
		if isUnder(imp, modulePath+"/extensions/video") {
			out = append(out, fmt.Sprintf(
				"%s: imports %q; the arandu/ façade must not import extensions/video", file, imp))
		}
		if prefix, ok := productPrefix(imp); ok {
			out = append(out, fmt.Sprintf(
				"%s: imports product package %q (prefix %q); the arandu/ façade must not import a product",
				file, imp, prefix))
		}
	}

	// 3. domain/ is pure: standard library and its own subpackages only.
	if isUnder(dir, "domain") && !isStdlib(imp) && !isUnder(imp, modulePath+"/domain") {
		out = append(out, fmt.Sprintf(
			"%s: imports %q; domain/ must import only the standard library and domain/", file, imp))
	}

	// 4. Legal-domain code stays inside extensions/legal. This is the
	// assertion that keeps the ADR's eviction from leaking back into the
	// engine.
	if !isUnder(dir, "extensions/legal") && isUnder(imp, modulePath+"/extensions/legal") {
		out = append(out, fmt.Sprintf(
			"%s: imports %q; extensions/legal is product-specific and must not leak outside that package",
			file, imp))
	}

	return out
}

func productPrefix(importPath string) (string, bool) {
	for _, prefix := range productImportPrefixes {
		if isUnder(importPath, prefix) {
			return prefix, true
		}
	}
	return "", false
}

// isUnder reports whether path is base itself or lives below it.
func isUnder(path, base string) bool {
	return path == base || strings.HasPrefix(path, base+"/")
}

// isStdlib uses the go tool's rule: a standard-library import path has no dot
// in its first element.
func isStdlib(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("go.mod not found above %s", dir)
		}
		dir = parent
	}
}
