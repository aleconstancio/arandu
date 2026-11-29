package guard

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aleconstancio/arandu"
)

// DefaultMaxUIDepth bounds declarative component nesting to prevent recursive payloads.
const DefaultMaxUIDepth = 8

// ComponentSpec declares an approved component in a closed A2UI catalog.
type ComponentSpec struct {
	Type          string
	AllowedProps  []string
	RequiredProps []string
	AllowChildren bool
}

// Catalog validates declarative UISurface payloads against pre-approved components.
type Catalog struct {
	specs    map[string]ComponentSpec
	maxDepth int
}

// NewCatalog constructs a closed component catalog.
func NewCatalog(specs ...ComponentSpec) *Catalog {
	m := make(map[string]ComponentSpec, len(specs))
	for _, s := range specs {
		m[s.Type] = s
	}
	return &Catalog{specs: m, maxDepth: DefaultMaxUIDepth}
}

// Validate checks surface against the closed catalog, prop allowlists, depth limits, and XSS schemes.
func (c *Catalog) Validate(surface arandu.UISurface) []arandu.Violation {
	var violations []arandu.Violation
	if surface.SurfaceID == "" {
		violations = append(violations, arandu.Violation{
			Code:    "ui.missing_surface_id",
			Field:   "surface_id",
			Message: "surface_id is required",
		})
	}
	for i := range surface.Components {
		c.validateNode(&surface.Components[i], 1, fmt.Sprintf("components[%d]", i), &violations)
	}
	return violations
}

func (c *Catalog) validateNode(node *arandu.UIComponent, depth int, path string, out *[]arandu.Violation) {
	if depth > c.maxDepth {
		*out = append(*out, arandu.Violation{
			Code:    "ui.max_depth",
			Field:   path,
			Message: fmt.Sprintf("component nesting exceeds max depth %d", c.maxDepth),
		})
		return
	}
	spec, ok := c.specs[node.Type]
	if !ok {
		*out = append(*out, arandu.Violation{
			Code:    "ui.unknown_component",
			Field:   path + ".type",
			Message: fmt.Sprintf("component type %q is not in catalog", node.Type),
		})
		return
	}
	if len(node.Children) > 0 && !spec.AllowChildren {
		*out = append(*out, arandu.Violation{
			Code:    "ui.children_forbidden",
			Field:   path + ".children",
			Message: fmt.Sprintf("component %q does not allow children", node.Type),
		})
	}

	if len(node.Props) > 0 {
		var props map[string]any
		if err := json.Unmarshal(node.Props, &props); err != nil {
			*out = append(*out, arandu.Violation{
				Code:    "ui.invalid_props",
				Field:   path + ".props",
				Message: fmt.Sprintf("props must be a JSON object: %v", err),
			})
		} else {
			allowed := make(map[string]bool, len(spec.AllowedProps))
			for _, p := range spec.AllowedProps {
				allowed[p] = true
			}
			for _, reqProp := range spec.RequiredProps {
				if _, exists := props[reqProp]; !exists {
					*out = append(*out, arandu.Violation{
						Code:    "ui.missing_prop",
						Field:   path + ".props." + reqProp,
						Message: fmt.Sprintf("missing required prop %q on %q", reqProp, node.Type),
					})
				}
			}
			for k, v := range props {
				if len(allowed) > 0 && !allowed[k] {
					*out = append(*out, arandu.Violation{
						Code:    "ui.disallowed_prop",
						Field:   path + ".props." + k,
						Message: fmt.Sprintf("prop %q not allowed on %q", k, node.Type),
					})
				}
				if hasUnsafeScript(v) {
					*out = append(*out, arandu.Violation{
						Code:    "ui.unsafe_script",
						Field:   path + ".props." + k,
						Message: "executable script or javascript: URI is forbidden",
					})
				}
			}
		}
	} else if len(spec.RequiredProps) > 0 {
		for _, reqProp := range spec.RequiredProps {
			*out = append(*out, arandu.Violation{
				Code:    "ui.missing_prop",
				Field:   path + ".props." + reqProp,
				Message: fmt.Sprintf("missing required prop %q on %q", reqProp, node.Type),
			})
		}
	}

	for i := range node.Children {
		c.validateNode(&node.Children[i], depth+1, fmt.Sprintf("%s.children[%d]", path, i), out)
	}
}

func hasUnsafeScript(v any) bool {
	switch tv := v.(type) {
	case string:
		// Strip ASCII whitespace/control characters so obfuscated schemes like
		// "java\tscript:" are caught deterministically.
		compact := strings.Map(func(r rune) rune {
			if r <= ' ' {
				return -1
			}
			return r
		}, strings.ToLower(tv))
		return strings.Contains(compact, "<script") ||
			strings.Contains(compact, "javascript:") ||
			strings.Contains(compact, "vbscript:") ||
			strings.Contains(compact, "data:text/html") ||
			strings.Contains(compact, "onerror=") ||
			strings.Contains(compact, "onload=")
	case []any:
		for _, item := range tv {
			if hasUnsafeScript(item) {
				return true
			}
		}
	case map[string]any:
		for _, item := range tv {
			if hasUnsafeScript(item) {
				return true
			}
		}
	}
	return false
}

// CatalogVerifier returns an arandu.Verifier that parses JSON UISurface output and validates it.
func CatalogVerifier(c *Catalog) arandu.Verifier {
	return &catalogVerifier{catalog: c}
}

type catalogVerifier struct{ catalog *Catalog }

func (v *catalogVerifier) Name() string { return "a2ui_catalog" }

func (v *catalogVerifier) Verify(_ context.Context, output string, _ map[string]any) ([]arandu.Violation, error) {
	var surface arandu.UISurface
	if err := json.Unmarshal([]byte(output), &surface); err != nil {
		return []arandu.Violation{{
			Code:    "ui.invalid_json",
			Message: fmt.Sprintf("output is not valid UISurface JSON: %v", err),
		}}, nil
	}
	return v.catalog.Validate(surface), nil
}
