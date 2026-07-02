// Command validation runs the Validation Pipeline service (E06):
// risk-based routing of candidates into canary / sandbox / human review,
// canary monitoring, review queue gRPC API and status publishing.
package main

import (
	"context"
	"database/sql"
	"net"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"

	validationv1 "github.com/aes-platform/aes/gen/validation/v1"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/internal/validation"
	"github.com/aes-platform/aes/pkg/config"
	aesgrpc "github.com/aes-platform/aes/pkg/grpc"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/service"
)

// repoMetrics adapts repository artifact metrics to the canary
// MetricsSource interface.
type repoMetrics struct {
	store *repository.Store
}

func (r repoMetrics) ArtifactMetrics(ctx context.Context, artifactID string) (validation.ArtifactUsage, error) {
	a, err := r.store.Get(ctx, artifactID)
	if err != nil {
		return validation.ArtifactUsage{}, err
	}
	usage := validation.ArtifactUsage{
		UsageCount:   a.Metrics.UsageCount,
		AvgLatencyMs: a.Metrics.AvgLatencyMs,
	}
	if a.Metrics.UsageCount > 0 {
		usage.ErrorRate = 1 - a.Metrics.SuccessRate
	}
	return usage, nil
}

func main() {
	service.RunHealthcheckIfRequested()
	cfg := config.New("validation", config.WithFile("/etc/aes/config.yaml"))
	globalCfg := config.New("")

	svc := service.New(service.Options{
		Name:         "aes-validation",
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
		log.Error("AES_VALIDATION_PG_DSN or AES_PG_DSN is required")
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

	kafka.RegisterMetrics(svc.Obs().Registry())
	brokers := strings.Split(cfg.String("kafka_brokers", globalCfg.String("kafka_brokers", "localhost:9092")), ",")
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		log.Error("kafka producer", "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { producer.Close(); return nil })

	store := repository.NewStore(db)
	canary := validation.NewCanary(producer, repoMetrics{store}, validation.CanaryConfig{
		MinUsage:     int64(cfg.Int("canary_min_usage", 50)),
		MaxErrorRate: cfg.Float("canary_max_error_rate", 0.05),
		MaxLatencyMs: int64(cfg.Int("canary_max_latency_ms", 2000)),
	}, log)

	// Sandbox: local runner with mocked read-only tools for Phase 1;
	// a K8s Job runner replaces LocalRunner via the same interface.
	mocks := validation.NewMockTools()
	sandbox := validation.NewSandbox(validation.NewLocalRunner(mocks, log), log)

	queue := validation.NewReviewQueue(db)
	orch := validation.NewOrchestrator(canary, sandbox, queue, producer, log)

	runCtx, cancelRun := context.WithCancel(context.Background())
	svc.OnShutdown(func(context.Context) error { cancelRun(); return nil })

	if err := kafka.EnsureTopics(runCtx, brokers,
		kafka.TopicArtifactCandidateCreated, kafka.TopicArtifactValidated,
		kafka.TopicArtifactPublished, kafka.TopicArtifactDeprecated); err != nil {
		log.Warn("ensure topics failed (continuing)", "err", err)
	}

	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "aes-validation-candidates",
		Topics:  []string{kafka.TopicArtifactCandidateCreated},
		Deduper: kafka.NewPGDeduper(db, 7*24*time.Hour),
		Logger:  log,
	})
	if err != nil {
		log.Error("kafka consumer", "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { consumer.Close(); return nil })

	go func() {
		err := consumer.Run(runCtx, func(ctx context.Context, _ string, _, value []byte) error {
			return orch.HandleCandidate(ctx, value)
		})
		if err != nil && runCtx.Err() == nil {
			log.Error("kafka consumer stopped", "err", err)
			svc.Stop()
		}
	}()

	go canary.RunMonitor(runCtx, cfg.Duration("canary_interval", time.Minute))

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
	validationv1.RegisterValidationServiceServer(server, validation.NewGRPCServer(queue, orch))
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
