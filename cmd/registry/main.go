// Command registry runs the Tool Registry service: federated tool
// source CRUD, sync, health checks and cached tool catalog.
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

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
	"github.com/aes-platform/aes/internal/audit"
	"github.com/aes-platform/aes/internal/federation"
	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/registry"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/config"
	aesgrpc "github.com/aes-platform/aes/pkg/grpc"
	"github.com/aes-platform/aes/pkg/service"
)

func main() {
	service.RunHealthcheckIfRequested()
	cfg := config.New("registry", config.WithFile("/etc/aes/config.yaml"))
	globalCfg := config.New("")

	svc := service.New(service.Options{
		Name:         "aes-registry",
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
		log.Error("AES_REGISTRY_PG_DSN or AES_PG_DSN is required")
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

	store := registry.NewStore(db)
	repoStore := repository.NewStore(db)
	ontStore := ontology.NewStore(db)
	builtins := federation.NewBaselineBuiltins()
	factory := federation.NewDefaultFactory(builtins.Execute)

	mirror := registry.NewCatalogMirror(db, repoStore, ontStore, nil)
	auditor := registry.NewToolAuditor(audit.NewWriter(db))
	syncer := registry.NewServiceSyncer(store, factory, nil, mirror, auditor)
	grpcSrv := registry.NewGRPCServer(store, syncer, mirror, auditor)

	runCtx, cancelRun := context.WithCancel(context.Background())
	svc.OnShutdown(func(context.Context) error { cancelRun(); return nil })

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
	server := grpc.NewServer(serverOpts...)
	registryv1.RegisterRegistryServiceServer(server, grpcSrv)
	svc.OnShutdown(func(context.Context) error { server.GracefulStop(); return nil })
	go func() {
		log.Info("grpc listening", "addr", grpcAddr)
		if err := server.Serve(lis); err != nil {
			log.Error("grpc server failed", "err", err)
			svc.Stop()
		}
	}()

	restCtx, cancelRest := context.WithCancel(context.Background())
	svc.OnShutdown(func(context.Context) error { cancelRest(); return nil })
	gwmux := runtime.NewServeMux()
	if err := registryv1.RegisterRegistryServiceHandlerServer(restCtx, gwmux, grpcSrv); err != nil {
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

	syncInterval := cfg.Duration("sync_interval", 5*time.Minute)
	errorRetry := cfg.Duration("sync_error_retry", 2*time.Minute)
	go runSyncWorker(runCtx, store, syncer, syncInterval, errorRetry, log)

	if err := svc.Run(context.Background()); err != nil {
		log.Error("service failed", "err", err)
		os.Exit(1)
	}
}

func runSyncWorker(ctx context.Context, store *registry.Store, syncer *registry.ServiceSyncer, interval, errorRetry time.Duration, log interface {
	Info(string, ...any)
	Warn(string, ...any)
}) {
	reconcile := func() {
		sources, err := store.ListReconcilableSources(ctx, errorRetry)
		if err != nil {
			log.Warn("sync worker list sources", "err", err)
			return
		}
		for _, src := range sources {
			if _, _, err := syncer.Sync(ctx, src.ID); err != nil {
				log.Warn("sync worker failed", "source", src.ID, "err", err)
			}
		}
	}

	reconcile()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			reconcile()
		}
	}
}
