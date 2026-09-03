package pack

import (
	"errors"
	"testing"

	apperrors "github.com/aleconstancio/arandu/v2/engine/core/errors"
)

func TestError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *apperrors.Error
		want string
	}{
		{
			name: "all fields",
			err:  apperrors.E("LoadFromDir", "/tmp/missing/pack.yaml: read pack.yaml", errors.New("not found")),
			want: "LoadFromDir: /tmp/missing/pack.yaml: read pack.yaml: not found",
		},
		{
			name: "no path",
			err:  apperrors.E("validateManifest", "id is required", nil),
			want: "validateManifest: id is required",
		},
		{
			name: "path and no err",
			err:  apperrors.E("LoadFromDir", "/x/y: broken", nil),
			want: "LoadFromDir: /x/y: broken",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestError_Unwrap(t *testing.T) {
	inner := errors.New("inner")
	e := apperrors.E("x", "y", inner)
	if !errors.Is(e, inner) {
		t.Error("expected errors.Is to find inner error")
	}
}

func TestLoadTool_BuiltIn(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "tool.yaml", `
name: ping
description: pings
type: built-in
builtin:
  handler: mypkg.PingHandler
`)
	tl, err := loadTool(dir + "/tool.yaml")
	if err != nil {
		t.Fatalf("loadTool: %v", err)
	}
	if tl.Name != "ping" || tl.Type != "built-in" {
		t.Errorf("unexpected: %+v", tl)
	}
	if tl.BuiltIn == nil || tl.BuiltIn.Handler != "mypkg.PingHandler" {
		t.Errorf("BuiltIn = %+v", tl.BuiltIn)
	}
}

func TestLoadTool_MCP(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "tool.yaml", `
name: read_file
description: reads a file
type: mcp
mcp:
  server: filesystem
  method: read_file
  params:
    path: "${input.path}"
`)
	tl, err := loadTool(dir + "/tool.yaml")
	if err != nil {
		t.Fatalf("loadTool: %v", err)
	}
	if tl.MCP == nil || tl.MCP.Server != "filesystem" {
		t.Errorf("MCP = %+v", tl.MCP)
	}
}

func TestLoadTool_UnknownType(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "tool.yaml", `
name: x
description: x
type: something-else
`)
	_, err := loadTool(dir + "/tool.yaml")
	if err == nil {
		t.Fatal("expected error for unknown type")
	}
}

func TestLoadTool_BuiltInMissingHandler(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "tool.yaml", `
name: x
description: x
type: built-in
`)
	_, err := loadTool(dir + "/tool.yaml")
	if err == nil {
		t.Fatal("expected error for missing handler")
	}
}

func TestLoadTool_MCPMissingServer(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "tool.yaml", `
name: x
description: x
type: mcp
`)
	_, err := loadTool(dir + "/tool.yaml")
	if err == nil {
		t.Fatal("expected error for missing MCP server")
	}
}

func TestPack_DefaultPersonaAndBlueprint(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", `
id: t
version: 0.1.0
domain: t
description: t
maintainer: t
personas:
  - file: a.yaml
    default: true
  - file: b.yaml
blueprints:
  - file: bp1.yaml
    default: true
  - file: bp2.yaml
`)
	writeFile(t, root, "a.yaml", validPersona)
	writeFile(t, root, "b.yaml", `
id: other
name: Other
display_name: Other
description: other
identity_prompt: other
`)
	writeFile(t, root, "bp1.yaml", validBlueprint)
	writeFile(t, root, "bp2.yaml", `
name: alt
preamble:
  role: assistant
layers:
  - name: x
    priority: 1
    max_tokens: 100
    min_tokens: 10
    usage: system
    is_knowledge: false
renderer: simple
`)
	p, err := LoadFromDir(t.Context(), root)
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}

	dp := p.DefaultPersona()
	if dp == nil || dp.CoreIdentityProfile.ID != "agent" {
		t.Errorf("DefaultPersona = %+v, want id=agent", dp)
	}
	dbp := p.DefaultBlueprint()
	if dbp == nil || dbp.Name != "default" {
		t.Errorf("DefaultBlueprint = %+v, want name=default", dbp)
	}
}
