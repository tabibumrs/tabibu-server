package middlewares

import (
	"net/http"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
)

const claimsKey = "user"

// Authenticate validates the request's token and stores the parsed claims via
// Ctx.Locals for downstream handlers and middleware. Mobile clients send
// Authorization: Bearer <token> explicitly; web clients rely on the browser
// auto-attaching the HttpOnly cookie set at login (pkg/auth.CookieName) — the
// header is checked first since it's the explicit, unambiguous signal.
func Authenticate(secret string) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			tokenStr := strings.TrimPrefix(c.Header("Authorization"), "Bearer ")
			if tokenStr == "" {
				if cookie, err := c.ReadCookie(auth.CookieName); err == nil && cookie != nil {
					tokenStr = cookie.Value
				}
			}
			if tokenStr == "" {
				logger.Error("auth: missing Authorization header")
				return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "missing token"})
			}
			claims, err := auth.ParseToken(tokenStr, secret)
			if err != nil {
				logger.Error("auth: invalid token")
				return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "invalid token"})
			}
			c.Locals(claimsKey, claims)
			return next(c)
		}
	}
}

// CurrentUser reads the claims set by Authenticate. Handlers use this instead
// of repeating the Locals key + type assertion everywhere.
func CurrentUser(c *pine.Ctx) (auth.Claims, bool) {
	claims, ok := c.Locals(claimsKey).(auth.Claims)
	return claims, ok
}
