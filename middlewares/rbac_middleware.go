package middlewares

import (
	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/apierr"
)

// RequirePrivilege gates a route group behind a single privilege string.
// super_admin bypasses the check entirely.
//
// For extensions (UserID == auth.SystemUserID), privileges are embedded in the
// JWT itself — the inline list is checked directly, with no DB round-trip.
//
// For regular users the live RBAC checker is used, so privilege grants/revokes
// take effect immediately with no restart.
//
// Must be chained after Authenticate so claims are present.
func RequirePrivilege(checker module.RBACChecker, privilege string) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			claims, ok := CurrentUser(c)
			if !ok {
				logger.Error("rbac: unauthenticated")
				return apierr.Error(c, apierr.CodeUnauthenticated)
			}
			if claims.IsSuperAdmin {
				return next(c)
			}

			// Extension tokens carry their privileges inline — no DB checker needed.
			if claims.IsExtension() {
				for _, p := range claims.Privileges {
					if p == privilege {
						return next(c)
					}
				}
				logger.Error("rbac: extension forbidden: " + privilege)
				return apierr.Error(c, apierr.CodeForbidden)
			}

			// Regular user — consult the live RBAC store.
			allowed, err := checker.HasPrivilege(c.Context(), claims.RoleID, privilege)
			if err != nil {
				return apierr.Error(c, apierr.CodeInternal, err)
			}
			if !allowed {
				logger.Error("rbac: forbidden")
				return apierr.Error(c, apierr.CodeForbidden)
			}
			return next(c)
		}
	}
}
