package middlewares

import (
	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

// RequirePrivilege gates a route group behind a single privilege string.
// super_admin bypasses the check; extensions check their JWT-embedded
// privilege list inline (no DB round-trip); regular users go through the
// live RBAC checker, so grants/revokes take effect without a restart. Must
// be chained after Authenticate so claims are present.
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

			if claims.IsExtension() {
				for _, p := range claims.Privileges {
					if p == privilege {
						return next(c)
					}
				}
				logger.Error("rbac: extension forbidden: " + privilege)
				return apierr.Error(c, apierr.CodeForbidden)
			}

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
