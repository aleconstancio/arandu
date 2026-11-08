package packs

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a semantic version of the form MAJOR.MINOR.PATCH.
//
// Prerelease and build metadata are not supported; prompt packs use plain
// release versions so ordering is unambiguous.
type Version string

// ParseVersion validates s and returns it as a Version.
func ParseVersion(s string) (Version, error) {
	v := Version(s)
	if err := v.Validate(); err != nil {
		return "", err
	}
	return v, nil
}

// String returns the textual form of the version.
func (v Version) String() string { return string(v) }

// Validate reports whether v is a valid MAJOR.MINOR.PATCH version.
func (v Version) Validate() error {
	_, err := parseVersion(string(v))
	return err
}

// Compare reports whether v is less than, equal to, or greater than other.
// It returns -1, 0, or 1. Invalid versions are compared lexically so the
// result remains deterministic; the registry never compares invalid versions
// because registration rejects them.
func (v Version) Compare(other Version) int {
	a, errA := parseVersion(string(v))
	b, errB := parseVersion(string(other))
	if errA != nil || errB != nil {
		return strings.Compare(string(v), string(other))
	}
	for i := range a {
		switch {
		case a[i] < b[i]:
			return -1
		case a[i] > b[i]:
			return 1
		}
	}
	return 0
}

type versionParts [3]int

func parseVersion(s string) (versionParts, error) {
	var parts versionParts
	if s == "" {
		return parts, fmt.Errorf("%w: empty version", ErrInvalidVersion)
	}

	fields := strings.Split(s, ".")
	if len(fields) != len(parts) {
		return parts, fmt.Errorf("%w: %q is not MAJOR.MINOR.PATCH", ErrInvalidVersion, s)
	}

	for i, field := range fields {
		if field == "" {
			return parts, fmt.Errorf("%w: %q has an empty component", ErrInvalidVersion, s)
		}
		for _, c := range field {
			if c < '0' || c > '9' {
				return parts, fmt.Errorf("%w: %q is not numeric", ErrInvalidVersion, s)
			}
		}
		if len(field) > 1 && field[0] == '0' {
			return parts, fmt.Errorf("%w: %q has a leading zero", ErrInvalidVersion, s)
		}
		n, err := strconv.Atoi(field)
		if err != nil {
			return parts, fmt.Errorf("%w: %q", ErrInvalidVersion, s)
		}
		parts[i] = n
	}

	return parts, nil
}
