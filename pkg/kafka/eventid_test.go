package kafka

import (
	"testing"

	"google.golang.org/protobuf/proto"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

func TestExtractEventIDFromTrace(t *testing.T) {
	data, _ := proto.Marshal(&eventsv1.TraceEvent{
		EventId:   "ev-123",
		SessionId: "sess-1",
		ToolName:  "fetch",
	})
	if got := ExtractEventID(data); got != "ev-123" {
		t.Errorf("event id = %q, want ev-123", got)
	}
}

func TestExtractEventIDFromCandidate(t *testing.T) {
	data, _ := proto.Marshal(&eventsv1.ArtifactCandidate{
		EventId:    "cand-9",
		ArtifactId: "art-1",
		Name:       "skill",
	})
	if got := ExtractEventID(data); got != "cand-9" {
		t.Errorf("event id = %q, want cand-9", got)
	}
}

func TestExtractEventIDEmptyPayload(t *testing.T) {
	if got := ExtractEventID(nil); got != "" {
		t.Errorf("event id from nil = %q, want empty", got)
	}
	if got := ExtractEventID([]byte{0xff, 0xff}); got != "" {
		t.Errorf("event id from garbage = %q, want empty", got)
	}
}

func TestExtractEventIDMissingField(t *testing.T) {
	// ValidationResult without event_id set: field 1 absent.
	data, _ := proto.Marshal(&eventsv1.ValidationResult{ArtifactId: "a"})
	if got := ExtractEventID(data); got != "" {
		t.Errorf("event id = %q, want empty", got)
	}
}
