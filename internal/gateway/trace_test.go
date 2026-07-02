package gateway

import (
	"context"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

// capturePublisher records published events.
type capturePublisher struct {
	mu     sync.Mutex
	events []*eventsv1.TraceEvent
}

func (c *capturePublisher) Publish(ctx context.Context, topic, key string, msg proto.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, proto.Clone(msg).(*eventsv1.TraceEvent))
	return nil
}

func (c *capturePublisher) snapshot() []*eventsv1.TraceEvent {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]*eventsv1.TraceEvent{}, c.events...)
}

func TestBuildTraceEvent(t *testing.T) {
	ev := BuildTraceEvent(TraceInput{
		Session:  Session{ID: "sess-1", AgentID: "agent-7"},
		ToolName: "http_get",
		Args:     map[string]any{"url": "https://x"},
		Result:   map[string]any{"status": 200.0},
		Latency:  120 * time.Millisecond,
	})

	if ev.SessionId != "sess-1" || ev.AgentId != "agent-7" {
		t.Errorf("session/agent = %s/%s", ev.SessionId, ev.AgentId)
	}
	if ev.CorrelationId != "sess-1" {
		t.Errorf("correlation_id = %s, want session id", ev.CorrelationId)
	}
	if ev.ToolName != "http_get" || ev.LatencyMs != 120 {
		t.Errorf("tool/latency = %s/%d", ev.ToolName, ev.LatencyMs)
	}
	if ev.EventId == "" {
		t.Error("event_id empty")
	}
	if ev.Timestamp == nil {
		t.Error("timestamp missing")
	}
	if ev.InputParams.AsMap()["url"] != "https://x" {
		t.Error("input params lost")
	}
}

func TestTraceEventErrorCode(t *testing.T) {
	ev := BuildTraceEvent(TraceInput{
		Session:  Session{ID: "s"},
		ToolName: "t",
		Err:      ErrToolNotFound,
	})
	if ev.ErrorCode == "" {
		t.Error("error code missing for failed call")
	}
}

func TestPublishWithScrubbedPII(t *testing.T) {
	pub := &capturePublisher{}
	tp := NewTracePublisher(pub, nil)

	tp.Record(context.Background(), TraceInput{
		Session:  Session{ID: "sess-1"},
		ToolName: "notify",
		Args:     map[string]any{"to": "john@example.com", "body": "call 555-123-4567"},
		Result:   map[string]any{"ok": true},
	})
	tp.Flush()

	events := pub.snapshot()
	if len(events) != 1 {
		t.Fatalf("published = %d, want 1", len(events))
	}
	args := events[0].InputParams.AsMap()
	if args["to"] == "john@example.com" {
		t.Error("email not scrubbed before publish")
	}
	if args["body"] == "call 555-123-4567" {
		t.Error("phone not scrubbed before publish")
	}
}

func TestPublishAsyncNonBlocking(t *testing.T) {
	pub := &capturePublisher{}
	tp := NewTracePublisher(pub, nil)

	start := time.Now()
	for i := 0; i < 100; i++ {
		tp.Record(context.Background(), TraceInput{
			Session:  Session{ID: "s"},
			ToolName: "t",
		})
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Record blocked for %v", elapsed)
	}
	tp.Flush()

	if got := len(pub.snapshot()); got != 100 {
		t.Errorf("published = %d, want 100", got)
	}
}
