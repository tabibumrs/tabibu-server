package middlewares

import (
	"net/http"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
	"github.com/golang-jwt/jwt/v5"
)

// AuthenticateExtAPIKey returns a pine.Handler for use as inline per-route
// middleware on the extension token-exchange endpoint. It validates the bearer
// token as a currently-active extension API key (generated per-spawn, revoked
// on exit), stores Claims{UserID: SystemUserID, Subject: extName} in Locals,
// and calls c.Next().
//
// Extension API keys are intentionally scoped to only this one endpoint — they
// cannot authenticate any other /v1 or /v1/api route.
func AuthenticateExtAPIKey(owner func(string) (string, bool)) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			raw := c.Header("Authorization")
			key := strings.TrimPrefix(raw, "Bearer ")
			if key == "" || key == raw {
				return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "missing or malformed API key"})
			}
			extName, ok := owner(key)
			if !ok {
				return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "invalid API key"})
			}
			c.Locals(claimsKey, auth.Claims{
				UserID: auth.SystemUserID,
				RegisteredClaims: jwt.RegisteredClaims{
					Subject: extName,
				},
			})
			return c.Next()
		}
	}
}
