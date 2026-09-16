package deploy

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
	aesgrpc "github.com/aes-platform/aes/pkg/grpc"
	"github.com/aes-platform/aes/pkg/tlsutil"
)

// TestIntegrationMTLSServicesRoundTrip verifies gateway-style client →
// repository-style server mTLS (E08-AC-3). With AES_KIND_MTLS_REPOSITORY_ADDR
// set, dials a deployed repository in kind; otherwise runs an in-process smoke.
func TestIntegrationMTLSServicesRoundTrip(t *testing.T) {
	kindTestsEnabled(t)

	if addr := os.Getenv("AES_KIND_MTLS_REPOSITORY_ADDR"); addr != "" {
		roundTripDeployed(t, addr)
		return
	}
	roundTripLocal(t)
}

func roundTripDeployed(t *testing.T, addr string) {
	t.Helper()
	cfg := tlsutil.Config{
		CertFile: os.Getenv("AES_KIND_MTLS_CLIENT_CERT"),
		KeyFile:  os.Getenv("AES_KIND_MTLS_CLIENT_KEY"),
		CAFile:   os.Getenv("AES_KIND_MTLS_CA"),
	}
	if !cfg.Enabled() {
		t.Skip("set AES_KIND_MTLS_CLIENT_CERT/_KEY/_CA for deployed mTLS roundtrip")
	}
	creds, err := cfg.ClientCredentials("")
	if err != nil {
		t.Fatalf("client credentials: %v", err)
	}
	opts := append(aesgrpc.ClientOptions("repository", aesgrpc.DefaultRetryConfig()),
		grpc.WithTransportCredentials(creds))
	conn, err := grpc.NewClient(addr, opts...)
	if err != nil {
		t.Fatalf("dial repository: %v", err)
	}
	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{}); err != nil {
		t.Fatalf("health check over mTLS: %v", err)
	}
	_, err = repositoryv1.NewRepositoryServiceClient(conn).ListArtifacts(ctx, &repositoryv1.ListArtifactsRequest{})
	if err != nil {
		t.Fatalf("ListArtifacts over mTLS: %v", err)
	}
}

func roundTripLocal(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	ca, caKey, caPEM := newCA(t)
	server := issueLeaf(t, dir, "repository", ca, caKey, caPEM)
	gateway := issueLeaf(t, dir, "gateway", ca, caKey, caPEM)

	serverCreds, err := tlsutil.Config{
		CertFile: server.certFile,
		KeyFile:  server.keyFile,
		CAFile:   server.caFile,
	}.ServerCredentials()
	if err != nil {
		t.Fatalf("server credentials: %v", err)
	}

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := grpc.NewServer(grpc.Creds(serverCreds))
	repositoryv1.RegisterRepositoryServiceServer(srv, &stubRepository{})
	healthpb.RegisterHealthServer(srv, &stubHealth{})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	clientCreds, err := tlsutil.Config{
		CertFile: gateway.certFile,
		KeyFile:  gateway.keyFile,
		CAFile:   gateway.caFile,
	}.ClientCredentials("localhost")
	if err != nil {
		t.Fatalf("client credentials: %v", err)
	}
	opts := append(aesgrpc.ClientOptions("repository", aesgrpc.DefaultRetryConfig()),
		grpc.WithTransportCredentials(clientCreds))
	conn, err := grpc.NewClient(lis.Addr().String(), opts...)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := repositoryv1.NewRepositoryServiceClient(conn).ListArtifacts(ctx, &repositoryv1.ListArtifactsRequest{}); err != nil {
		t.Fatalf("ListArtifacts roundtrip: %v", err)
	}

	// Plaintext must be rejected by the mTLS server.
	if err := pingPlain(lis.Addr().String()); err == nil {
		t.Error("plaintext gRPC accepted by mTLS repository server")
	}
}

func pingPlain(addr string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_, err = healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	return err
}

type stubRepository struct {
	repositoryv1.UnimplementedRepositoryServiceServer
}

func (stubRepository) ListArtifacts(context.Context, *repositoryv1.ListArtifactsRequest) (*repositoryv1.ListArtifactsResponse, error) {
	return &repositoryv1.ListArtifactsResponse{}, nil
}

type stubHealth struct {
	healthpb.UnimplementedHealthServer
}

func (stubHealth) Check(context.Context, *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_SERVING}, nil
}

type mtlsCertKit struct {
	caFile, certFile, keyFile string
}

func newCA(t *testing.T) (*x509.Certificate, *ecdsa.PrivateKey, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "aes-test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert, key, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func issueLeaf(t *testing.T, dir, name string, ca *x509.Certificate, caKey *ecdsa.PrivateKey, caPEM []byte) mtlsCertKit {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		DNSNames:     []string{name, "localhost"},
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	kit := mtlsCertKit{
		caFile:   filepath.Join(dir, name+"-ca.pem"),
		certFile: filepath.Join(dir, name+"-cert.pem"),
		keyFile:  filepath.Join(dir, name+"-key.pem"),
	}
	writePEMFile(t, kit.caFile, caPEM)
	writePEMFile(t, kit.certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	writePEMFile(t, kit.keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
	return kit
}

func writePEMFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
