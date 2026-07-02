package gateway

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

// Publisher is the Kafka producer surface used by the trace publisher.
type Publisher interface {
	Publish(ctx context.Context, topic, key string, msg proto.Message) error
}

// TraceInput is everything known about one completed tools/call.
type TraceInput struct {
	Session  Session
	ToolName string
	Args     map[string]any
	Result   map[string]any
	Err      error
	Latency  time.Duration
}

// BuildTraceEvent creates the TraceEvent proto from a completed call
// (E03-F03-T01). correlation_id mirrors session_id per TRS §5.2.
func BuildTraceEvent(in TraceInput) *eventsv1.TraceEvent {
	ev := &eventsv1.TraceEvent{
		EventId:       uuid.NewString(),
		SessionId:     in.Session.ID,
		AgentId:       in.Session.AgentID,
		CorrelationId: in.Session.ID,
		ToolName:      in.ToolName,
		Timestamp:     timestamppb.Now(),
		LatencyMs:     in.Latency.Milliseconds(),
	}
	if in.Err != nil {
		ev.ErrorCode = in.Err.Error()
	}
	if in.Args != nil {
		if s, err := structpb.NewStruct(in.Args); err == nil {
			ev.InputParams = s
		}
	}
	if in.Result != nil {
		if s, err := structpb.NewStruct(in.Result); err == nil {
			ev.OutputResult = s
		}
	}
	return ev
}

// TracePublisher scrubs PII and publishes trace events asynchronously so
// tools/call latency is unaffected (E03-F03-T03).
type TracePublisher struct {
	publisher Publisher
	log       *slog.Logger

	ch   chan *eventsv1.TraceEvent
	wg   sync.WaitGroup
	once sync.Once
}

// NewTracePublisher starts the background publishing worker.
func NewTracePublisher(publisher Publisher, log *slog.Logger) *TracePublisher {
	if log == nil {
		log = slog.Default()
	}
	tp := &TracePublisher{
		publisher: publisher,
		log:       log,
		ch:        make(chan *eventsv1.TraceEvent, 1024),
	}
	tp.wg.Add(1)
	go tp.worker()
	return tp
}

// Record scrubs and enqueues a trace event without blocking the caller.
// Events are dropped (with a log) when the buffer is full — trace loss is
// preferable to blocking agent calls (TRS NFR: gateway overhead ≤ 10ms).
func (tp *TracePublisher) Record(_ context.Context, in TraceInput) {
	in.Args = ScrubMap(in.Args)
	in.Result = ScrubMap(in.Result)
	ev := BuildTraceEvent(in)

	select {
	case tp.ch <- ev:
	default:
		tp.log.Warn("trace buffer full, dropping event", "tool", in.ToolName)
	}
}

func (tp *TracePublisher) worker() {
	defer tp.wg.Done()
	for ev := range tp.ch {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := tp.publisher.Publish(ctx, kafka.TopicAgentTraceCompleted, ev.SessionId, ev); err != nil {
			tp.log.Error("trace publish failed", "err", err, "event_id", ev.EventId)
		}
		cancel()
	}
}

// Flush stops the worker after draining pending events.
func (tp *TracePublisher) Flush() {
	tp.once.Do(func() { close(tp.ch) })
	tp.wg.Wait()
}
