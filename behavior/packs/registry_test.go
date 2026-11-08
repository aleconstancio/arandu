package packs

import (
	"errors"
	"slices"
	"testing"
)

func mustVersion(t *testing.T, s string) Version {
	t.Helper()
	v, err := ParseVersion(s)
	if err != nil {
		t.Fatalf("ParseVersion(%q): %v", s, err)
	}
	return v
}

func promptAt(t *testing.T, id, version, content string) Prompt {
	t.Helper()
	return Prompt{ID: id, Version: mustVersion(t, version), Content: content}
}

func mustRegister(t *testing.T, r *Registry, p *Pack) {
	t.Helper()
	if err := r.RegisterPack(p); err != nil {
		t.Fatalf("RegisterPack(%s@%s): %v", p.ID, p.Version, err)
	}
}

func TestRegistryPrecedence(t *testing.T) {
	reg := NewRegistry()
	const promptID = "agent.system"

	for _, scoped := range []struct {
		scope Scope
		owner string
		text  string
	}{
		{ScopeBuiltin, "", "builtin"},
		{ScopeGlobal, "", "global"},
		{ScopeTenant, "tenant-a", "tenant"},
		{ScopeWorkspace, "workspace-a", "workspace"},
	} {
		mustRegister(t, reg, &Pack{
			ID:      "example",
			Version: mustVersion(t, "1.0.0"),
			Scope:   scoped.scope,
			Owner:   scoped.owner,
			Prompts: []Prompt{promptAt(t, promptID, "1.0.0", scoped.text)},
		})
	}

	tests := []struct {
		name      string
		opts      []ResolveOption
		want      string
		wantScope Scope
	}{
		{
			name:      "workspace wins",
			opts:      []ResolveOption{WithTenant("tenant-a"), WithWorkspace("workspace-a")},
			want:      "workspace",
			wantScope: ScopeWorkspace,
		},
		{
			name:      "tenant fallback",
			opts:      []ResolveOption{WithTenant("tenant-a")},
			want:      "tenant",
			wantScope: ScopeTenant,
		},
		{
			name:      "global fallback",
			want:      "global",
			wantScope: ScopeGlobal,
		},
		{
			name:      "unknown tenant falls back to global",
			opts:      []ResolveOption{WithTenant("tenant-z")},
			want:      "global",
			wantScope: ScopeGlobal,
		},
		{
			name:      "workspace without tenant",
			opts:      []ResolveOption{WithWorkspace("workspace-a")},
			want:      "workspace",
			wantScope: ScopeWorkspace,
		},
		{
			name:      "unknown workspace falls back to tenant",
			opts:      []ResolveOption{WithTenant("tenant-a"), WithWorkspace("workspace-z")},
			want:      "tenant",
			wantScope: ScopeTenant,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := reg.Resolve(promptID, tt.opts...)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if got.Prompt.Content != tt.want {
				t.Errorf("content = %q, want %q", got.Prompt.Content, tt.want)
			}
			if got.Scope != tt.wantScope {
				t.Errorf("scope = %q, want %q", got.Scope, tt.wantScope)
			}
			if got.Overridden {
				t.Error("resolution unexpectedly marked as overridden")
			}
		})
	}
}

func TestRegistryBuiltinFallback(t *testing.T) {
	reg := NewRegistry()
	const promptID = "agent.system"
	mustRegister(t, reg, &Pack{
		ID:      "builtin",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeBuiltin,
		Prompts: []Prompt{promptAt(t, promptID, "1.0.0", "builtin")},
	})

	for _, opts := range [][]ResolveOption{nil, {WithTenant("tenant-a")}} {
		got, err := reg.Resolve(promptID, opts...)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if got.Scope != ScopeBuiltin {
			t.Errorf("scope = %q, want %q", got.Scope, ScopeBuiltin)
		}
		if got.Prompt.Content != "builtin" {
			t.Errorf("content = %q, want builtin", got.Prompt.Content)
		}
	}
}

