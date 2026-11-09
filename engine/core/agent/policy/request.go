package policy

import "strings"

// Request describes one agent action that needs a permission decision. Tool
// names the capability (for example "bash" or "read_file"); Action names the
// operation within that capability and falls back to Tool when empty. Resource
// is the concrete target, such as a path, URL or record ID.
type Request struct {
	Tool     string `json:"tool,omitempty"`
	Action   string `json:"action,omitempty"`
	Resource string `json:"resource,omitempty"`
}

// Scope identifies the host-owned run or session whose permission state is
// being evaluated. The gate treats both fields as opaque identifiers and never
// stores them; a host may leave both empty for stateless checks.
type Scope struct {
	RunID     string `json:"run_id,omitempty"`
	SessionID string `json:"session_id,omitempty"`
}

func (r Request) normalized() Request {
	r.Tool = strings.TrimSpace(r.Tool)
	r.Action = strings.TrimSpace(r.Action)
	r.Resource = strings.TrimSpace(r.Resource)
	return r
}

func (r Request) actionName() string {
	if r.Action != "" {
		return r.Action
	}
	return r.Tool
}
