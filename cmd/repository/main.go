// Command repository runs the Execution Repository service: gRPC/REST
// catalog API with direct writes, audit, TTL lifecycle, embeddings.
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

	auditv1 "github.com/aes-platform/aes/gen/audit/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
	auditapi "github.com/aes-platform/aes/internal/audit"
	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/exporthttp"
	"github.com/aes-platform/aes/internal/catalog/feedbackhttp"
	"github.com/aes-platform/aes/internal/catalog/importhttp"
	"github.com/aes-platform/aes/internal/catalog/registryhttp"
	"github.com/aes-platform/aes/internal/mcpserver"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/config"
	aesgrpc "github.com/aes-platform/aes/pkg/grpc"
	"github.com/aes-platform/aes/pkg/service"
)

func main() {
	service.RunHealthcheckIfRequested()
	cfg := config.New("repository", config.WithFile("/etc/aes/config.yaml"))
	globalCfg := config.New("")

	svc := service.New(service.Options{
		Name:         "aes-repository",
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
		log.Error("AES_REPOSITORY_PG_DSN or AES_PG_DSN is required")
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

	store := repository.NewStore(db).WithAudit(auditapi.NewWriter(db))
	feedback := catalog.NewFeedbackStore(db)
	embedder := repository.NewEmbedderFromConfig(cfg, log)

	grpcAddr := cfg.String("grpc_addr", ":9090")
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Error("listen grpc", "addr", grpcAddr, "err", err)
		os.Exit(1)
	}
	serverOpts, err := aesgrpc.ServerOptions(cfg, log, svc.Obs().Registry())
	if err != nil {
		log.Error("grpc server options", "err", err)
		os.Exit(1)
	}
	grpcSrv := repository.NewGRPCServer(store).WithEmbedder(embedder.Embed)
	auditSrv := auditapi.NewGRPCServer(auditapi.NewStore(db))
	server := grpc.NewServer(serverOpts...)
	repositoryv1.RegisterRepositoryServiceServer(server, grpcSrv)
	auditv1.RegisterAuditServiceServer(server, auditSrv)
	svc.OnShutdown(func(context.Context) error { server.GracefulStop(); return nil })
	go func() {
		log.Info("grpc listening", "addr", grpcAddr)
		if err := server.Serve(lis); err != nil {
			log.Error("grpc server failed", "err", err)
			svc.Stop()
		}
	}()

	runCtx, cancelRun := context.WithCancel(context.Background())
	svc.OnShutdown(func(context.Context) error { cancelRun(); return nil })

	gwmux := runtime.NewServeMux()
	if err := repositoryv1.RegisterRepositoryServiceHandlerServer(runCtx, gwmux, grpcSrv); err != nil {
		log.Error("register REST handler", "err", err)
		os.Exit(1)
	}
	if err := auditv1.RegisterAuditServiceHandlerServer(runCtx, gwmux, auditSrv); err != nil {
		log.Error("register audit REST handler", "err", err)
		os.Exit(1)
	}
	restAddr := cfg.String("rest_addr", ":8081")
	releases := catalog.NewReleaseStore(db)
	registry := &registryhttp.Local{Store: store, Releases: releases}
	restHandler := registryhttp.Wrap(
		feedbackhttp.Wrap(importhttp.Wrap(exporthttp.Wrap(gwmux, store, releases), store), feedback, store),
		registry)
	// MCP for coding agents rides on the REST port at /mcp behind a bearer
	// token (AES_REPOSITORY_MCP_TOKEN); empty token keeps it disabled.
	mcpSrv := mcpserver.New(store, feedback, mcpserver.Options{
		Token:    cfg.String("mcp_token", ""),
		Ontology: ontologyClient(cfg),
		Registry: registry,
	})
	if cfg.String("mcp_token", "") == "" {
		log.Warn("mcp endpoint disabled: AES_REPOSITORY_MCP_TOKEN is empty")
	}
	restServer := &http.Server{
		Addr:              restAddr,
		Handler:           mcpserver.Wrap(restHandler, "/mcp", mcpSrv),
		ReadHeaderTimeout: 5 * time.Second,
	}
	svc.OnShutdown(func(ctx context.Context) error { return restServer.Shutdown(ctx) })
	go func() {
		log.Info("rest listening", "addr", restAddr)
		if err := restServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("rest server failed", "err", err)
			svc.Stop()
		}
	}()

	lifecycle := repository.NewLifecycle(store, repository.DefaultLifecyclePolicy(), log)
	go lifecycle.Run(runCtx, cfg.Duration("lifecycle_interval", time.Hour))

	if err := svc.Run(context.Background()); err != nil {
		log.Error("service failed", "err", err)
		os.Exit(1)
	}
}

// ontologyClient wraps the ontology REST API when AES_REPOSITORY_ONTOLOGY_URL
// is set. Empty leaves entity/relation/domain tools disabled.
func ontologyClient(cfg *config.Config) mcpserver.Ontology {
	url := cfg.String("ontology_url", "")
	if url == "" {
		return nil
	}
	return mcpserver.NewOntologyClient(url)
}
