package adminauth

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func signOIDCToken(t *testing.T, secret []byte, issuer, audience, sub, role string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss":  issuer,
		"aud":  audience,
		"sub":  sub,
		"role": role,
		"exp":  time.Now().Add(time.Hour).Unix(),
	})
	s, err := token.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAdminOIDCEnforcement(t *testing.T) {
	const issuer = "https://idp.staging.aes.local/realms/aes"
	const audience = "aes-platform"
	secret := []byte("staging-test-secret")

	auth, err := NewFromHMAC(issuer, audience, secret, "legacy-admin:admin")
	if err != nil {
		t.Fatal(err)
	}
	if !auth.StrictOIDC() {
		t.Fatal("expected strict OIDC when issuer/audience configured")
	}

	interceptor := auth.UnaryInterceptor(OntologyMutationRules())

	adminToken := signOIDCToken(t, secret, issuer, audience, "admin-user-1", "admin")
	reviewerToken := signOIDCToken(t, secret, issuer, audience, "reviewer-1", "reviewer")

	t.Run("missing token rejected", func(t *testing.T) {
		_, err := interceptor(context.Background(), nil,
			&grpc.UnaryServerInfo{FullMethod: "/ontology.v1.OntologyService/CreateEntityType"},
			func(context.Context, any) (any, error) { return nil, nil })
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("err = %v, want Unauthenticated", err)
		}
	})

	t.Run("reviewer cannot mutate ontology", func(t *testing.T) {
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+reviewerToken))
		_, err := interceptor(ctx, nil,
			&grpc.UnaryServerInfo{FullMethod: "/ontology.v1.OntologyService/CreateEntityType"},
			func(context.Context, any) (any, error) { return nil, nil })
		if status.Code(err) != codes.PermissionDenied {
			t.Fatalf("err = %v, want PermissionDenied", err)
		}
	})

	t.Run("admin OIDC token allowed", func(t *testing.T) {
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+adminToken))
		called := false
		_, err := interceptor(ctx, nil,
			&grpc.UnaryServerInfo{FullMethod: "/ontology.v1.OntologyService/CreateEntityType"},
			func(ctx context.Context, _ any) (any, error) {
				called = true
				info, ok := FromContext(ctx)
				if !ok || info.Subject != "admin-user-1" || info.Role != RoleAdmin {
					t.Errorf("context info = %+v, ok=%v", info, ok)
				}
				return nil, nil
			})
		if err != nil || !called {
			t.Fatalf("interceptor failed: called=%v err=%v", called, err)
		}
	})

	t.Run("admin API key allowed", func(t *testing.T) {
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer legacy-admin"))
		called := false
		_, err := interceptor(ctx, nil,
			&grpc.UnaryServerInfo{FullMethod: "/ontology.v1.OntologyService/DeleteEntityType"},
			func(ctx context.Context, _ any) (any, error) {
				called = true
				info, ok := FromContext(ctx)
				if !ok || info.Role != RoleAdmin {
					t.Errorf("context info = %+v", info)
				}
				return nil, nil
			})
		if err != nil || !called {
			t.Fatalf("api key auth failed: called=%v err=%v", called, err)
		}
	})

	t.Run("read RPC not protected", func(t *testing.T) {
		called := false
		_, err := interceptor(context.Background(), nil,
			&grpc.UnaryServerInfo{FullMethod: "/ontology.v1.OntologyService/ListEntityTypes"},
			func(context.Context, any) (any, error) {
				called = true
				return nil, nil
			})
		if err != nil || !called {
			t.Fatalf("read should pass without auth: called=%v err=%v", called, err)
		}
	})
}

func TestValidationOIDCRules(t *testing.T) {
	const issuer = "https://idp.test/realms/aes"
	const audience = "aes-validation"
	secret := []byte("test-secret")
	auth, err := NewFromHMAC(issuer, audience, secret, "")
	if err != nil {
		t.Fatal(err)
	}
	interceptor := auth.UnaryInterceptor(ValidationGRPCRules())
	reviewerToken := signOIDCToken(t, secret, issuer, audience, "rev-1", "reviewer")
	adminToken := signOIDCToken(t, secret, issuer, audience, "adm-1", "admin")

	ctxReviewer := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+reviewerToken))
	called := false
	_, err = interceptor(ctxReviewer, nil,
		&grpc.UnaryServerInfo{FullMethod: "/validation.v1.ValidationService/SubmitVerdict"},
		func(context.Context, any) (any, error) {
			called = true
			return nil, nil
		})
	if err != nil || !called {
		t.Fatalf("reviewer verdict: called=%v err=%v", called, err)
	}

	ctxAdmin := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+adminToken))
	_, err = interceptor(ctxAdmin, nil,
		&grpc.UnaryServerInfo{FullMethod: "/validation.v1.ValidationService/TransitionArtifactStatus"},
		func(context.Context, any) (any, error) { return nil, nil })
	if err != nil {
		t.Fatalf("admin transition: %v", err)
	}

	_, err = interceptor(ctxReviewer, nil,
		&grpc.UnaryServerInfo{FullMethod: "/validation.v1.ValidationService/TransitionArtifactStatus"},
		func(context.Context, any) (any, error) { return nil, nil })
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("reviewer transition err = %v, want PermissionDenied", err)
	}
}

func TestHTTPMiddleware(t *testing.T) {
	auth, err := New(Config{APIKeys: "k:reviewer", DevFallback: false})
	if err != nil {
		t.Fatal(err)
	}
	next := auth.HTTPMiddleware(RoleReviewer, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	rec := &recordingResponseWriter{}
	next.ServeHTTP(rec, req)
	if rec.code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.code)
	}

	req.Header.Set("Authorization", "Bearer k")
	rec = &recordingResponseWriter{}
	next.ServeHTTP(rec, req)
	if rec.code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.code)
	}
}

func TestJWKSHelpers(t *testing.T) {
	if _, err := rsaPublicKeyFromJWK("!!!", "AQAB"); err == nil {
		t.Fatal("expected decode error")
	}
	keys := parseRSAKeys([]jwkKey{{Kty: "oct", Kid: "skip"}})
	if len(keys) != 0 {
		t.Fatalf("unexpected keys: %v", keys)
	}
}

type recordingResponseWriter struct {
	code int
}

func (r *recordingResponseWriter) Header() http.Header { return http.Header{} }
func (r *recordingResponseWriter) Write([]byte) (int, error) { return 0, nil }
func (r *recordingResponseWriter) WriteHeader(code int)    { r.code = code }
