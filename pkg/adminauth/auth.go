// Package adminauth implements API-key and OIDC JWT authentication with RBAC
// for admin REST/gRPC surfaces (ADR-010, Wave 4).
package adminauth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Role is an RBAC role per ADR-010.
type Role string

const (
	RoleAgent    Role = "agent"
	RoleReviewer Role = "reviewer"
	RoleAdmin    Role = "admin"
)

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

// Covers reports whether holder satisfies required.
func (r Role) Covers(required Role) bool {
	return r.rank() >= required.rank() && r.rank() > 0
}

// Info is the authenticated principal.
type Info struct {
	Subject string
	Role    Role
}

type infoCtxKey struct{}

// FromContext returns auth info set by interceptors or HTTP middleware.
func FromContext(ctx context.Context) (Info, bool) {
	v, ok := ctx.Value(infoCtxKey{}).(Info)
	return v, ok && v.Role.rank() > 0
}

// Config wires API keys and optional OIDC validation.
type Config struct {
	APIKeys      string
	OIDCIssuer   string
	OIDCAudience string
	JWTSecret    []byte // optional dev HS256 instead of JWKS
	DevFallback  bool   // when true and no keys, use aes-dev-admin:admin
}

// Authenticator validates API keys and OIDC JWTs.
type Authenticator struct {
	keys         map[string]Role
	oidcEnabled  bool
	issuer       string
	audience     string
	keyFunc      jwt.Keyfunc
	jwtSecret    []byte
	devFallback  bool
	strictOIDC   bool // issuer+audience set → protected methods always require auth
}

// ParseAPIKeys parses comma-separated key:role pairs.
func ParseAPIKeys(raw string) map[string]Role {
	out := map[string]Role{}
	for _, pair := range strings.Split(raw, ",") {
		if k, r, ok := strings.Cut(strings.TrimSpace(pair), ":"); ok && k != "" {
			out[k] = Role(r)
		}
	}
	return out
}

// New builds an Authenticator. OIDC is enabled when issuer and audience are set.
func New(cfg Config) (*Authenticator, error) {
	keys := ParseAPIKeys(cfg.APIKeys)
	a := &Authenticator{
		keys:        keys,
		jwtSecret:   cfg.JWTSecret,
		devFallback: cfg.DevFallback,
		issuer:      strings.TrimSpace(cfg.OIDCIssuer),
		audience:    strings.TrimSpace(cfg.OIDCAudience),
	}
	if a.issuer != "" && a.audience != "" {
		a.oidcEnabled = true
		a.strictOIDC = true
		var err error
		if len(cfg.JWTSecret) > 0 {
			a.keyFunc = hmacKeyFunc(cfg.JWTSecret)
		} else {
			a.keyFunc, err = fetchJWKSKeyFunc(a.issuer)
			if err != nil {
				return nil, fmt.Errorf("oidc jwks: %w", err)
			}
		}
	}
	if len(keys) == 0 && a.devFallback {
		keys["aes-dev-admin"] = RoleAdmin
		a.keys = keys
	}
	return a, nil
}

// Enabled reports whether any auth mechanism is configured.
func (a *Authenticator) Enabled() bool {
	return a != nil && (a.oidcEnabled || len(a.keys) > 0)
}

// StrictOIDC reports whether OIDC issuer/audience are configured (staging/prod).
func (a *Authenticator) StrictOIDC() bool {
	return a != nil && a.strictOIDC
}

// Authenticate resolves a bearer credential to principal info.
func (a *Authenticator) Authenticate(credential string) (Info, error) {
	if credential == "" {
		return Info{}, fmt.Errorf("missing credential")
	}
	if looksLikeJWT(credential) {
		return a.authenticateJWT(credential)
	}
	if role, ok := a.keys[credential]; ok {
		return Info{Subject: "api-key:" + credential, Role: role}, nil
	}
	return Info{}, fmt.Errorf("invalid credentials")
}

// AuthenticateRequest reads Authorization or X-API-Key from an HTTP request.
func (a *Authenticator) AuthenticateRequest(r *http.Request) (Info, error) {
	return a.Authenticate(extractCredential(r))
}

