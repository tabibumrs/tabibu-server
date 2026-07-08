package middlewares

import (
	"net/http"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
)

// AuthenticateAPIKey validates the Authorization: Bearer <key> header against
// the list of active API keys from the config. The pointer is held by reference
// so hot-reloaded key additions and revocations take effect on the next request
// without a server restart.
//
// An optional extKeyValidator (e.g. runtime.ValidateExtAPIKey) is checked after
// static keys, allowing per-spawn extension API keys to authenticate without
// being stored in the config file.
//
// On success it sets auth.Claims{IsSuperAdmin: true} in Ctx.Locals — API key
// callers are treated as trusted operators, which lets them bypass RequirePrivilege
// checks exactly like the super_admin JWT path does.
func AuthenticateAPIKey(keys *[]config.APIKeyEntry, extKeyValidator ...func(string) bool) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			raw := c.Header("Authorization")
			if raw == "" {
				logger.Error("api-key auth: missing Authorization header")
				return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "missing API key"})
			}
			key := strings.TrimPrefix(raw, "Bearer ")
			if key == "" || key == raw {
				logger.Error("api-key auth: malformed Authorization header")
				return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "malformed Authorization header"})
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
				return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "invalid API key"})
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
