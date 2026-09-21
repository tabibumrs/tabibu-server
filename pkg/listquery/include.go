package listquery

import (
	"strings"

	"github.com/BryanMwangi/pine"
)

// IncludeOption declares one bulk-resolvable "include" a list endpoint
// supports — same declarative-catalog shape as FilterOption/SortOption, so
// a client can discover what's available via options.includes the same way
// it already discovers accepted filters via options.filters.
type IncludeOption struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

// ParseIncludes reads "?include=a,b,c" into ["a","b","c"]; blank/absent is
// nil. An unrecognized include name isn't validated here — same tolerant,
// never-applied treatment an unrecognized filter param gets, not a 400.
func ParseIncludes(c *pine.Ctx) []string {
	raw := strings.TrimSpace(c.Query("include"))
	if raw == "" {
		return nil
	}
	var out []string
	for _, name := range strings.Split(raw, ",") {
		name = strings.TrimSpace(name)
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}
