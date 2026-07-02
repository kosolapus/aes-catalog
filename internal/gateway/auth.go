package gateway

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// Role is an RBAC role per ADR-010.
type Role string

const (
	RoleAgent    Role = "agent"
	RoleReviewer Role = "reviewer"
	RoleAdmin    Role = "admin"
)

// rank orders roles for the coverage hierarchy admin > reviewer > agent.
func (r Role) rank() int {
	switch r {
	case RoleAdmin:
		return 3
	case RoleReviewer:
		return 2
	case RoleAgent:
		return 1
	default:
		return 0
	}
}

// covers reports whether holder satisfies required.
func (r Role) covers(required Role) bool {
	return r.rank() >= required.rank() && r.rank() > 0
}

// Auth validates static API keys or signed JWTs and enforces roles
// (ADR-010: Bearer JWT with role claim, API keys for service accounts).
type Auth struct {
	keys      map[string]Role
	jwtSecret []byte
}

// NewAuth builds an authenticator from an api-key -> role map.
func NewAuth(keys map[string]Role) *Auth {
	return &Auth{keys: keys}
}

// WithJWTSecret enables HS256 JWT validation for Bearer tokens.
func (a *Auth) WithJWTSecret(secret []byte) *Auth {
	a.jwtSecret = secret
	return a
}

type roleCtxKey struct{}

// RoleFromContext returns the authenticated role, if any.
func RoleFromContext(ctx context.Context) (Role, bool) {
	r, ok := ctx.Value(roleCtxKey{}).(Role)
	return r, ok
}

func extractKey(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return r.Header.Get("X-API-Key")
}

// looksLikeJWT distinguishes a JWS compact token from an opaque API key.
func looksLikeJWT(token string) bool {
	return strings.Count(token, ".") == 2
}

type aesClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// validateJWT checks signature, expiry and the role claim.
func (a *Auth) validateJWT(token string) (Role, error) {
	if len(a.jwtSecret) == 0 {
		return "", fmt.Errorf("jwt auth not configured")
	}
	var claims aesClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return a.jwtSecret, nil
	}, jwt.WithExpirationRequired())
	if err != nil {
		return "", err
	}
	role := Role(claims.Role)
	if role.rank() == 0 {
		return "", fmt.Errorf("unknown role claim %q", claims.Role)
	}
	return role, nil
}

// resolve authenticates the credential to a role.
func (a *Auth) resolve(credential string) (Role, error) {
	if looksLikeJWT(credential) {
		return a.validateJWT(credential)
	}
	if role, ok := a.keys[credential]; ok {
		return role, nil
	}
	return "", fmt.Errorf("invalid API key")
}

// Middleware rejects requests without a valid credential (401) or with an
// insufficient role (403).
func (a *Auth) Middleware(required Role, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		credential := extractKey(r)
		if credential == "" {
			http.Error(w, "missing API key", http.StatusUnauthorized)
			return
		}
		role, err := a.resolve(credential)
		if err != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		if !role.covers(required) {
			http.Error(w, "insufficient role", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), roleCtxKey{}, role)))
	})
}
