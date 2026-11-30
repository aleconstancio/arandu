package probat

import (
	"encoding/json"
	"fmt"
	"strings"
)

// PatchOpKind identifies an RFC 6902 JSON Patch operation.
type PatchOpKind string

// RFC 6902 patch operation kinds.
const (
	PatchAdd     PatchOpKind = "add"
	PatchRemove  PatchOpKind = "remove"
	PatchReplace PatchOpKind = "replace"
)

// PatchOp is a single RFC 6902 operation targeting a JSON Pointer path.
type PatchOp struct {
	Op    PatchOpKind     `json:"op"`
	Path  string          `json:"path"`
	Value json.RawMessage `json:"value,omitempty"`
}

// StatePatch carries optimistic-concurrency co-editing operations.
type StatePatch struct {
	BaseVersion uint64    `json:"base_version"`
	Ops         []PatchOp `json:"ops"`
}

// ApplyPatch applies RFC 6902 add/remove/replace ops on a JSON object deterministically.
func ApplyPatch(doc json.RawMessage, ops []PatchOp) (json.RawMessage, error) {
	var root any
	if len(doc) == 0 {
		root = map[string]any{}
	} else if err := json.Unmarshal(doc, &root); err != nil {
		return nil, fmt.Errorf("probat: unmarshal state doc: %w", err)
	}

	for i, op := range ops {
		tokens, err := parsePointer(op.Path)
		if err != nil {
			return nil, fmt.Errorf("probat: patch op %d: %w", i, err)
		}
		var val any
		if op.Op == PatchAdd || op.Op == PatchReplace {
			if len(op.Value) == 0 {
				return nil, fmt.Errorf("probat: patch op %d (%s %s): value required", i, op.Op, op.Path)
			}
			if unmarshalErr := json.Unmarshal(op.Value, &val); unmarshalErr != nil {
				return nil, fmt.Errorf("probat: patch op %d value: %w", i, unmarshalErr)
			}
		}
		root, err = applyOp(root, tokens, op.Op, val)
		if err != nil {
			return nil, fmt.Errorf("probat: patch op %d (%s %s): %w", i, op.Op, op.Path, err)
		}
	}

	out, err := json.Marshal(root)
	if err != nil {
		return nil, fmt.Errorf("probat: marshal patched state: %w", err)
	}
	return out, nil
}

func parsePointer(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	if !strings.HasPrefix(path, "/") {
		return nil, fmt.Errorf("invalid json pointer %q: must start with '/'", path)
	}
	parts := strings.Split(path[1:], "/")
	for i, p := range parts {
		p = strings.ReplaceAll(p, "~1", "/")
		p = strings.ReplaceAll(p, "~0", "~")
		parts[i] = p
	}
	return parts, nil
}

func applyOp(root any, tokens []string, kind PatchOpKind, val any) (any, error) {
	if len(tokens) == 0 {
		if kind == PatchRemove {
			return nil, fmt.Errorf("cannot remove root document")
		}
		return val, nil
	}
	obj, ok := root.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected object along path")
	}
	key := tokens[0]
	if len(tokens) == 1 {
		switch kind {
		case PatchAdd:
			obj[key] = val
		case PatchReplace:
			if _, exists := obj[key]; !exists {
				return nil, fmt.Errorf("key %q does not exist", key)
			}
			obj[key] = val
		case PatchRemove:
			if _, exists := obj[key]; !exists {
				return nil, fmt.Errorf("key %q does not exist", key)
			}
			delete(obj, key)
		default:
			return nil, fmt.Errorf("unsupported patch op %q", kind)
		}
		return obj, nil
	}

	child, exists := obj[key]
	if !exists {
		if kind == PatchAdd {
			child = map[string]any{}
		} else {
			return nil, fmt.Errorf("path segment %q not found", key)
		}
	}
	updated, err := applyOp(child, tokens[1:], kind, val)
	if err != nil {
		return nil, err
	}
	obj[key] = updated
	return obj, nil
}