func TestRegistryOverrideAndReset(t *testing.T) {
	reg := NewRegistry()
	const promptID = "support.greeting"

	mustRegister(t, reg, &Pack{
		ID:      "builtin",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeBuiltin,
		Prompts: []Prompt{promptAt(t, promptID, "1.0.0", "builtin")},
	})
	mustRegister(t, reg, &Pack{
		ID:      "tenant",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeTenant,
		Owner:   "tenant-a",
		Prompts: []Prompt{promptAt(t, promptID, "1.0.0", "tenant-pack")},
	})

	err := reg.SetOverride(&Override{
		PromptID: promptID,
		Version:  mustVersion(t, "1.1.0"),
		Scope:    ScopeTenant,
		Owner:    "tenant-a",
		Content:  "tenant-override {{customer}}",
	})
	if err != nil {
		t.Fatalf("SetOverride: %v", err)
	}

	got, err := reg.Resolve(promptID, WithTenant("tenant-a"))
	if err != nil {
		t.Fatalf("Resolve with override: %v", err)
	}
	if !got.Overridden {
		t.Error("resolution not marked as overridden")
	}
	if got.Prompt.Content != "tenant-override {{customer}}" {
		t.Errorf("content = %q, want override", got.Prompt.Content)
	}
	if got.Prompt.Version != mustVersion(t, "1.1.0") {
		t.Errorf("version = %q, want 1.1.0", got.Prompt.Version)
	}

	got, err = reg.Resolve(promptID, WithTenant("tenant-b"))
	if err != nil {
		t.Fatalf("Resolve for other tenant: %v", err)
	}
	if got.Overridden || got.Prompt.Content != "builtin" {
		t.Errorf("other tenant got %q (overridden=%v), want builtin", got.Prompt.Content, got.Overridden)
	}

	if !reg.ResetOverride(ScopeTenant, "tenant-a", promptID) {
		t.Fatal("ResetOverride reported no removal")
	}
	got, err = reg.Resolve(promptID, WithTenant("tenant-a"))
	if err != nil {
		t.Fatalf("Resolve after reset: %v", err)
	}
	if got.Overridden || got.Prompt.Content != "tenant-pack" {
		t.Errorf("after reset got %q (overridden=%v), want tenant-pack", got.Prompt.Content, got.Overridden)
	}
	if reg.ResetOverride(ScopeTenant, "tenant-a", promptID) {
		t.Error("second ResetOverride removed an override")
	}
	if reg.ResetOverride(ScopeGlobal, "", promptID) {
		t.Error("ResetOverride removed a nonexistent global override")
	}
}

func TestRegistryOverridePrecedence(t *testing.T) {
	reg := NewRegistry()
	const promptID = "agent.system"
	mustRegister(t, reg, &Pack{
		ID:      "builtin",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeBuiltin,
		Prompts: []Prompt{promptAt(t, promptID, "1.0.0", "builtin")},
	})

	for _, scoped := range []struct {
		scope   Scope
		owner   string
		content string
	}{
		{ScopeGlobal, "", "global-override"},
		{ScopeTenant, "tenant-a", "tenant-override"},
		{ScopeWorkspace, "workspace-a", "workspace-override"},
	} {
		if err := reg.SetOverride(&Override{
			PromptID: promptID,
			Version:  mustVersion(t, "2.0.0"),
			Scope:    scoped.scope,
			Owner:    scoped.owner,
			Content:  scoped.content,
		}); err != nil {
			t.Fatalf("SetOverride(%s): %v", scoped.scope, err)
		}
	}

	tests := []struct {
		name string
		opts []ResolveOption
		want string
	}{
		{
			name: "workspace override wins",
			opts: []ResolveOption{WithTenant("tenant-a"), WithWorkspace("workspace-a")},
			want: "workspace-override",
		},
		{
			name: "tenant override wins without workspace",
			opts: []ResolveOption{WithTenant("tenant-a")},
			want: "tenant-override",
		},
		{
			name: "global override without tenant",
			want: "global-override",
		},
		{
			name: "unknown tenant falls back to global override",
			opts: []ResolveOption{WithTenant("tenant-z")},
			want: "global-override",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := reg.Resolve(promptID, tt.opts...)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if !got.Overridden {
				t.Error("resolution not marked as overridden")
			}
			if got.Prompt.Content != tt.want {
				t.Errorf("content = %q, want %q", got.Prompt.Content, tt.want)
			}
		})
	}
}

