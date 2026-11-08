package provider

import "fmt"

// Support declares whether an adapter supports a feature. The zero value is not
// Supported, so an omitted field never implies support. Adapters opt in with
// Supported and may state Unsupported explicitly.
type Support string

const (
	Supported   Support = "supported"
	Unsupported Support = "unsupported"
)

// IsSupported reports whether support was declared explicitly.
func (s Support) IsSupported() bool { return s == Supported }

func (s Support) valid() bool {
	return s == "" || s == Supported || s == Unsupported
}

// Feature names an optional provider capability that callers gate on.
type Feature string

const (
	FeatureStreaming   Feature = "streaming"
	FeatureTools       Feature = "tools"
	FeatureImages      Feature = "images"
	FeatureFiles       Feature = "files"
	FeatureGoals       Feature = "goals"
	FeatureRewind      Feature = "rewind"
	FeatureCheckpoints Feature = "checkpoints"
	FeatureCompaction  Feature = "compaction"
	FeatureUsageLimits Feature = "usage_limits"
)

// Valid reports whether the feature is part of the adapter protocol.
func (f Feature) Valid() bool {
	switch f {
	case FeatureStreaming, FeatureTools, FeatureImages, FeatureFiles, FeatureGoals,
		FeatureRewind, FeatureCheckpoints, FeatureCompaction, FeatureUsageLimits:
		return true
	default:
		return false
	}
}

// Capabilities is the feature matrix declared by one provider instance.
//
// Capabilities describe what this instance can actually do, not what its driver
// kind, model or configuration might imply. Instances of the same kind may
// declare different matrices. AuthModes must name at least one mode, including
// AuthModeNone for providers that need no setup.
type Capabilities struct {
	Streaming   Support    `json:"streaming"`
	Tools       Support    `json:"tools"`
	Images      Support    `json:"images"`
	Files       Support    `json:"files"`
	Goals       Support    `json:"goals"`
	Rewind      Support    `json:"rewind"`
	Checkpoints Support    `json:"checkpoints"`
	Compaction  Support    `json:"compaction"`
	UsageLimits Support    `json:"usage_limits"`
	AuthModes   []AuthMode `json:"auth_modes"`
}

// Supports reports whether the named feature is declared as supported. Unknown
// feature names are never supported.
func (c Capabilities) Supports(feature Feature) bool {
	switch feature {
	case FeatureStreaming:
		return c.Streaming.IsSupported()
	case FeatureTools:
		return c.Tools.IsSupported()
	case FeatureImages:
		return c.Images.IsSupported()
	case FeatureFiles:
		return c.Files.IsSupported()
	case FeatureGoals:
		return c.Goals.IsSupported()
	case FeatureRewind:
		return c.Rewind.IsSupported()
	case FeatureCheckpoints:
		return c.Checkpoints.IsSupported()
	case FeatureCompaction:
		return c.Compaction.IsSupported()
	case FeatureUsageLimits:
		return c.UsageLimits.IsSupported()
	default:
		return false
	}
}

// SupportsAuth reports whether the instance declares the auth mode.
func (c Capabilities) SupportsAuth(mode AuthMode) bool {
	for _, declared := range c.AuthModes {
		if declared == mode {
			return true
		}
	}
	return false
}

// Validate checks that the declaration is explicit and internally consistent.
func (c Capabilities) Validate() error {
	fields := []struct {
		name  string
		value Support
	}{
		{"streaming", c.Streaming},
		{"tools", c.Tools},
		{"images", c.Images},
		{"files", c.Files},
		{"goals", c.Goals},
		{"rewind", c.Rewind},
		{"checkpoints", c.Checkpoints},
		{"compaction", c.Compaction},
		{"usage_limits", c.UsageLimits},
	}
	for _, field := range fields {
		if !field.value.valid() {
			return fmt.Errorf("%w: %s has unknown support %q", ErrInvalidCapabilities, field.name, field.value)
		}
	}

	if len(c.AuthModes) == 0 {
		return fmt.Errorf("%w: no auth modes declared", ErrInvalidCapabilities)
	}

	seen := make(map[AuthMode]struct{}, len(c.AuthModes))
	for _, mode := range c.AuthModes {
		if !mode.Valid() {
			return fmt.Errorf("%w: unknown auth mode %q", ErrInvalidCapabilities, mode)
		}
		if _, duplicate := seen[mode]; duplicate {
			return fmt.Errorf("%w: duplicate auth mode %q", ErrInvalidCapabilities, mode)
		}
		seen[mode] = struct{}{}
	}
	if len(c.AuthModes) > 1 {
		if _, noAuth := seen[AuthModeNone]; noAuth {
			return fmt.Errorf("%w: %q cannot be combined with other auth modes", ErrInvalidCapabilities, AuthModeNone)
		}
	}
	return nil
}

// requiresNoAuth reports whether the instance declared that no setup is needed.
func (c Capabilities) requiresNoAuth() bool {
	return len(c.AuthModes) == 1 && c.AuthModes[0] == AuthModeNone
}
