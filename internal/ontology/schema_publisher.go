package ontology

import "context"

// SchemaPublisher optionally notifies listeners when a schema is published.
// Slim catalog does not require an implementation (Kafka removed).
type SchemaPublisher interface {
	PublishSchemaUpdated(ctx context.Context, version string) error
}