func TestRegistryOverrideReplaces(t *testing.T) {
	reg := NewRegistry()
	const promptID = "agent.system"
	mustRegister(t, reg, &Pack{
		ID:      "builtin",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeBuiltin,
		Prompts: []Prompt{promptAt(t, promptID, "1.0.0", "builtin")},
	})

	for _, content := range []string{"first", "second"} {
		if err := reg.SetOverride(&Override{
			PromptID: promptID,
			Version:  mustVersion(t, "2.0.0"),
			Scope:    ScopeGlobal,
			Content:  content,
		}); err != nil {
			t.Fatalf("SetOverride(%q): %v", content, err)
		}
	}

	got, err := reg.Resolve(promptID)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.Prompt.Content != "second" {
		t.Errorf("content = %q, want second", got.Prompt.Content)
	}
}

func TestRegistryMissingPrompt(t *testing.T) {
	reg := NewRegistry()
	if _, err := reg.Resolve("missing"); !errors.Is(err, ErrPromptNotFound) {
		t.Errorf("Resolve error = %v, want ErrPromptNotFound", err)
	}
	if _, err := reg.Versions("missing"); !errors.Is(err, ErrPromptNotFound) {
		t.Errorf("Versions error = %v, want ErrPromptNotFound", err)
	}

	const promptID = "tenant.only"
	mustRegister(t, reg, &Pack{
		ID:      "tenant",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeTenant,
		Owner:   "tenant-a",
		Prompts: []Prompt{promptAt(t, promptID, "1.0.0", "tenant")},
	})

	if _, err := reg.Resolve(promptID); !errors.Is(err, ErrPromptNotFound) {
		t.Errorf("Resolve without tenant error = %v, want ErrPromptNotFound", err)
	}
	if _, err := reg.Resolve(promptID, WithTenant("tenant-b")); !errors.Is(err, ErrPromptNotFound) {
		t.Errorf("Resolve with wrong tenant error = %v, want ErrPromptNotFound", err)
	}
}

func TestRegistryVersionPinning(t *testing.T) {
	reg := NewRegistry()
	const promptID = "agent.plan"
	mustRegister(t, reg, &Pack{
		ID:      "plans",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeBuiltin,
		Prompts: []Prompt{
			promptAt(t, promptID, "1.0.0", "one"),
			promptAt(t, promptID, "2.0.0", "two"),
			promptAt(t, promptID, "2.1.0", "two-one"),
		},
	})

	tests := []struct {
		name        string
		pinned      string
		wantVersion string
		wantContent string
	}{
		{name: "latest when unpinned", wantVersion: "2.1.0", wantContent: "two-one"},
		{name: "pin first", pinned: "1.0.0", wantVersion: "1.0.0", wantContent: "one"},
		{name: "pin second", pinned: "2.0.0", wantVersion: "2.0.0", wantContent: "two"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts []ResolveOption
			if tt.pinned != "" {
				opts = append(opts, WithPinnedVersion(mustVersion(t, tt.pinned)))
			}
			got, err := reg.Resolve(promptID, opts...)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if got.Prompt.Version != mustVersion(t, tt.wantVersion) {
				t.Errorf("version = %q, want %q", got.Prompt.Version, tt.wantVersion)
			}
			if got.Prompt.Content != tt.wantContent {
				t.Errorf("content = %q, want %q", got.Prompt.Content, tt.wantContent)
			}
		})
	}

	if _, err := reg.Resolve(promptID, WithPinnedVersion(mustVersion(t, "9.9.9"))); !errors.Is(err, ErrVersionNotFound) {
		t.Errorf("pinned missing version error = %v, want ErrVersionNotFound", err)
	}
	if _, err := reg.Resolve(promptID, WithPinnedVersion(Version("latest"))); !errors.Is(err, ErrInvalidVersion) {
		t.Errorf("invalid pin error = %v, want ErrInvalidVersion", err)
	}

	got, err := reg.Versions(promptID)
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	want := []Version{
		mustVersion(t, "1.0.0"),
		mustVersion(t, "2.0.0"),
		mustVersion(t, "2.1.0"),
	}
	if !slices.Equal(got, want) {
		t.Errorf("Versions = %v, want %v", got, want)
	}
}

