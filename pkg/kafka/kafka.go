package kafka

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/proto"
)

// Topics defined in ADR-002.
const (
	TopicAgentTraceCompleted     = "agent.trace.completed"
	TopicArtifactCandidateCreated = "artifact.candidate.created"
	TopicArtifactValidated       = "artifact.validated"
	TopicArtifactPublished       = "artifact.published"
	TopicArtifactDeprecated      = "artifact.deprecated"
	TopicProjectionFeedback      = "projection.feedback"
)

// DLQSuffix is appended to a topic name for its dead-letter queue.
const DLQSuffix = ".dlq"

// EnsureTopics creates the given topics if they do not exist yet
// (1 partition, RF 1 — production topology is managed externally per
// ADR-002; this is for dev/test bootstrap). Each topic gets a matching
// dead-letter topic <name>.dlq (§11).
func EnsureTopics(ctx context.Context, brokers []string, topics ...string) error {
	client, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	if err != nil {
		return fmt.Errorf("admin client: %w", err)
	}
	defer client.Close()

	withDLQ := make([]string, 0, len(topics)*2)
	for _, t := range topics {
		withDLQ = append(withDLQ, t, t+DLQSuffix)
	}
	topics = withDLQ

	adm := kadm.NewClient(client)
	resp, err := adm.CreateTopics(ctx, 1, 1, nil, topics...)
	if err != nil {
		return fmt.Errorf("create topics: %w", err)
	}
	for _, res := range resp.Sorted() {
		if res.Err != nil && !errors.Is(res.Err, kerr.TopicAlreadyExists) {
			return fmt.Errorf("create topic %s: %w", res.Topic, res.Err)
		}
	}
	return nil
}

// Producer publishes protobuf events keyed for partition affinity.
type Producer struct {
	client *kgo.Client
}

// NewProducer connects a producer to the given brokers.
func NewProducer(brokers []string) (*Producer, error) {
	client, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	if err != nil {
		return nil, fmt.Errorf("kafka producer: %w", err)
	}
	return &Producer{client: client}, nil
}

// Publish encodes msg and produces it synchronously.
func (p *Producer) Publish(ctx context.Context, topic, key string, msg proto.Message) error {
	data, err := Encode(msg)
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}
	rec := &kgo.Record{Topic: topic, Key: []byte(key), Value: data}
	return p.client.ProduceSync(ctx, rec).FirstErr()
}

// Close flushes and closes the producer.
func (p *Producer) Close() {
	p.client.Close()
}

// Handler processes one record. Returning an error routes the record to
// the topic DLQ; the offset is committed either way so a poison message
// cannot block the partition.
type Handler func(ctx context.Context, topic string, key, value []byte) error

// Consumer consumes topics within a consumer group.
type Consumer struct {
	client  *kgo.Client
	brokers []string
	log     *slog.Logger
	dedup   Deduper
}

// ConsumerConfig configures a Consumer.
type ConsumerConfig struct {
	Brokers []string
	GroupID string
	Topics  []string
	Deduper Deduper // optional; nil disables dedup
	Logger  *slog.Logger
}

// NewConsumer connects a consumer-group consumer.
func NewConsumer(cfg ConsumerConfig) (*Consumer, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ConsumerGroup(cfg.GroupID),
		kgo.ConsumeTopics(cfg.Topics...),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		return nil, fmt.Errorf("kafka consumer: %w", err)
	}
	log := cfg.Logger
	if log == nil {
		log = slog.Default()
	}
	return &Consumer{client: client, brokers: cfg.Brokers, log: log, dedup: cfg.Deduper}, nil
}

// Run polls and processes records until ctx is cancelled. EventID for
// deduplication is taken from the record key when the deduper is set.
func (c *Consumer) Run(ctx context.Context, handler Handler) error {
	producer, err := kgo.NewClient(kgo.SeedBrokers(c.brokers...))
	if err != nil {
		return fmt.Errorf("dlq producer: %w", err)
	}
	defer producer.Close()

	for {
		fetches := c.client.PollFetches(ctx)
		if ctx.Err() != nil {
			// Graceful shutdown (TRS §11): commit whatever was processed
			// in the last batch before leaving the group.
			commitCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := c.client.CommitUncommittedOffsets(commitCtx); err != nil {
				c.log.Error("final offset commit failed", "err", err)
			}
			cancel()
			return ctx.Err()
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			for _, e := range errs {
				c.log.Error("kafka fetch error", "topic", e.Topic, "err", e.Err)
			}
			continue
		}

		fetches.EachRecord(func(rec *kgo.Record) {
			if c.dedup != nil {
				// Identity is the event_id embedded in the payload
				// (TRS §11): catches re-published events and survives
				// restarts with a persistent Deduper. Events without an
				// id fall back to topic/partition/offset.
				id := ExtractEventID(rec.Value)
				if id == "" {
					id = fmt.Sprintf("%s/%d/%d", rec.Topic, rec.Partition, rec.Offset)
				}
				dup, derr := c.dedup.Seen(ctx, id)
				if derr != nil {
					c.log.Error("dedup check failed, processing anyway", "err", derr)
				} else if dup {
					return
				}
			}
			if herr := handler(ctx, rec.Topic, rec.Key, rec.Value); herr != nil {
				c.log.Error("handler failed, routing to DLQ",
					"topic", rec.Topic, "key", string(rec.Key), "err", herr)
				dlq := &kgo.Record{Topic: rec.Topic + DLQSuffix, Key: rec.Key, Value: rec.Value}
				producer.Produce(ctx, dlq, func(_ *kgo.Record, perr error) {
					if perr != nil {
						c.log.Error("DLQ produce failed", "topic", rec.Topic+DLQSuffix, "err", perr)
					}
					DLQMessages.WithLabelValues(rec.Topic).Inc()
				})
			}
		})

		if err := c.client.CommitUncommittedOffsets(ctx); err != nil {
			c.log.Error("offset commit failed", "err", err)
		}
	}
}

// Close leaves the group and closes the consumer.
func (c *Consumer) Close() {
	c.client.Close()
}
