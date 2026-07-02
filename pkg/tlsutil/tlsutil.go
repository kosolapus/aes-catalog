// Package tlsutil loads mutual-TLS credentials for gRPC servers and
// clients (E08-F02-T01, ADR-010). Certificates are provisioned externally
// (cert-manager in Kubernetes, files in compose); services enable mTLS by
// setting AES_<SVC>_TLS_CERT / _TLS_KEY / _TLS_CA.
package tlsutil

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"google.golang.org/grpc/credentials"
)

// Config points at PEM files on disk.
type Config struct {
	CertFile string // server or client certificate
	KeyFile  string // private key
	CAFile   string // CA bundle used to verify the peer
}

// Getter is the config surface needed to read TLS settings;
// *config.Config implements it.
type Getter interface {
	String(key, def string) string
}

// FromConfig reads tls_cert / tls_key / tls_ca keys
// (AES_<SVC>_TLS_CERT etc.).
func FromConfig(cfg Getter) Config {
	return Config{
		CertFile: cfg.String("tls_cert", ""),
		KeyFile:  cfg.String("tls_key", ""),
		CAFile:   cfg.String("tls_ca", ""),
	}
}

// Enabled reports whether mTLS is configured.
func (c Config) Enabled() bool {
	return c.CertFile != "" && c.KeyFile != "" && c.CAFile != ""
}

func (c Config) load() (tls.Certificate, *x509.CertPool, error) {
	cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
	if err != nil {
		return tls.Certificate{}, nil, fmt.Errorf("load key pair: %w", err)
	}
	caPEM, err := os.ReadFile(c.CAFile)
	if err != nil {
		return tls.Certificate{}, nil, fmt.Errorf("read CA: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return tls.Certificate{}, nil, fmt.Errorf("no certificates in CA file %s", c.CAFile)
	}
	return cert, pool, nil
}

// ServerCredentials builds gRPC server credentials that require and verify
// client certificates.
func (c Config) ServerCredentials() (credentials.TransportCredentials, error) {
	cert, pool, err := c.load()
	if err != nil {
		return nil, err
	}
	return credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
		MinVersion:   tls.VersionTLS13,
	}), nil
}

// ClientCredentials builds gRPC client credentials presenting the client
// certificate and verifying the server against the CA.
func (c Config) ClientCredentials(serverName string) (credentials.TransportCredentials, error) {
	cert, pool, err := c.load()
	if err != nil {
		return nil, err
	}
	return credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      pool,
		ServerName:   serverName,
		MinVersion:   tls.VersionTLS13,
	}), nil
}
