package validation

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

// Publisher is the Kafka producer surface.
type Publisher interface {
	Publish(ctx context.Context, topic, key string, msg proto.Message) error
}

// StatusPublisher emits validation lifecycle events (E06-F05).
type StatusPublisher struct {
	pub Publisher
}

// NewStatusPublisher wraps a producer.
func NewStatusPublisher(pub Publisher) *StatusPublisher {
	return &StatusPublisher{pub: pub}
}

// PublishValidated emits artifact.validated with the new status.
func (s *StatusPublisher) PublishValidated(ctx context.Context, artifactID string, status eventsv1.ArtifactStatus, mode Mode, reason string) error {
	return s.pub.Publish(ctx, kafka.TopicArtifactValidated, artifactID, &eventsv1.ValidationResult{
		EventId:        uuid.NewString(),
		ArtifactId:     artifactID,
		NewStatus:      status,
		ValidationMode: string(mode),
		Reason:         reason,
		ValidatedAt:    timestamppb.Now(),
	})
}

// PublishPublished emits artifact.published.
func (s *StatusPublisher) PublishPublished(ctx context.Context, artifactID string, status eventsv1.ArtifactStatus) error {
	return s.pub.Publish(ctx, kafka.TopicArtifactPublished, artifactID, &eventsv1.ArtifactPublished{
		EventId:     uuid.NewString(),
		ArtifactId:  artifactID,
		Status:      status,
		PublishedAt: timestamppb.Now(),
	})
}

// PublishDeprecated emits artifact.deprecated (canary rollback).
func (s *StatusPublisher) PublishDeprecated(ctx context.Context, artifactID, reason string) error {
	return s.pub.Publish(ctx, kafka.TopicArtifactDeprecated, artifactID, &eventsv1.ArtifactDeprecated{
		EventId:      uuid.NewString(),
		ArtifactId:   artifactID,
		Reason:       reason,
		DeprecatedAt: timestamppb.Now(),
	})
}
