// Command interceptor runs the Log Interceptor & Evolution Engine (E05):
// consumes agent traces, mines repeating patterns, synthesizes artifact
// candidates and publishes them for validation.
package main

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/interceptor"
	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/config"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/service"
)

func main() {
	service.RunHealthcheckIfRequested()
	cfg := config.New("interceptor", config.WithFile("/etc/aes/config.yaml"))
	globalCfg := config.New("")

	svc := service.New(service.Options{
		Name:         "aes-interceptor",
		HTTPAddr:     cfg.String("http_addr", ":8080"),
		LogLevel:     os.Getenv("AES_LOG_LEVEL"),
		OTLPEndpoint: cfg.String("otlp_endpoint", ""),
	})
	log := svc.Logger()

	if err := svc.Start(); err != nil {
		log.Error("start observability", "err", err)
		os.Exit(1)
	}

	kafka.RegisterMetrics(svc.Obs().Registry())
	brokers := strings.Split(cfg.String("kafka_brokers", globalCfg.String("kafka_brokers", "localhost:9092")), ",")
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		log.Error("kafka producer", "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { producer.Close(); return nil })

	// Optional repository access for dedup (degrades to no dedup) and
	// persistent event dedup (degrades to in-memory).
	var dedup interceptor.DedupChecker
	var metadataValidator interceptor.MetadataValidator
	var eventDedup kafka.Deduper = kafka.NewMemoryDeduper(24 * time.Hour)
	if dsn := cfg.String("pg_dsn", globalCfg.String("pg_dsn", "")); dsn != "" {
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			log.Error("open postgres", "err", err)
			os.Exit(1)
		}
		svc.OnShutdown(func(context.Context) error { return db.Close() })
		dedup = interceptor.NewRepoDedup(repository.NewStore(db), projection.StaticEmbedder{})
		metadataValidator = interceptor.NewOntologyValidator(ontology.NewStore(db))
		eventDedup = kafka.NewPGDeduper(db, 7*24*time.Hour)
	} else {
		log.Warn("no postgres configured, candidate dedup and ontology validation disabled")
	}

	engine := interceptor.NewEngine(interceptor.EngineConfig{
		Publisher:      producer,
		Dedup:          dedup,
		Ontology:       metadataValidator,
		NgramSize:      cfg.Int("ngram_size", 3),
		Threshold:      cfg.Int("pattern_threshold", 5),
		SessionTimeout: cfg.Duration("session_timeout", 5*time.Minute),
	}, log)

	runCtx, cancelRun := context.WithCancel(context.Background())
	svc.OnShutdown(func(context.Context) error { cancelRun(); return nil })

	if err := kafka.EnsureTopics(runCtx, brokers,
		kafka.TopicAgentTraceCompleted, kafka.TopicProjectionFeedback,
		kafka.TopicArtifactCandidateCreated); err != nil {
		log.Warn("ensure topics failed (continuing)", "err", err)
	}

	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "aes-interceptor-traces",
		Topics:  []string{kafka.TopicAgentTraceCompleted, kafka.TopicProjectionFeedback},
		Deduper: eventDedup,
		Logger:  log,
	})
	if err != nil {
		log.Error("kafka consumer", "err", err)
		os.Exit(1)
	}
	svc.OnShutdown(func(context.Context) error { consumer.Close(); return nil })

	go func() {
		err := consumer.Run(runCtx, func(ctx context.Context, topic string, _, value []byte) error {
			switch topic {
			case kafka.TopicAgentTraceCompleted:
				return engine.HandleTraceEvent(ctx, value)
			case kafka.TopicProjectionFeedback:
				return engine.HandleFeedback(ctx, value)
			default:
				return nil
			}
		})
		if err != nil && runCtx.Err() == nil {
			log.Error("kafka consumer stopped", "err", err)
			svc.Stop()
		}
	}()

	go engine.RunMiner(runCtx, cfg.Duration("mining_interval", 30*time.Second))

	if err := svc.Run(context.Background()); err != nil {
		log.Error("service failed", "err", err)
		os.Exit(1)
	}
}
