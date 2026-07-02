package grpc

import (
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"

	"github.com/aes-platform/aes/pkg/tlsutil"
)

// ServerOptions returns the standard server option set: the shared
// interceptor chain plus mTLS transport credentials when tls_cert /
// tls_key / tls_ca are configured (ADR-010).
func ServerOptions(cfg tlsutil.Getter, log *slog.Logger, reg prometheus.Registerer) ([]grpc.ServerOption, error) {
	opts := []grpc.ServerOption{grpc.ChainUnaryInterceptor(
		RecoveryInterceptor(log),
		CorrelationInterceptor(),
		LoggingInterceptor(log),
		MetricsInterceptor(reg),
	)}
	if tlsCfg := tlsutil.FromConfig(cfg); tlsCfg.Enabled() {
		creds, err := tlsCfg.ServerCredentials()
		if err != nil {
			return nil, fmt.Errorf("server mTLS credentials: %w", err)
		}
		opts = append(opts, grpc.Creds(creds))
	}
	return opts, nil
}
