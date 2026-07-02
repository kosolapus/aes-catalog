package projection

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

// Publisher is the Kafka producer surface for feedback events.
type Publisher interface {
	Publish(ctx context.Context, topic, key string, msg proto.Message) error
}

// Service combines pipeline + cache and publishes feedback (E04-F05/F06).
type Service struct {
	pipeline *Pipeline
	cache    *Cache
	pub      Publisher
	log      *slog.Logger
}

// NewService wires the projection service; cache and pub may be nil.
func NewService(pipeline *Pipeline, cache *Cache, pub Publisher, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{pipeline: pipeline, cache: cache, pub: pub, log: log}
}

// ProjectResult carries tools plus cache provenance.
type ProjectResult struct {
	Tools     []Tool
	FromCache bool
}

// Project serves a projection request through the cache.
func (s *Service) Project(ctx context.Context, req Request) (ProjectResult, error) {
	key := CacheKey(req)
	if s.cache != nil {
		if tools, ok := s.cache.Get(ctx, key); ok {
			return ProjectResult{Tools: tools, FromCache: true}, nil
		}
	}

	tools, err := s.pipeline.Project(ctx, req)
	if err != nil {
		return ProjectResult{}, err
	}
	if s.cache != nil {
		s.cache.Put(ctx, key, tools)
	}
	return ProjectResult{Tools: tools}, nil
}

// RecordFeedback publishes projection.feedback (E04-F05-T01).
func (s *Service) RecordFeedback(ctx context.Context, sessionID, selectedToolID string, offeredToolIDs []string) error {
	if s.pub == nil {
		return nil
	}
	ev := &eventsv1.ProjectionFeedback{
		EventId:        uuid.NewString(),
		SessionId:      sessionID,
		SelectedToolId: selectedToolID,
		OfferedToolIds: offeredToolIDs,
		SelectedAt:     timestamppb.Now(),
	}
	return s.pub.Publish(ctx, kafka.TopicProjectionFeedback, sessionID, ev)
}

// RunInvalidationConsumer consumes artifact.published/deprecated and
// flushes the cache (E04-F04-T02). Blocks until ctx is cancelled.
func (s *Service) RunInvalidationConsumer(ctx context.Context, brokers []string) error {
	if s.cache == nil {
		<-ctx.Done()
		return ctx.Err()
	}
	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "aes-projection-invalidator",
		Topics:  []string{kafka.TopicArtifactPublished, kafka.TopicArtifactDeprecated},
		Logger:  s.log,
	})
	if err != nil {
		return err
	}
	defer consumer.Close()

	return consumer.Run(ctx, func(ctx context.Context, topic string, _, _ []byte) error {
		flushCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := s.cache.Invalidate(flushCtx); err != nil {
			s.log.ErrorContext(ctx, "cache invalidation failed", "topic", topic, "err", err)
			return nil // do not DLQ invalidation triggers
		}
		s.log.InfoContext(ctx, "projection cache invalidated", "trigger", topic)
		return nil
	})
}
