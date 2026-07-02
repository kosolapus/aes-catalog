// Command repository runs the Execution Repository service (E02):
// read-only gRPC API, Kafka write path, TTL lifecycle job, MinIO reflex
// storage.
package main

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"

	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/config"
	aesgrpc "github.com/aes-platform/aes/pkg/grpc"
	"github.com/aes-platform/aes/pkg/kafka"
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

	// PostgreSQL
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

	store := repository.NewStore(db)

	// gRPC read API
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
	grpcSrv := repository.NewGRPCServer(store)
	server := grpc.NewServer(serverOpts...)
	repositoryv1.RegisterRepositoryServiceServer(server, grpcSrv)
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

	// Read-only REST API via grpc-gateway (TRS §4.2).
	gwmux := runtime.NewServeMux()
	if err := repositoryv1.RegisterRepositoryServiceHandlerServer(runCtx, gwmux, grpcSrv); err != nil {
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

	// Kafka write path
	kafka.RegisterMetrics(svc.Obs().Registry())
	brokers := strings.Split(cfg.String("kafka_brokers", globalCfg.String("kafka_brokers", "localhost:9092")), ",")
	if err := kafka.EnsureTopics(runCtx, brokers,
		kafka.TopicArtifactCandidateCreated, kafka.TopicArtifactValidated,
		kafka.TopicArtifactPublished, kafka.TopicArtifactDeprecated,
		kafka.TopicAgentTraceCompleted); err != nil {
		log.Warn("ensure topics failed (continuing)", "err", err)
	}
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		log.Error("kafka producer", "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { producer.Close(); return nil })

	handler := repository.NewEventHandler(store, log).
		WithEmbedder(projection.StaticEmbedder{}.Embed)

	// MinIO reflex storage (ADR-005); optional: absence keeps code in PG.
	if endpoint := cfg.String("minio_endpoint", globalCfg.String("minio_endpoint", "")); endpoint != "" {
		reflexStore, err := repository.NewReflexStore(runCtx, endpoint,
			cfg.String("minio_access_key", globalCfg.String("minio_access_key", "")),
			cfg.String("minio_secret_key", globalCfg.String("minio_secret_key", "")),
			cfg.Bool("minio_use_ssl", false))
		if err != nil {
			log.Error("reflex store", "endpoint", endpoint, "err", err)
			os.Exit(1)
		}
		handler.WithReflexStore(reflexStore)
	} else {
		log.Warn("no AES_MINIO_ENDPOINT configured, reflex code stays in PostgreSQL")
	}
	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "aes-repository-writer",
		Topics: []string{
			kafka.TopicArtifactCandidateCreated,
			kafka.TopicArtifactValidated,
			kafka.TopicArtifactPublished,
			kafka.TopicAgentTraceCompleted,
		},
		Deduper: kafka.NewPGDeduper(db, 7*24*time.Hour),
		Logger:  log,
	})
	if err != nil {
		log.Error("kafka consumer", "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { consumer.Close(); return nil })

	go func() {
		err := consumer.Run(runCtx, func(ctx context.Context, topic string, key, value []byte) error {
			switch topic {
			case kafka.TopicArtifactCandidateCreated:
				return handler.HandleCandidateCreated(ctx, value)
			case kafka.TopicArtifactValidated:
				return handler.HandleValidated(ctx, value)
			case kafka.TopicArtifactPublished:
				return handler.HandlePublished(ctx, value)
			case kafka.TopicAgentTraceCompleted:
				return handler.HandleTrace(ctx, value)
			default:
				return nil
			}
		})
		if err != nil && runCtx.Err() == nil {
			log.Error("kafka consumer stopped", "err", err)
			svc.Stop()
		}
	}()

	// TTL lifecycle sweep; emits artifact.deprecated (TRS §5.3)
	lifecycle := repository.NewLifecycle(db, repository.DefaultLifecyclePolicy(), log).
		WithPublisher(producer)
	go lifecycle.Run(runCtx, cfg.Duration("lifecycle_interval", time.Hour))

	if err := svc.Run(context.Background()); err != nil {
		log.Error("service failed", "err", err)
		os.Exit(1)
	}
}