func TestRegistryPinAcrossScopes(t *testing.T) {
	reg := NewRegistry()
	const promptID = "agent.plan"

	mustRegister(t, reg, &Pack{
		ID:      "tenant",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeTenant,
		Owner:   "tenant-a",
		Prompts: []Prompt{promptAt(t, promptID, "2.0.0", "tenant-two")},
	})
	mustRegister(t, reg, &Pack{
		ID:      "workspace",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeWorkspace,
		Owner:   "workspace-a",
		Prompts: []Prompt{promptAt(t, promptID, "1.0.0", "workspace-one")},
	})

	scoped := []ResolveOption{WithTenant("tenant-a"), WithWorkspace("workspace-a")}

	got, err := reg.Resolve(promptID, scoped...)
	if err != nil {
		t.Fatalf("Resolve unpinned: %v", err)
	}
	if got.Prompt.Content != "workspace-one" {
		t.Errorf("unpinned content = %q, want workspace-one", got.Prompt.Content)
	}

	got, err = reg.Resolve(promptID, append(scoped, WithPinnedVersion(mustVersion(t, "2.0.0")))...)
	if err != nil {
		t.Fatalf("Resolve pinned tenant version: %v", err)
	}
	if got.Prompt.Content != "tenant-two" || got.Scope != ScopeTenant {
		t.Errorf("pinned content = %q scope = %q, want tenant-two at tenant scope", got.Prompt.Content, got.Scope)
	}
}

func TestRegistryStructuredOutputReference(t *testing.T) {
	reg := NewRegistry()
	const promptID = "agent.plan"
	schema := &SchemaRef{ID: "plan.schema", Version: mustVersion(t, "1.2.0")}
	mustRegister(t, reg, &Pack{
		ID:      "builtin",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeBuiltin,
		Prompts: []Prompt{{
			ID:           promptID,
			Version:      mustVersion(t, "1.0.0"),
			Content:      "Plan {{objective}}",
			OutputSchema: schema,
		}},
	})
	schema.ID = "mutated-after-register"

	got, err := reg.Resolve(promptID)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.Prompt.OutputSchema == nil {
		t.Fatal("OutputSchema is nil")
	}
	if got.Prompt.OutputSchema.ID != "plan.schema" {
		t.Errorf("schema id = %q, want plan.schema", got.Prompt.OutputSchema.ID)
	}
	if got.Prompt.OutputSchema.Version != mustVersion(t, "1.2.0") {
		t.Errorf("schema version = %q, want 1.2.0", got.Prompt.OutputSchema.Version)
	}

	got.Prompt.OutputSchema.ID = "mutated-after-resolve"
	again, err := reg.Resolve(promptID)
	if err != nil {
		t.Fatalf("Resolve again: %v", err)
	}
	if again.Prompt.OutputSchema == nil || again.Prompt.OutputSchema.ID != "plan.schema" {
		t.Errorf("registry schema was mutated through a resolution: %+v", again.Prompt.OutputSchema)
	}
}

func TestPromptRejectsUnversionedSchema(t *testing.T) {
	p := Prompt{
		ID:           "agent.plan",
		Version:      mustVersion(t, "1.0.0"),
		Content:      "Plan {{objective}}",
		OutputSchema: &SchemaRef{ID: "plan.schema"},
	}
	if err := p.Validate(); !errors.Is(err, ErrInvalidPrompt) {
		t.Errorf("Validate error = %v, want ErrInvalidPrompt", err)
	}
	if err := p.Validate(); !errors.Is(err, ErrInvalidSchema) {
		t.Errorf("Validate error = %v, want ErrInvalidSchema", err)
	}
}

func TestRegistryValidation(t *testing.T) {
	reg := NewRegistry()
	pack := Pack{
		ID:      "builtin",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeBuiltin,
		Prompts: []Prompt{promptAt(t, "agent.system", "1.0.0", "builtin")},
	}
	mustRegister(t, reg, &pack)
	if err := reg.RegisterPack(&pack); !errors.Is(err, ErrDuplicatePack) {
		t.Errorf("duplicate pack error = %v, want ErrDuplicatePack", err)
	}

	if err := reg.SetOverride(&Override{
		PromptID: "agent.system",
		Version:  mustVersion(t, "2.0.0"),
		Scope:    ScopeBuiltin,
		Content:  "nope",
	}); !errors.Is(err, ErrInvalidOverride) {
		t.Errorf("builtin override error = %v, want ErrInvalidOverride", err)
	}

	if err := reg.SetOverride(&Override{
		PromptID: "agent.system",
		Version:  mustVersion(t, "2.0.0"),
		Scope:    ScopeTenant,
		Content:  "nope",
	}); !errors.Is(err, ErrInvalidOverride) {
		t.Errorf("ownerless tenant override error = %v, want ErrInvalidOverride", err)
	}
}
