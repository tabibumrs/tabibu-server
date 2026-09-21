package middlewares

import (
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
)

// AuthenticateAPIKey validates Authorization: Bearer <key> against the
// config's active API keys — held by pointer so hot-reloaded
// additions/revocations apply without a restart. An optional
// extKeyValidator (e.g. runtime.ValidateExtAPIKey) checks per-spawn
// extension keys not stored in the config file. On success it sets
// auth.Claims{IsSuperAdmin: true}, so API key callers bypass
// RequirePrivilege like the super_admin JWT path.
func AuthenticateAPIKey(keys *[]config.APIKeyEntry, extKeyValidator ...func(string) bool) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			raw := c.Header("Authorization")
			if raw == "" {
				logger.Error("api-key auth: missing Authorization header")
				return apierr.Error(c, apierr.CodeMissingAPIKey)
			}
			key := strings.TrimPrefix(raw, "Bearer ")
			if key == "" || key == raw {
				logger.Error("api-key auth: malformed Authorization header")
				return apierr.Error(c, apierr.CodeMalformedAuthHeader)
			}

			valid := isValidAPIKey(key, keys)
			if !valid {
				for _, fn := range extKeyValidator {
					if fn(key) {
						valid = true
						break
					}
				}
			}
			if !valid {
				logger.Error("api-key auth: invalid API key")
				return apierr.Error(c, apierr.CodeInvalidAPIKey)
			}

			// Set super_admin claims so existing RequirePrivilege and
			// CanAccessResource middleware bypass their checks naturally.
			c.Locals(claimsKey, auth.Claims{
				UserID:       auth.SystemUserID,
				DepartmentID: 1,
				RoleID:       1,
				IsSuperAdmin: true,
			})
			return next(c)
		}
	}
}

func isValidAPIKey(key string, keys *[]config.APIKeyEntry) bool {
	if keys == nil {
		return false
	}
	for _, entry := range *keys {
		if entry.Key != "" && entry.Key == key {
			return true
		}
	}
	return false
}
