package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// CookieName is shared between the admin module (which sets it on login) and
// the Authenticate middleware (which reads it as a fallback to the
// Authorization header). One constant, not a magic string duplicated in two
// packages.
const CookieName = "tabibu_token"

// Claims identifies the caller of an authenticated request.
//
// IsSuperAdmin is resolved once at login by comparing the authenticated user's
// email against the configured AUTH_SUPER_ADMIN_EMAIL (not a DB column) and
// baked into the token — this avoids a DB hit on every request. If the
// configured email changes mid-session, an already-issued token keeps its
// stale IsSuperAdmin value until it expires (bounded by the token TTL).
type Claims struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	RoleID       int    `json:"role_id"`
	IsSuperAdmin bool   `json:"is_super_admin"`
	jwt.RegisteredClaims
}

func GenerateToken(claims Claims, secret string, ttl time.Duration) (string, error) {
	claims.RegisteredClaims = jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("auth: generate token: %w", err)
	}
	return signed, nil
}

func ParseToken(tokenStr, secret string) (Claims, error) {
	var claims Claims
	token, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return Claims{}, fmt.Errorf("auth: parse token: %w", err)
	}
	return claims, nil
}
