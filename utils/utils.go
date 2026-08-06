package utils

import "net/url"

// IsValidHTTPURL reports whether raw is a well-formed absolute http/https
// URL (scheme + host) — for validating a config field meant to be used as a
// URL base (e.g. a CDN base URL), so a typo'd value fails loudly at startup
// instead of silently producing a broken link the first time it's used.
func IsValidHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
