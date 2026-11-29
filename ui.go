package arandu

import "encoding/json"

// UISurface is a declarative UI tree validated against a closed component catalog (A2UI pattern).
type UISurface struct {
	SurfaceID  string        `json:"surface_id"`
	Components []UIComponent `json:"components"`
}

// UIComponent represents a single declarative component node inside a UISurface.
type UIComponent struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Props    json.RawMessage `json:"props,omitempty"`
	Children []UIComponent   `json:"children,omitempty"`
}
