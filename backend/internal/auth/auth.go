package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const SessionCookieName = "tes_casn_session"

const (
	RoleSuperAdmin = "superadmin"
	RoleUser       = "user"
)

const (
	RoleIDSuperAdmin uint8 = 1
	RoleIDUser       uint8 = 2
)

type contextKey string

const userContextKey contextKey = "auth_user"

// RoleIDByCode maps a role code to its primary key in the roles table.
func RoleIDByCode(role string) (uint8, bool) {
	switch role {
	case RoleSuperAdmin:
		return RoleIDSuperAdmin, true
	case RoleUser:
		return RoleIDUser, true
	default:
		return 0, false
	}
}

// IsValidRole checks whether a role string is one of the allowed application roles.
func IsValidRole(role string) bool {
	_, ok := RoleIDByCode(role)
	return ok
}

// IsSuperAdminRole checks whether a role has full management access.
func IsSuperAdminRole(role string) bool {
	return role == RoleSuperAdmin
}

// User represents a safe, public-facing authenticated user object (no password hash).
type User struct {
	ID                    string     `json:"id"`
	Name                  string     `json:"name"`
	Email                 string     `json:"email"`
	AvatarURL             *string    `json:"avatar_url"`
	RoleID                uint8      `json:"role_id"`
	Role                  string     `json:"role"`
	OnboardingCompletedAt *time.Time `json:"onboarding_completed_at"`
	CreatedAt             time.Time  `json:"created_at"`
}

// HashPassword hashes a plaintext password using bcrypt.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword compares a plaintext password with a bcrypt hash.
func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// NewOpaqueToken generates a cryptographically random 32-byte hex token.
func NewOpaqueToken() (raw string, tokenHash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = hex.EncodeToString(buf)
	return raw, HashToken(raw), nil
}

// HashToken returns the SHA-256 hex hash of a session token (stored in DB instead of raw token).
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// NewID generates a random UUID-like hex identifier (128-bit entropy).
func NewID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	h := hex.EncodeToString(buf)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32], nil
}

// SetSessionCookie writes an HttpOnly SameSite=Lax session cookie.
func SetSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie expires the session cookie immediately.
func ClearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ReadSessionToken extracts the session token from cookie.
func ReadSessionToken(r *http.Request) string {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// WithUser attaches an authenticated user to request context.
func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// UserFromContext retrieves the authenticated user from request context.
func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userContextKey).(User)
	return u, ok
}
