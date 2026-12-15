package middlewares

import (
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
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
				return apierr.Error(c, apierr.CodeMissingToken)
			}
			claims, err := auth.ParseToken(tokenStr, secret)
			if err != nil {
				logger.Error("auth: invalid token")
				return apierr.Error(c, apierr.CodeInvalidToken)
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

// TokenFromQuery lets a route also take its bearer token as ?token= — for
// requests a browser makes on its own, which can't carry an Authorization
// header (an <img src>, a WebSocket handshake). Chain it before Authenticate;
// an explicit header still wins.
func TokenFromQuery() pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			if c.Header("Authorization") == "" {
				if t := c.Query("token"); t != "" {
					c.Request.Header.Set("Authorization", "Bearer "+t)
				}
			}
			return next(c)
		}
	}
}
