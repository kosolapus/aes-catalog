// Command projection runs the Projection Operator service (E04):
// three-stage retrieval pipeline, Redis cache with event-driven
// invalidation, feedback publishing.
package main

import (
	"context"
	"database/sql"
	"net"
	"os"
	"strings"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"

	projectionv1 "github.com/aes-platform/aes/gen/projection/v1"
	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/config"
	aesgrpc "github.com/aes-platform/aes/pkg/grpc"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/service"
)

func main() {
	service.RunHealthcheckIfRequested()
	cfg := config.New("projection", config.WithFile("/etc/aes/config.yaml"))
	globalCfg := config.New("")

	svc := service.New(service.Options{
		Name:         "aes-projection",
		HTTPAddr:     cfg.String("http_addr", ":8080"),
		LogLevel:     os.Getenv("AES_LOG_LEVEL"),
		OTLPEndpoint: cfg.String("otlp_endpoint", ""),
	})
	log := svc.Logger()

	if err := svc.Start(); err != nil {
		log.Error("start observability", "err", err)
		os.Exit(1)
	}

	// PostgreSQL (read-only access to artifacts)
	dsn := cfg.String("pg_dsn", globalCfg.String("pg_dsn", ""))
	if dsn == "" {
		log.Error("AES_PROJECTION_PG_DSN or AES_PG_DSN is required")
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

	// Redis cache (optional: absence degrades to no caching)
	var cache *projection.Cache
	if redisAddr := cfg.String("redis_addr", globalCfg.String("redis_addr", "")); redisAddr != "" {
		backend := projection.NewRedisBackend(redisAddr)
		cache = projection.NewCache(backend, cfg.Duration("cache_ttl", 0), log)
		svc.Obs().AddReadinessCheck("redis", backend.Ping)
	} else {
		log.Warn("no redis configured, projection cache disabled")
	}

	// Kafka producer for feedback
	kafka.RegisterMetrics(svc.Obs().Registry())
	brokers := strings.Split(cfg.String("kafka_brokers", globalCfg.String("kafka_brokers", "localhost:9092")), ",")
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		log.Error("kafka producer", "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { producer.Close(); return nil })

	pipeline := projection.NewPipeline(store, projection.StaticEmbedder{}, log)
	projSvc := projection.NewService(pipeline, cache, producer, log)

	// Cache invalidation consumer
	runCtx, cancelRun := context.WithCancel(context.Background())
	svc.OnShutdown(func(context.Context) error { cancelRun(); return nil })
	if err := kafka.EnsureTopics(runCtx, brokers,
		kafka.TopicArtifactPublished, kafka.TopicArtifactDeprecated, kafka.TopicProjectionFeedback); err != nil {
		log.Warn("ensure topics failed (continuing)", "err", err)
	}
	go func() {
		if err := projSvc.RunInvalidationConsumer(runCtx, brokers); err != nil && runCtx.Err() == nil {
			log.Error("invalidation consumer stopped", "err", err)
		}
	}()

	// gRPC API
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
	projectionv1.RegisterProjectionServiceServer(server, projection.NewGRPCServer(projSvc))
	svc.OnShutdown(func(context.Context) error { server.GracefulStop(); return nil })
	go func() {
		log.Info("grpc listening", "addr", grpcAddr)
		if err := server.Serve(lis); err != nil {
			log.Error("grpc server failed", "err", err)
			svc.Stop()
		}
	}()

	if err := svc.Run(context.Background()); err != nil {
		log.Error("service failed", "err", err)
		os.Exit(1)
	}
}
