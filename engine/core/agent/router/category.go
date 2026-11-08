package router

import "strings"

// Category names a kind of task. The runtime ships four built-in categories;
// products may define additional categories as long as Config.Routes declares a
// route for them.
type Category string

const (
	// CategoryTrivial covers mechanical, low-risk tasks such as formatting,
	// extraction or a single lookup.
	CategoryTrivial Category = "trivial"
	// CategoryResearch covers exploration, search and synthesis across sources.
	CategoryResearch Category = "research"
	// CategoryImplement covers code and artifact changes with a known target.
	CategoryImplement Category = "implement"
	// CategoryHard covers ambiguous, high-stakes or long-horizon work.
	CategoryHard Category = "hard"
)

// DefaultCategory is used when a classifier gives no usable verdict.
const DefaultCategory = CategoryHard

// Valid reports whether c can name a route. Product-defined categories are
// allowed; empty and whitespace-only values are not.
func (c Category) Valid() bool {
	return strings.TrimSpace(string(c)) != ""
}
