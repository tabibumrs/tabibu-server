package middlewares

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
)

// RequirePrivilege gates a route group behind a single privilege string.
// super_admin bypasses the check entirely; everyone else is evaluated live
// against the checker, so privilege grants/revokes take effect immediately
// with no restart. Must be chained after Authenticate so claims are present.
func RequirePrivilege(checker module.RBACChecker, privilege string) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			claims, ok := CurrentUser(c)
			if !ok {
				return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "unauthenticated"})
			}
			if claims.IsSuperAdmin {
				return next(c)
			}
			allowed, err := checker.HasPrivilege(c.Context(), claims.RoleID, privilege)
			if err != nil {
				return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
			}
			if !allowed {
				return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "forbidden"})
			}
			return next(c)
		}
	}
}
