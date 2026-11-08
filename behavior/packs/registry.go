package packs

import (
	"fmt"
	"slices"
	"sync"
)

// Registry holds registered packs and prompt overrides. It is safe for
// concurrent use.
type Registry struct {
	mu        sync.RWMutex
	packs     map[packKey]struct{}
	prompts   map[string][]promptEntry
	overrides map[string]map[overrideKey]Override
}

type packKey struct {
	scope   Scope
	owner   string
	id      string
	version Version
}

type overrideKey struct {
	scope Scope
	owner string
}

type promptEntry struct {
	packID      string
	packVersion Version
	scope       Scope
	owner       string
	prompt      Prompt
}

type candidate struct {
	resolution Resolution
	override   bool
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{
		packs:     make(map[packKey]struct{}),
		prompts:   make(map[string][]promptEntry),
		overrides: make(map[string]map[overrideKey]Override),
	}
}

// RegisterPack validates and stores a pack. Registering the same pack ID and
// version at the same scope and owner twice returns ErrDuplicatePack.
func (r *Registry) RegisterPack(p *Pack) error {
	if p == nil {
		return fmt.Errorf("%w: nil pack", ErrInvalidPack)
	}
	if err := p.Validate(); err != nil {
		return err
	}

	key := packKey{scope: p.Scope, owner: p.Owner, id: p.ID, version: p.Version}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.packs[key]; exists {
		return fmt.Errorf("%w: %s@%s at %s scope", ErrDuplicatePack, p.ID, p.Version, p.Scope)
	}
	r.packs[key] = struct{}{}

	for _, prompt := range p.Prompts {
		prompt.OutputSchema = cloneSchemaRef(prompt.OutputSchema)
		r.prompts[prompt.ID] = append(r.prompts[prompt.ID], promptEntry{
			packID:      p.ID,
			packVersion: p.Version,
			scope:       p.Scope,
			owner:       p.Owner,
			prompt:      prompt,
		})
	}

	return nil
}

// SetOverride stores or replaces a prompt override. Overrides are keyed by
// prompt ID, scope, and owner; a later call with the same key replaces the
// earlier override. Builtin prompts cannot be overridden.
func (r *Registry) SetOverride(o *Override) error {
	if o == nil {
		return fmt.Errorf("%w: nil override", ErrInvalidOverride)
	}
	if err := o.Validate(); err != nil {
		return err
	}

	key := overrideKey{scope: o.Scope, owner: o.Owner}
	override := *o
	override.OutputSchema = cloneSchemaRef(o.OutputSchema)

	r.mu.Lock()
	defer r.mu.Unlock()

	byKey, ok := r.overrides[o.PromptID]
	if !ok {
		byKey = make(map[overrideKey]Override)
		r.overrides[o.PromptID] = byKey
	}
	byKey[key] = override

	return nil
}

