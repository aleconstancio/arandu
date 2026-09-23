package providers

import (
	"fmt"
	"regexp"
)

// validTableName matches valid SQL table names: alphanumeric characters and
// underscores, starting with a letter or underscore.
var validTableName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// ValidateTableName checks that a table name contains only safe characters.
// Table names cannot be parameterized in SQL, so we validate against an
// allowlist to prevent injection.
func ValidateTableName(name string) error {
	if !validTableName.MatchString(name) {
		return fmt.Errorf("invalid table name: %q", name)
	}
	return nil
}
