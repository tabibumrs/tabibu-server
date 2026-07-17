package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// CookieName is shared between the admin module (which sets it on login) and
// the Authenticate middleware (which reads it as a fallback to the
// Authorization header). One constant, not a magic string duplicated in two
// packages.
const CookieName = "tabibu_token"

// SystemUserID is the sentinel UserID placed in tokens issued to extensions.
// It is a nil UUID — structurally valid, never assigned to a real person.
// RequirePrivilege detects it to choose inline-privilege checking over the DB
// RBAC checker, and proxy handlers use it to verify a token is an extension token.
const SystemUserID = "00000000-0000-0000-0000-000000000000"

// Claims identifies the caller of an authenticated request.
//
// For human users: UserID, PersonID, RoleID, IsSuperAdmin are set; Privileges is nil.
// PersonID is the identifier notification/realtime delivery is keyed by (distinct
// from UserID — see users.person_id) — carried on the token so WebSocket connections
// can register under it without an extra DB lookup at connect time.
// For extensions:  UserID = SystemUserID, RoleID = 0, IsSuperAdmin = false,
//
//	Privileges holds the extension's allowed privilege strings,
//	and RegisteredClaims.Subject holds the extension name.
//
// IsSuperAdmin is resolved once at login by comparing the authenticated user's
// email against the configured AUTH_SUPER_ADMIN_EMAIL (not a DB column) and
// baked into the token — this avoids a DB hit on every request. If the
// configured email changes mid-session, an already-issued token keeps its
// stale IsSuperAdmin value until it expires (bounded by the token TTL).
type Claims struct {
	UserID       string   `json:"user_id"`
	PersonID     string   `json:"person_id,omitempty"`
	Email        string   `json:"email"`
	RoleID       int      `json:"role_id"`
	DepartmentID int64    `json:"department_id"`
	IsSuperAdmin bool     `json:"is_super_admin"`
	Privileges   []string `json:"privileges,omitempty"`
	jwt.RegisteredClaims
}

// IsExtension returns true when the token was issued to an extension rather
// than a human user. Callers should not inspect UserID directly.
func (c Claims) IsExtension() bool {
	return c.UserID == SystemUserID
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

// GenerateExtensionToken issues a standard Claims token for an extension.
// UserID = SystemUserID, IsSuperAdmin = false, Subject = extension name.
func GenerateExtensionToken(name string, privileges []string, secret string, ttl time.Duration) (string, error) {
	claims := Claims{
		UserID:       SystemUserID,
		IsSuperAdmin: false,
		Privileges:   privileges,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   name,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("auth: generate extension token: %w", err)
	}
	return signed, nil
}

// ParseExtensionToken parses a token and verifies it was issued to an extension
// (UserID == SystemUserID). Returns the full Claims so callers can read Subject
// (extension name) and Privileges.
func ParseExtensionToken(tokenStr, secret string) (Claims, error) {
	claims, err := ParseToken(tokenStr, secret)
	if err != nil {
		return Claims{}, err
	}
	if !claims.IsExtension() {
		return Claims{}, fmt.Errorf("auth: token is not an extension token")
	}
	return claims, nil
}

// GenerateExtSecret creates a cryptographically random 32-byte secret for
// signing extension WebView JWTs. Call once at supervisor startup — the same
// secret is used for the lifetime of the server process. It is never written
// to disk or config; extensions receive it via EXT_JWT_SECRET in their env.
func GenerateExtSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("auth: generate ext secret: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
