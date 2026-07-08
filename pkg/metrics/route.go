package metrics

import (
	"regexp"
	"strings"
)

// Pine v1.1.8's Ctx exposes no accessor for the matched route pattern (only
// Server, Method, BaseURI, Request, Response are public) — so route labels
// can't come from the framework directly. This regex-based normalizer keeps
// Prometheus route labels low-cardinality by collapsing UUID and numeric
// path segments to :id. It's a pragmatic workaround, not a permanent
// architectural choice — revisit if Pine ever exposes Ctx.Route().
var (
	uuidSegment    = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	numericSegment = regexp.MustCompile(`^[0-9]+$`)
)

// NormalizeRoute replaces UUID and pure-numeric path segments with :id so
// e.g. /v1/patients/3fa8.../orders/42 becomes /v1/patients/:id/orders/:id.
func NormalizeRoute(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		if uuidSegment.MatchString(segment) || numericSegment.MatchString(segment) {
			segments[i] = ":id"
		}
	}
	return strings.Join(segments, "/")
}
