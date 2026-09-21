package middlewares

import (
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/golang-jwt/jwt/v5"
)

// AuthenticateExtAPIKey validates a per-spawn extension API key (revoked on
// exit) and stores Claims{UserID: SystemUserID, Subject: extName}. Scoped
// intentionally to only the token-exchange endpoint — it can't authenticate
// any other /v1 route.
func AuthenticateExtAPIKey(owner func(string) (string, bool)) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			raw := c.Header("Authorization")
			key := strings.TrimPrefix(raw, "Bearer ")
			if key == "" || key == raw {
				return apierr.Error(c, apierr.CodeMissingOrMalformedAPIKey)
			}
			extName, ok := owner(key)
			if !ok {
				return apierr.Error(c, apierr.CodeInvalidAPIKey)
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