func extractCredential(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return r.Header.Get("X-API-Key")
}

func looksLikeJWT(token string) bool {
	return strings.Count(token, ".") == 2
}

type oidcClaims struct {
	Role        string   `json:"role"`
	Groups      []string `json:"groups"`
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	jwt.RegisteredClaims
}

func (a *Authenticator) authenticateJWT(token string) (Info, error) {
	if len(a.jwtSecret) > 0 && !a.oidcEnabled {
		return a.authenticateHS256RoleJWT(token)
	}
	if !a.oidcEnabled {
		return Info{}, fmt.Errorf("oidc not configured")
	}
	var claims oidcClaims
	_, err := jwt.ParseWithClaims(token, &claims, a.keyFunc,
		jwt.WithIssuer(a.issuer),
		jwt.WithAudience(a.audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return Info{}, err
	}
	sub := claims.Subject
	if sub == "" {
		return Info{}, fmt.Errorf("token missing sub claim")
	}
	role := roleFromClaims(claims)
	if role.rank() == 0 {
		return Info{}, fmt.Errorf("token missing role claim")
	}
	return Info{Subject: sub, Role: role}, nil
}

func (a *Authenticator) authenticateHS256RoleJWT(token string) (Info, error) {
	var claims oidcClaims
	_, err := jwt.ParseWithClaims(token, &claims, a.keyFunc, jwt.WithExpirationRequired())
	if err != nil {
		return Info{}, err
	}
	role := Role(claims.Role)
	if role.rank() == 0 {
		return Info{}, fmt.Errorf("unknown role claim")
	}
	sub := claims.Subject
	if sub == "" {
		sub = "jwt"
	}
	return Info{Subject: sub, Role: role}, nil
}

func roleFromClaims(c oidcClaims) Role {
	if r := Role(c.Role); r.rank() > 0 {
		return r
	}
	best := Role("")
	for _, name := range append(c.RealmAccess.Roles, c.Groups...) {
		r := Role(strings.ToLower(strings.TrimSpace(name)))
		if r.rank() > best.rank() {
			best = r
		}
	}
	return best
}

func hmacKeyFunc(secret []byte) jwt.Keyfunc {
	return func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secret, nil
	}
}

type oidcDiscovery struct {
	JWKSURI string `json:"jwks_uri"`
}

type jwksDocument struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

func fetchJWKSKeyFunc(issuer string) (jwt.Keyfunc, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	discURL := strings.TrimRight(issuer, "/") + "/.well-known/openid-configuration"
	resp, err := client.Get(discURL) // #nosec G107 -- issuer from operator config
	if err != nil {
		return nil, fmt.Errorf("fetch discovery: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("discovery status %d", resp.StatusCode)
	}
	var disc oidcDiscovery
	if err := json.NewDecoder(resp.Body).Decode(&disc); err != nil {
		return nil, fmt.Errorf("decode discovery: %w", err)
	}
	if disc.JWKSURI == "" {
		return nil, fmt.Errorf("discovery missing jwks_uri")
	}
	jwksResp, err := client.Get(disc.JWKSURI) // #nosec G107
	if err != nil {
		return nil, fmt.Errorf("fetch jwks: %w", err)
	}
	defer func() { _ = jwksResp.Body.Close() }()
	body, err := io.ReadAll(jwksResp.Body)
	if err != nil {
		return nil, err
	}
	var doc jwksDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("decode jwks: %w", err)
	}
	keys := parseRSAKeys(doc.Keys)
	if len(keys) == 0 {
		return nil, fmt.Errorf("no RSA keys in jwks")
	}
	return jwksKeyFunc(keys), nil
}

func parseRSAKeys(jwks []jwkKey) map[string]*rsa.PublicKey {
	out := map[string]*rsa.PublicKey{}
	for _, k := range jwks {
		if k.Kty != "RSA" || k.N == "" || k.E == "" {
			continue
		}
		pub, err := rsaPublicKeyFromJWK(k.N, k.E)
		if err != nil {
			continue
		}
		out[k.Kid] = pub
		if _, ok := out[""]; !ok {
			out[""] = pub
		}
	}
	return out
}

