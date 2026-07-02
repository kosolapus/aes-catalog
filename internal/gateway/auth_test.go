package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func authedHandler(t *testing.T, auth *Auth, requiredRole Role) http.Handler {
	t.Helper()
	return auth.Middleware(requiredRole, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func newTestAuth() *Auth {
	return NewAuth(map[string]Role{
		"agent-key-1": RoleAgent,
		"admin-key-1": RoleAdmin,
	})
}

func TestAuthValidKey(t *testing.T) {
	h := authedHandler(t, newTestAuth(), RoleAgent)

	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer agent-key-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestAuthMissingKey(t *testing.T) {
	h := authedHandler(t, newTestAuth(), RoleAgent)

	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestAuthInvalidKey(t *testing.T) {
	h := authedHandler(t, newTestAuth(), RoleAgent)

	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer wrong-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestRBACAgentCannotAccessAdmin(t *testing.T) {
	h := authedHandler(t, newTestAuth(), RoleAdmin)

	req := httptest.NewRequest(http.MethodPost, "/admin", nil)
	req.Header.Set("Authorization", "Bearer agent-key-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestRBACAdminAccessesAgentEndpoints(t *testing.T) {
	h := authedHandler(t, newTestAuth(), RoleAgent)

	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer admin-key-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 (admin covers agent)", rec.Code)
	}
}

func TestAuthXAPIKeyHeaderSupported(t *testing.T) {
	h := authedHandler(t, newTestAuth(), RoleAgent)

	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("X-API-Key", "agent-key-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

var testJWTSecret = []byte("test-secret-please-rotate")

func signJWT(t *testing.T, role string, expiresIn time.Duration) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"role": role,
		"sub":  "agent-42",
		"exp":  time.Now().Add(expiresIn).Unix(),
	})
	s, err := token.SignedString(testJWTSecret)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func newJWTAuth() *Auth {
	return NewAuth(map[string]Role{"agent-key-1": RoleAgent}).WithJWTSecret(testJWTSecret)
}

func jwtRequest(t *testing.T, h http.Handler, token string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestAuthValidJWT(t *testing.T) {
	h := authedHandler(t, newJWTAuth(), RoleAgent)
	if code := jwtRequest(t, h, signJWT(t, "agent", time.Hour)); code != http.StatusOK {
		t.Errorf("status = %d, want 200", code)
	}
}

// TestAuthExpiredJWT covers C9: expired tokens must be rejected.
func TestAuthExpiredJWT(t *testing.T) {
	h := authedHandler(t, newJWTAuth(), RoleAgent)
	if code := jwtRequest(t, h, signJWT(t, "agent", -time.Hour)); code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401 for expired token", code)
	}
}

func TestAuthJWTWrongSignature(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"role": "admin",
		"exp":  time.Now().Add(time.Hour).Unix(),
	})
	s, _ := token.SignedString([]byte("attacker-secret"))

	h := authedHandler(t, newJWTAuth(), RoleAgent)
	if code := jwtRequest(t, h, s); code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401 for forged signature", code)
	}
}

func TestAuthJWTWithoutExpiry(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"role": "agent"})
	s, _ := token.SignedString(testJWTSecret)

	h := authedHandler(t, newJWTAuth(), RoleAgent)
	if code := jwtRequest(t, h, s); code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401 for token without exp", code)
	}
}

func TestAuthJWTUnknownRole(t *testing.T) {
	h := authedHandler(t, newJWTAuth(), RoleAgent)
	if code := jwtRequest(t, h, signJWT(t, "superuser", time.Hour)); code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401 for unknown role claim", code)
	}
}

func TestAuthJWTNotConfigured(t *testing.T) {
	// JWT-shaped token against key-only auth must not be treated as a key.
	h := authedHandler(t, newTestAuth(), RoleAgent)
	if code := jwtRequest(t, h, signJWT(t, "agent", time.Hour)); code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401 when JWT auth is not configured", code)
	}
}

// TestRBACReviewer covers C9: the reviewer role sits between agent and
// admin (ADR-010).
func TestRBACReviewer(t *testing.T) {
	auth := NewAuth(map[string]Role{"reviewer-key": RoleReviewer}).WithJWTSecret(testJWTSecret)

	cases := []struct {
		name     string
		required Role
		token    string
		want     int
	}{
		{"reviewer key covers agent endpoint", RoleAgent, "reviewer-key", http.StatusOK},
		{"reviewer key covers reviewer endpoint", RoleReviewer, "reviewer-key", http.StatusOK},
		{"reviewer key cannot access admin", RoleAdmin, "reviewer-key", http.StatusForbidden},
		{"reviewer jwt covers reviewer endpoint", RoleReviewer, signJWT(t, "reviewer", time.Hour), http.StatusOK},
		{"agent jwt cannot access reviewer endpoint", RoleReviewer, signJWT(t, "agent", time.Hour), http.StatusForbidden},
		{"admin jwt covers reviewer endpoint", RoleReviewer, signJWT(t, "admin", time.Hour), http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := authedHandler(t, auth, tc.required)
			if code := jwtRequest(t, h, tc.token); code != tc.want {
				t.Errorf("status = %d, want %d", code, tc.want)
			}
		})
	}
}
