package tlsutil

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
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// certKit writes a CA plus a leaf cert/key signed by it into dir.
type certKit struct {
	caFile, certFile, keyFile string
}

func newCA(t *testing.T) (*x509.Certificate, *ecdsa.PrivateKey, []byte) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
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
	cert, _ := x509.ParseCertificate(der)
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return cert, key, pemBytes
}

func issueLeaf(t *testing.T, dir, name string, ca *x509.Certificate, caKey *ecdsa.PrivateKey, caPEM []byte) certKit {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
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
	keyDER, _ := x509.MarshalECPrivateKey(key)

	kit := certKit{
		caFile:   filepath.Join(dir, name+"-ca.pem"),
		certFile: filepath.Join(dir, name+"-cert.pem"),
		keyFile:  filepath.Join(dir, name+"-key.pem"),
	}
	writePEM(t, kit.caFile, "CERTIFICATE", nil, caPEM)
	writePEM(t, kit.certFile, "CERTIFICATE", der, nil)
	writePEM(t, kit.keyFile, "EC PRIVATE KEY", keyDER, nil)
	return kit
}

func writePEM(t *testing.T, path, blockType string, der, raw []byte) {
	t.Helper()
	data := raw
	if data == nil {
		data = pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: der})
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func startMTLSServer(t *testing.T, kit certKit) string {
	t.Helper()
	creds, err := Config{CertFile: kit.certFile, KeyFile: kit.keyFile, CAFile: kit.caFile}.ServerCredentials()
	if err != nil {
		t.Fatal(err)
	}
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer(grpc.Creds(creds))
	healthpb.RegisterHealthServer(srv, health.NewServer())
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

func ping(addr string, opt grpc.DialOption) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := grpc.NewClient(addr, opt)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_, err = healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	return err
}

func TestMTLSConnectionAccepted(t *testing.T) {
	dir := t.TempDir()
	ca, caKey, caPEM := newCA(t)
	server := issueLeaf(t, dir, "server", ca, caKey, caPEM)
	client := issueLeaf(t, dir, "client", ca, caKey, caPEM)

	addr := startMTLSServer(t, server)
	creds, err := Config{CertFile: client.certFile, KeyFile: client.keyFile, CAFile: client.caFile}.
		ClientCredentials("localhost")
	if err != nil {
		t.Fatal(err)
	}
	if err := ping(addr, grpc.WithTransportCredentials(creds)); err != nil {
		t.Errorf("mTLS handshake failed: %v", err)
	}
}

func TestMTLSWithoutCertFails(t *testing.T) {
	dir := t.TempDir()
	ca, caKey, caPEM := newCA(t)
	server := issueLeaf(t, dir, "server", ca, caKey, caPEM)

	addr := startMTLSServer(t, server)
	if err := ping(addr, grpc.WithTransportCredentials(insecure.NewCredentials())); err == nil {
		t.Error("plaintext connection accepted by mTLS server")
	}
}

func TestMTLSConnectionRejectedForForeignCA(t *testing.T) {
	dir := t.TempDir()
	ca, caKey, caPEM := newCA(t)
	server := issueLeaf(t, dir, "server", ca, caKey, caPEM)

	// Client cert from a different CA must be rejected by the server.
	ca2, ca2Key, ca2PEM := newCA(t)
	rogue := issueLeaf(t, dir, "rogue", ca2, ca2Key, ca2PEM)
	// Rogue trusts the real server CA so the failure is client-cert side.
	rogueCfg := Config{CertFile: rogue.certFile, KeyFile: rogue.keyFile, CAFile: server.caFile}

	addr := startMTLSServer(t, server)
	creds, err := rogueCfg.ClientCredentials("localhost")
	if err != nil {
		t.Fatal(err)
	}
	if err := ping(addr, grpc.WithTransportCredentials(creds)); err == nil {
		t.Error("client certificate from foreign CA accepted")
	}
}

func TestConfigEnabled(t *testing.T) {
	if (Config{}).Enabled() {
		t.Error("empty config reports enabled")
	}
	if !(Config{CertFile: "a", KeyFile: "b", CAFile: "c"}).Enabled() {
		t.Error("full config reports disabled")
	}
}