func rsaPublicKeyFromJWK(nB64, eB64 string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nB64)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eB64)
	if err != nil {
		return nil, err
	}
	n := new(big.Int).SetBytes(nBytes)
	e := 0
	for _, b := range eBytes {
		e = e<<8 + int(b)
	}
	return &rsa.PublicKey{N: n, E: e}, nil
}

func jwksKeyFunc(keys map[string]*rsa.PublicKey) jwt.Keyfunc {
	var mu sync.RWMutex
	return func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		mu.RLock()
		defer mu.RUnlock()
		if kid, ok := t.Header["kid"].(string); ok {
			if key, found := keys[kid]; found {
				return key, nil
			}
		}
		if key, found := keys[""]; found {
			return key, nil
		}
		return nil, fmt.Errorf("unknown signing key")
	}
}

// MethodRule maps a gRPC method suffix to a minimum role.
type MethodRule struct {
	Suffix  string
	MinRole Role
}

// UnaryInterceptor enforces auth on matching gRPC methods when Enabled().
func (a *Authenticator) UnaryInterceptor(rules []MethodRule) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		rule, ok := matchMethodRule(info.FullMethod, rules)
		if !ok || !a.Enabled() {
			return handler(ctx, req)
		}
		cred, err := bearerFromMetadata(ctx)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}
		principal, err := a.Authenticate(cred)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		if !principal.Role.Covers(rule.MinRole) {
			return nil, status.Error(codes.PermissionDenied, "insufficient role")
		}
		ctx = context.WithValue(ctx, infoCtxKey{}, principal)
		return handler(ctx, req)
	}
}

func matchMethodRule(fullMethod string, rules []MethodRule) (MethodRule, bool) {
	for _, r := range rules {
		if strings.HasSuffix(fullMethod, r.Suffix) {
			return r, true
		}
	}
	return MethodRule{}, false
}

func bearerFromMetadata(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", fmt.Errorf("missing metadata")
	}
	for _, key := range []string{"authorization", "grpcgateway-authorization"} {
		if vals := md.Get(key); len(vals) > 0 {
			h := vals[0]
			if strings.HasPrefix(strings.ToLower(h), "bearer ") {
				return strings.TrimSpace(h[7:]), nil
			}
			return strings.TrimSpace(h), nil
		}
	}
	return "", fmt.Errorf("missing authorization header")
}

// HTTPMiddleware enforces auth on HTTP handlers (REST admin APIs).
func (a *Authenticator) HTTPMiddleware(minRole Role, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.Enabled() {
			next.ServeHTTP(w, r)
			return
		}
		principal, err := a.AuthenticateRequest(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if !principal.Role.Covers(minRole) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		ctx := context.WithValue(r.Context(), infoCtxKey{}, principal)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ValidationGRPCRules returns default validation service method rules.
func ValidationGRPCRules() []MethodRule {
	return []MethodRule{
		{Suffix: "SubmitVerdict", MinRole: RoleReviewer},
		{Suffix: "TransitionArtifactStatus", MinRole: RoleAdmin},
		{Suffix: "UpdateArtifactOntologyRefs", MinRole: RoleAdmin},
		{Suffix: "ListPendingReviews", MinRole: RoleReviewer},
		{Suffix: "GetReviewCard", MinRole: RoleReviewer},
	}
}

// OntologyMutationRules returns gRPC rules for ontology write RPCs (admin only).
func OntologyMutationRules() []MethodRule {
	return []MethodRule{
		{Suffix: "CreateEntityType", MinRole: RoleAdmin},
		{Suffix: "UpdateEntityType", MinRole: RoleAdmin},
		{Suffix: "DeleteEntityType", MinRole: RoleAdmin},
		{Suffix: "CreateRelation", MinRole: RoleAdmin},
		{Suffix: "DeleteRelation", MinRole: RoleAdmin},
	}
}

// NewFromHMAC is a test/dev helper using HS256 OIDC validation.
func NewFromHMAC(issuer, audience string, secret []byte, apiKeys string) (*Authenticator, error) {
	return New(Config{
		APIKeys:      apiKeys,
		OIDCIssuer:   issuer,
		OIDCAudience: audience,
		JWTSecret:    secret,
	})
}
