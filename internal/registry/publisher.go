package registry

import (
	"context"

	"google.golang.org/protobuf/proto"
)

// EventPublisher publishes registry lifecycle events (optional in slim catalog).
type EventPublisher interface {
	Publish(ctx context.Context, topic, key string, msg proto.Message) error
}

// PublishToolSourceUpdated is a no-op when pub is nil.
func PublishToolSourceUpdated(ctx context.Context, pub EventPublisher, sourceID string, toolsSynced int) error {
	if pub == nil {
		return nil
	}
	_ = ctx
	_ = sourceID
	_ = toolsSynced
	return pub.Publish(ctx, "tool.source.updated", sourceID, nil)
}

// PublishArtifactPublished is a no-op when pub is nil (direct PG mirror is enough).
func PublishArtifactPublished(ctx context.Context, pub EventPublisher, artifactID string) error {
	if pub == nil {
		return nil
	}
	return pub.Publish(ctx, "artifact.published", artifactID, nil)
}

// PublishArtifactDeprecated is a no-op when pub is nil.
func PublishArtifactDeprecated(ctx context.Context, pub EventPublisher, artifactID, reason string) error {
	if pub == nil {
		return nil
	}
	_ = reason
	return pub.Publish(ctx, "artifact.deprecated", artifactID, nil)
}
