// Command ontology runs the Ontology & Schema Registry service (E01).
package main

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"

	ontologyv1 "github.com/aes-platform/aes/gen/ontology/v1"
	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/pkg/adminauth"
	"github.com/aes-platform/aes/pkg/config"
	aesgrpc "github.com/aes-platform/aes/pkg/grpc"
	"github.com/aes-platform/aes/pkg/service"
)

func main() {
	service.RunHealthcheckIfRequested()
	cfg := config.New("ontology", config.WithFile("/etc/aes/config.yaml"))
	// Platform-wide fallbacks (AES_PG_DSN etc. as used in compose).
	globalCfg := config.New("")

	svc := service.New(service.Options{
		Name:         "aes-ontology",
		HTTPAddr:     cfg.String("http_addr", ":8080"),
		LogLevel:     os.Getenv("AES_LOG_LEVEL"),
		OTLPEndpoint: cfg.String("otlp_endpoint", ""),
	})
	log := svc.Logger()

	if err := svc.Start(); err != nil {
		log.Error("start observability", "err", err)
		os.Exit(1)
	}

	dsn := cfg.String("pg_dsn", globalCfg.String("pg_dsn", ""))
	if dsn == "" {
		log.Error("AES_ONTOLOGY_PG_DSN or AES_PG_DSN is required")
		os.Exit(1)
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Error("open postgres", "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { return db.Close() })
	svc.Obs().AddReadinessCheck("postgres", func(ctx context.Context) error {
		return db.PingContext(ctx)
	})

	grpcAddr := cfg.String("grpc_addr", ":9090")
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Error("listen grpc", "addr", grpcAddr, "err", err)
		os.Exit(1)
	}

	adminAuth, err := adminauth.New(adminauth.Config{
		APIKeys:      cfg.String("api_keys", globalCfg.String("admin_api_keys", "")),
		OIDCIssuer:   cfg.String("oidc_issuer", ""),
		OIDCAudience: cfg.String("oidc_audience", ""),
		DevFallback:  true,
	})
	if err != nil {
		log.Error("admin auth", "err", err)
		os.Exit(1)
	}
	if adminAuth.StrictOIDC() {
		log.Info("ontology OIDC auth enabled", "issuer", cfg.String("oidc_issuer", ""))
	} else if adminAuth.Enabled() {
		log.Info("ontology API-key auth enabled")
	}

	var authInterceptors []grpc.UnaryServerInterceptor
	if adminAuth.Enabled() {
		authInterceptors = append(authInterceptors, adminAuth.UnaryInterceptor(adminauth.OntologyMutationRules()))
	}
	serverOpts, err := aesgrpc.ServerOptions(cfg, log, svc.Obs().Registry(), authInterceptors...)
	if err != nil {
		log.Error("grpc server options", "err", err)
		os.Exit(1)
	}
	grpcSrv := ontology.NewGRPCServer(ontology.NewStore(db))
	server := grpc.NewServer(serverOpts...)
	ontologyv1.RegisterOntologyServiceServer(server, grpcSrv)
	svc.OnShutdown(func(context.Context) error { server.GracefulStop(); return nil })

	go func() {
		log.Info("grpc listening", "addr", grpcAddr)
		if err := server.Serve(lis); err != nil {
			log.Error("grpc server failed", "err", err)
			svc.Stop()
		}
	}()

	// REST admin API via grpc-gateway (TRS §4.1).
	restCtx, cancelRest := context.WithCancel(context.Background())
	svc.OnShutdown(func(context.Context) error { cancelRest(); return nil })
	gwmux := runtime.NewServeMux()
	if err := ontologyv1.RegisterOntologyServiceHandlerServer(restCtx, gwmux, grpcSrv); err != nil {
		log.Error("register REST handler", "err", err)
		os.Exit(1)
	}
	restAddr := cfg.String("rest_addr", ":8081")
	restServer := &http.Server{Addr: restAddr, Handler: gwmux, ReadHeaderTimeout: 5 * time.Second}
	svc.OnShutdown(func(ctx context.Context) error { return restServer.Shutdown(ctx) })
	go func() {
		log.Info("rest listening", "addr", restAddr)
		if err := restServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("rest server failed", "err", err)
			svc.Stop()
		}
	}()

	if err := svc.Run(context.Background()); err != nil {
		log.Error("service failed", "err", err)
		os.Exit(1)
	}
}