// ResetOverride removes the override for promptID at the given scope and
// owner. It reports whether an override was removed. Resetting is idempotent.
func (r *Registry) ResetOverride(scope Scope, owner, promptID string) bool {
	if !scope.Valid() || scope == ScopeBuiltin {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	byKey, ok := r.overrides[promptID]
	if !ok {
		return false
	}
	key := overrideKey{scope: scope, owner: owner}
	if _, ok := byKey[key]; !ok {
		return false
	}
	delete(byKey, key)
	if len(byKey) == 0 {
		delete(r.overrides, promptID)
	}
	return true
}

// ResolveOption configures a resolution request.
type ResolveOption func(*resolveRequest)

type resolveRequest struct {
	tenant    string
	workspace string
	pinned    *Version
}

// WithTenant makes tenant-scoped packs and overrides visible.
func WithTenant(tenantID string) ResolveOption {
	return func(req *resolveRequest) { req.tenant = tenantID }
}

// WithWorkspace makes workspace-scoped packs and overrides visible.
func WithWorkspace(workspaceID string) ResolveOption {
	return func(req *resolveRequest) { req.workspace = workspaceID }
}

// WithPinnedVersion restricts resolution to exactly version.
func WithPinnedVersion(version Version) ResolveOption {
	return func(req *resolveRequest) {
		pinned := version
		req.pinned = &pinned
	}
}

// Resolve selects the prompt for promptID.
//
// Visibility is limited to builtin and global packs plus the tenant and
// workspace supplied through options. The highest-precedence visible source
// wins: workspace, then tenant, then global, then builtin. At the same scope an
// override beats a pack prompt, and the highest prompt version wins. A caller
// may pin an exact version with WithPinnedVersion; pinning filters candidates
// before precedence is applied, so a lower-scope source may satisfy the pin.
// If two visible packs provide the same prompt version, the higher pack version
// wins, then the lexicographically greater pack ID.
func (r *Registry) Resolve(promptID string, opts ...ResolveOption) (Resolution, error) {
	var req resolveRequest
	for _, opt := range opts {
		opt(&req)
	}
	if req.pinned != nil {
		if err := req.pinned.Validate(); err != nil {
			return Resolution{}, fmt.Errorf("resolve %s: %w", promptID, err)
		}
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	entries := r.prompts[promptID]
	overrides := r.overrides[promptID]
	if len(entries) == 0 && len(overrides) == 0 {
		return Resolution{}, fmt.Errorf("%w: %s", ErrPromptNotFound, promptID)
	}

	var best *candidate
	for i := range entries {
		entry := &entries[i]
		if !visible(entry.scope, entry.owner, req) {
			continue
		}
		if req.pinned != nil && entry.prompt.Version != *req.pinned {
			continue
		}
		prompt := entry.prompt
		prompt.OutputSchema = cloneSchemaRef(prompt.OutputSchema)
		current := candidate{resolution: Resolution{
			Prompt:      prompt,
			PackID:      entry.packID,
			PackVersion: entry.packVersion,
			Scope:       entry.scope,
			Owner:       entry.owner,
		}}
		if best == nil || prefer(&current, best) {
			best = &current
		}
	}

	for _, override := range overrides {
		if !visible(override.Scope, override.Owner, req) {
			continue
		}
		if req.pinned != nil && override.Version != *req.pinned {
			continue
		}
		current := candidate{
			resolution: Resolution{
				Prompt: Prompt{
					ID:           override.PromptID,
					Version:      override.Version,
					Description:  override.Description,
					Content:      override.Content,
					OutputSchema: cloneSchemaRef(override.OutputSchema),
				},
				Scope:      override.Scope,
				Owner:      override.Owner,
				Overridden: true,
			},
			override: true,
		}
		if best == nil || prefer(&current, best) {
			best = &current
		}
	}

	if best == nil {
		if req.pinned != nil {
			return Resolution{}, fmt.Errorf("%w: %s@%s", ErrVersionNotFound, promptID, *req.pinned)
		}
		return Resolution{}, fmt.Errorf("%w: %s for tenant %q workspace %q", ErrPromptNotFound, promptID, req.tenant, req.workspace)
	}

	return best.resolution, nil
}

// Versions returns every registered version of promptID in ascending order.
// Versions from all scopes and overrides are included.
func (r *Registry) Versions(promptID string) ([]Version, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entries := r.prompts[promptID]
	overrides := r.overrides[promptID]
	if len(entries) == 0 && len(overrides) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrPromptNotFound, promptID)
	}

	seen := make(map[Version]struct{}, len(entries)+len(overrides))
	versions := make([]Version, 0, len(entries)+len(overrides))
	for i := range entries {
		version := entries[i].prompt.Version
		if _, ok := seen[version]; !ok {
			seen[version] = struct{}{}
			versions = append(versions, version)
		}
	}
	for _, override := range overrides {
		if _, ok := seen[override.Version]; !ok {
			seen[override.Version] = struct{}{}
			versions = append(versions, override.Version)
		}
	}

	slices.SortFunc(versions, Version.Compare)
	return versions, nil
}

func visible(scope Scope, owner string, req resolveRequest) bool {
	switch scope {
	case ScopeBuiltin, ScopeGlobal:
		return true
	case ScopeTenant:
		return req.tenant != "" && owner == req.tenant
	case ScopeWorkspace:
		return req.workspace != "" && owner == req.workspace
	default:
		return false
	}
}

func prefer(a, b *candidate) bool {
	if ap, bp := a.resolution.Scope.Precedence(), b.resolution.Scope.Precedence(); ap != bp {
		return ap > bp
	}
	if a.override != b.override {
		return a.override
	}
	if cmp := a.resolution.Prompt.Version.Compare(b.resolution.Prompt.Version); cmp != 0 {
		return cmp > 0
	}
	if cmp := a.resolution.PackVersion.Compare(b.resolution.PackVersion); cmp != 0 {
		return cmp > 0
	}
	return a.resolution.PackID > b.resolution.PackID
}
