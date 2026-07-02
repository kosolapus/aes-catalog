// Command gateway runs the MCP Gateway service (E03): JSON-RPC over HTTP,
// API-key auth with RBAC, trace event publishing to Kafka, repository-backed
// tools and resources.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	projectionv1 "github.com/aes-platform/aes/gen/projection/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
	"github.com/aes-platform/aes/internal/gateway"
	"github.com/aes-platform/aes/pkg/config"
	aesgrpc "github.com/aes-platform/aes/pkg/grpc"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/service"
	"github.com/aes-platform/aes/pkg/tlsutil"
)

func main() {
	service.RunHealthcheckIfRequested()
	cfg := config.New("gateway", config.WithFile("/etc/aes/config.yaml"))
	globalCfg := config.New("")

	svc := service.New(service.Options{
		Name:         "aes-gateway",
		HTTPAddr:     cfg.String("http_addr", ":8080"),
		LogLevel:     os.Getenv("AES_LOG_LEVEL"),
		OTLPEndpoint: cfg.String("otlp_endpoint", ""),
	})
	log := svc.Logger()

	if err := svc.Start(); err != nil {
		log.Error("start observability", "err", err)
		os.Exit(1)
	}

	// Kafka trace publisher
	brokers := strings.Split(cfg.String("kafka_brokers", globalCfg.String("kafka_brokers", "localhost:9092")), ",")
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		log.Error("kafka producer", "err", err)
		os.Exit(1)
	}
	tracePub := gateway.NewTracePublisher(producer, log)
	svc.OnShutdown(func(context.Context) error {
		tracePub.Flush()
		producer.Close()
		return nil
	})

	// mTLS towards upstream gRPC services when configured (ADR-010).
	dialCreds := insecure.NewCredentials()
	if tlsCfg := tlsutil.FromConfig(cfg); tlsCfg.Enabled() {
		creds, err := tlsCfg.ClientCredentials("")
		if err != nil {
			log.Error("client mTLS credentials", "err", err)
			os.Exit(1)
		}
		dialCreds = creds
	}

	// Repository gRPC client (tools + resources) with circuit breaker +
	// retry chain (TRS §11).
	repoAddr := cfg.String("repository_addr", "localhost:9090")
	repoOpts := append(aesgrpc.ClientOptions("repository", aesgrpc.DefaultRetryConfig()),
		grpc.WithTransportCredentials(dialCreds))
	conn, err := grpc.NewClient(repoAddr, repoOpts...)
	if err != nil {
		log.Error("repository client", "addr", repoAddr, "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { return conn.Close() })
	repoClient := repositoryv1.NewRepositoryServiceClient(conn)

	// Prefer Projection Operator for tools/list when configured (E04).
	var toolSource gateway.ToolSource = gateway.NewRepoToolSource(repoClient)
	var feedbackSink gateway.FeedbackSink
	if projAddr := cfg.String("projection_addr", ""); projAddr != "" {
		projOpts := append(aesgrpc.ClientOptions("projection", aesgrpc.DefaultRetryConfig()),
			grpc.WithTransportCredentials(dialCreds))
		projConn, err := grpc.NewClient(projAddr, projOpts...)
		if err != nil {
			log.Error("projection client", "addr", projAddr, "err", err)
			os.Exit(1)
		}
		svc.OnShutdown(func(context.Context) error { return projConn.Close() })
		projSource := gateway.NewProjectionToolSource(projectionv1.NewProjectionServiceClient(projConn))
		toolSource = projSource
		feedbackSink = projSource
	}

	// Builtin primitives plus the artifact interpreter (TRS §4.6):
	// Skills/Routines from the repository run as step sequences.
	builtins := gateway.NewBuiltinExecutor()
	builtins.Register("echo", func(_ context.Context, args map[string]any) (map[string]any, error) {
		return map[string]any{"echo": args}, nil
	})
	executor := gateway.NewArtifactExecutor(repoClient, builtins)

	mcp := gateway.NewMCPHandler(
		toolSource,
		executor,
		gateway.NewRepoResourceSource(repoClient),
		tracePub,
		log,
	)
	if feedbackSink != nil {
		mcp.WithFeedback(feedbackSink)
	}

	// Auth: comma-separated key:role pairs, e.g. "k1:agent,k2:admin".
	keys := map[string]gateway.Role{}
	for _, pair := range strings.Split(cfg.String("api_keys", ""), ",") {
		if k, r, ok := strings.Cut(strings.TrimSpace(pair), ":"); ok {
			keys[k] = gateway.Role(r)
		}
	}
	if len(keys) == 0 {
		log.Warn("no AES_GATEWAY_API_KEYS configured, using insecure dev key aes-dev:agent")
		keys["aes-dev"] = gateway.RoleAgent
	}
	auth := gateway.NewAuth(keys)
	if secret := cfg.String("jwt_secret", ""); secret != "" {
		auth.WithJWTSecret([]byte(secret))
	} else {
		log.Warn("no AES_GATEWAY_JWT_SECRET configured, JWT auth disabled (API keys only)")
	}

	mux := http.NewServeMux()
	mux.Handle("/mcp", auth.Middleware(gateway.RoleAgent, mcp))

	mcpAddr := cfg.String("mcp_addr", ":8090")
	server := &http.Server{
		Addr:              mcpAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	svc.OnShutdown(func(ctx context.Context) error { return server.Shutdown(ctx) })
	go func() {
		log.Info("mcp listening", "addr", mcpAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("mcp server failed", "err", err)
			svc.Stop()
		}
	}()

	if err := svc.Run(context.Background()); err != nil {
		log.Error("service failed", "err", err)
		os.Exit(1)
	}
}
