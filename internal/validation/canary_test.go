package validation

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

// recordingPublisher captures topic -> messages.
type recordingPublisher struct {
	mu     sync.Mutex
	byTopic map[string][]proto.Message
}

func newRecordingPublisher() *recordingPublisher {
	return &recordingPublisher{byTopic: map[string][]proto.Message{}}
}

func (r *recordingPublisher) Publish(_ context.Context, topic, _ string, msg proto.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byTopic[topic] = append(r.byTopic[topic], proto.Clone(msg))
	return nil
}

func (r *recordingPublisher) topic(name string) []proto.Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.byTopic[name]
}

type fakeMetrics struct {
	errorRate float64
	usage     int64
	latencyMs int64
}

func (f *fakeMetrics) ArtifactMetrics(_ context.Context, _ string) (ArtifactUsage, error) {
	return ArtifactUsage{ErrorRate: f.errorRate, UsageCount: f.usage, AvgLatencyMs: f.latencyMs}, nil
}

func TestCanaryInstantPublish(t *testing.T) {
	pub := newRecordingPublisher()
	c := NewCanary(pub, &fakeMetrics{}, CanaryConfig{}, nil)

	err := c.Start(context.Background(), "art-1")
	if err != nil {
		t.Fatal(err)
	}

	validated := pub.topic(kafka.TopicArtifactValidated)
	if len(validated) != 1 {
		t.Fatalf("validated events = %d, want 1", len(validated))
	}
	vr := validated[0].(*eventsv1.ValidationResult)
	if vr.GetNewStatus() != eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL {
		t.Errorf("status = %v, want EXPERIMENTAL", vr.GetNewStatus())
	}
	if vr.GetValidationMode() != string(ModeCanary) {
		t.Errorf("mode = %s", vr.GetValidationMode())
	}

	published := pub.topic(kafka.TopicArtifactPublished)
	if len(published) != 1 {
		t.Errorf("published events = %d, want 1", len(published))
	}
}

func TestCanaryPromoteToVerified(t *testing.T) {
	pub := newRecordingPublisher()
	metrics := &fakeMetrics{errorRate: 0.01, usage: 100}
	c := NewCanary(pub, metrics, CanaryConfig{MinUsage: 50, MaxErrorRate: 0.05}, nil)

	decided, err := c.Check(context.Background(), "art-1")
	if err != nil {
		t.Fatal(err)
	}
	if !decided {
		t.Fatal("canary not decided with enough usage")
	}

	validated := pub.topic(kafka.TopicArtifactValidated)
	if len(validated) != 1 {
		t.Fatalf("validated = %d", len(validated))
	}
	vr := validated[0].(*eventsv1.ValidationResult)
	if vr.GetNewStatus() != eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED {
		t.Errorf("status = %v, want VERIFIED", vr.GetNewStatus())
	}
}

func TestCanaryAutoRollback(t *testing.T) {
	pub := newRecordingPublisher()
	metrics := &fakeMetrics{errorRate: 0.5, usage: 10}
	c := NewCanary(pub, metrics, CanaryConfig{MinUsage: 50, MaxErrorRate: 0.05}, nil)

	decided, err := c.Check(context.Background(), "art-1")
	if err != nil {
		t.Fatal(err)
	}
	if !decided {
		t.Fatal("canary not decided on high error rate")
	}

	deprecated := pub.topic(kafka.TopicArtifactDeprecated)
	if len(deprecated) != 1 {
		t.Fatalf("deprecated events = %d, want 1 (rollback)", len(deprecated))
	}
}

// TestCanaryRollbackOnLatency covers P1 / ADR-009: latency breach rolls
// the canary back even with a clean error rate.
func TestCanaryRollbackOnLatency(t *testing.T) {
	pub := newRecordingPublisher()
	metrics := &fakeMetrics{errorRate: 0.0, usage: 10, latencyMs: 9000}
	c := NewCanary(pub, metrics, CanaryConfig{MinUsage: 50, MaxErrorRate: 0.05, MaxLatencyMs: 2000}, nil)

	decided, err := c.Check(context.Background(), "art-1")
	if err != nil {
		t.Fatal(err)
	}
	if !decided {
		t.Fatal("canary not decided on latency breach")
	}
	deprecated := pub.topic(kafka.TopicArtifactDeprecated)
	if len(deprecated) != 1 {
		t.Fatalf("deprecated events = %d, want 1 (latency rollback)", len(deprecated))
	}
	dep := deprecated[0].(*eventsv1.ArtifactDeprecated)
	if !strings.Contains(dep.GetReason(), "latency") {
		t.Errorf("reason = %q, want latency mention", dep.GetReason())
	}
}

func TestCanaryLatencyIgnoredWithoutTraffic(t *testing.T) {
	pub := newRecordingPublisher()
	// Zero usage: latency column is meaningless, no decision expected.
	metrics := &fakeMetrics{errorRate: 0, usage: 0, latencyMs: 9000}
	c := NewCanary(pub, metrics, CanaryConfig{MinUsage: 50, MaxErrorRate: 0.05, MaxLatencyMs: 2000}, nil)

	decided, err := c.Check(context.Background(), "art-1")
	if err != nil {
		t.Fatal(err)
	}
	if decided {
		t.Error("canary decided without any traffic")
	}
}

// TestCanaryRunMonitorDecides covers E06-F02-T02: the background monitor
// promotes a watched canary and removes it from the watch set.
func TestCanaryRunMonitorDecides(t *testing.T) {
	pub := newRecordingPublisher()
	metrics := &fakeMetrics{errorRate: 0.0, usage: 100}
	c := NewCanary(pub, metrics, CanaryConfig{MinUsage: 50, MaxErrorRate: 0.05}, nil)

	if err := c.Start(context.Background(), "art-1"); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		c.RunMonitor(ctx, time.Millisecond)
		close(done)
	}()

	deadline := time.After(2 * time.Second)
	// Start emits one validated (EXPERIMENTAL); promotion adds another.
	for len(pub.topic(kafka.TopicArtifactValidated)) < 2 {
		select {
		case <-deadline:
			t.Fatal("monitor never promoted the canary")
		case <-time.After(5 * time.Millisecond):
		}
	}
	cancel()
	<-done

	events := pub.topic(kafka.TopicArtifactValidated)
	last := events[len(events)-1].(*eventsv1.ValidationResult)
	if last.GetNewStatus() != eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED {
		t.Errorf("final status = %v, want VERIFIED", last.GetNewStatus())
	}
	c.mu.Lock()
	watching := len(c.watching)
	c.mu.Unlock()
	if watching != 0 {
		t.Errorf("watch set = %d entries after decision, want 0", watching)
	}
}

func TestCanaryKeepsWaiting(t *testing.T) {
	pub := newRecordingPublisher()
	metrics := &fakeMetrics{errorRate: 0.0, usage: 3}
	c := NewCanary(pub, metrics, CanaryConfig{MinUsage: 50, MaxErrorRate: 0.05}, nil)

	decided, err := c.Check(context.Background(), "art-1")
	if err != nil {
		t.Fatal(err)
	}
	if decided {
		t.Error("canary decided with insufficient usage and low errors")
	}
	if len(pub.topic(kafka.TopicArtifactValidated)) != 0 {
		t.Error("events published while still monitoring")
	}
}
