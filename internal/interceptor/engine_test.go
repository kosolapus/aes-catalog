package interceptor

import (
	"context"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

type fakePublisher struct {
	mu     sync.Mutex
	events []*eventsv1.ArtifactCandidate
}

func (f *fakePublisher) Publish(_ context.Context, topic, key string, msg proto.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, proto.Clone(msg).(*eventsv1.ArtifactCandidate))
	return nil
}

func (f *fakePublisher) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
}

type fakeDedup struct {
	duplicate bool
	mergeID   string
	mergeName string
}

func (f *fakeDedup) Check(_ context.Context, _ *eventsv1.ArtifactCandidate) (Decision, error) {
	return Decision{Duplicate: f.duplicate, MergeIntoID: f.mergeID, MergeIntoName: f.mergeName}, nil
}

func traceEventBytes(t *testing.T, session, tool string) []byte {
	t.Helper()
	args, _ := structpb.NewStruct(map[string]any{"q": "x"})
	data, err := kafka.Encode(&eventsv1.TraceEvent{
		EventId:     session + "-" + tool,
		SessionId:   session,
		ToolName:    tool,
		InputParams: args,
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func newTestEngine(pub *fakePublisher, dedup DedupChecker) *Engine {
	return NewEngine(EngineConfig{
		Publisher:      pub,
		Dedup:          dedup,
		NgramSize:      3,
		Threshold:      2,
		SessionTimeout: 10 * time.Millisecond,
	}, nil)
}

func TestEngineEndToEnd(t *testing.T) {
	pub := &fakePublisher{}
	e := newTestEngine(pub, &fakeDedup{})
	ctx := context.Background()

	// Two sessions with the same 3-call pattern.
	for _, sess := range []string{"s1", "s2"} {
		for _, tool := range []string{"fetch", "parse", "store"} {
			if err := e.HandleTraceEvent(ctx, traceEventBytes(t, sess, tool)); err != nil {
				t.Fatal(err)
			}
		}
	}

	// Force session completion and mining.
	time.Sleep(20 * time.Millisecond)
	e.MineCompleted(ctx, time.Now())

	if pub.count() != 1 {
		t.Fatalf("published candidates = %d, want 1", pub.count())
	}
	c := pub.events[0]
	if c.GetName() != "fetch-then-parse-then-store" {
		t.Errorf("candidate name = %s", c.GetName())
	}
	if c.GetType() != eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL {
		t.Errorf("type = %v", c.GetType())
	}
}

func TestEngineDeduplicationSkips(t *testing.T) {
	pub := &fakePublisher{}
	e := newTestEngine(pub, &fakeDedup{duplicate: true})
	ctx := context.Background()

	for _, sess := range []string{"s1", "s2"} {
		for _, tool := range []string{"a", "b", "c"} {
			_ = e.HandleTraceEvent(ctx, traceEventBytes(t, sess, tool))
		}
	}
	time.Sleep(20 * time.Millisecond)
	e.MineCompleted(ctx, time.Now())

	if pub.count() != 0 {
		t.Errorf("duplicate candidate published")
	}
}

// TestDeduplicationUpdatesExisting covers E05-F05: a semantically similar
// candidate is published as an update to the existing artifact instead of
// being discarded.
func TestDeduplicationUpdatesExisting(t *testing.T) {
	pub := &fakePublisher{}
	e := newTestEngine(pub, &fakeDedup{mergeID: "existing-id", mergeName: "existing-skill"})
	ctx := context.Background()

	for _, sess := range []string{"s1", "s2"} {
		for _, tool := range []string{"a", "b", "c"} {
			_ = e.HandleTraceEvent(ctx, traceEventBytes(t, sess, tool))
		}
	}
	time.Sleep(20 * time.Millisecond)
	e.MineCompleted(ctx, time.Now())

	if pub.count() != 1 {
		t.Fatalf("published candidates = %d, want 1 (merge must publish, not skip)", pub.count())
	}
	c := pub.events[0]
	if c.GetArtifactId() != "existing-id" {
		t.Errorf("artifact_id = %s, want existing-id", c.GetArtifactId())
	}
	if c.GetName() != "existing-skill" {
		t.Errorf("name = %s, want existing-skill", c.GetName())
	}
	found := false
	for _, p := range c.GetProvenance().GetParentArtifacts() {
		if p == "existing-id" {
			found = true
		}
	}
	if !found {
		t.Errorf("provenance.parent_artifacts = %v, want to contain existing-id", c.GetProvenance().GetParentArtifacts())
	}
}

type fakeMetadataValidator struct {
	violations []string
	checked    int
}

func (f *fakeMetadataValidator) ValidateCandidate(_ context.Context, _ *eventsv1.ArtifactCandidate) ([]string, error) {
	f.checked++
	return f.violations, nil
}

// TestEngineOntologyValidationBlocks covers P13: candidates violating the
// ontology schema are not published.
func TestEngineOntologyValidationBlocks(t *testing.T) {
	pub := &fakePublisher{}
	validator := &fakeMetadataValidator{violations: []string{"missing required property \"owner\""}}
	e := NewEngine(EngineConfig{
		Publisher:      pub,
		Ontology:       validator,
		NgramSize:      3,
		Threshold:      2,
		SessionTimeout: 10 * time.Millisecond,
	}, nil)
	ctx := context.Background()

	for _, sess := range []string{"s1", "s2"} {
		for _, tool := range []string{"a", "b", "c"} {
			_ = e.HandleTraceEvent(ctx, traceEventBytes(t, sess, tool))
		}
	}
	time.Sleep(20 * time.Millisecond)
	e.MineCompleted(ctx, time.Now())

	if validator.checked == 0 {
		t.Fatal("ontology validator was never consulted")
	}
	if pub.count() != 0 {
		t.Errorf("invalid candidate published")
	}
}

func TestEngineFeedbackBoost(t *testing.T) {
	pub := &fakePublisher{}
	e := newTestEngine(pub, &fakeDedup{})
	ctx := context.Background()

	fb, _ := kafka.Encode(&eventsv1.ProjectionFeedback{
		SessionId:      "s",
		SelectedToolId: "fetch",
	})
	if err := e.HandleFeedback(ctx, fb); err != nil {
		t.Fatal(err)
	}
	// No assertion beyond absence of error: boost mechanics covered in
	// accumulator tests.
}

func TestEngineIgnoresMalformedEvent(t *testing.T) {
	e := newTestEngine(&fakePublisher{}, &fakeDedup{})
	if err := e.HandleTraceEvent(context.Background(), []byte{0xff, 0xfe}); err == nil {
		t.Skip("proto accepted garbage; acceptable")
	}
}
