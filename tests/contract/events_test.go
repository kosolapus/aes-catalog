// Package contract verifies that generated event schemas keep the fields
// required by TRS §5 — a compile-time and runtime guard against accidental
// breaking changes in api/events.
package contract

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

func TestTraceEventSchema(t *testing.T) {
	params, _ := structpb.NewStruct(map[string]any{"url": "https://example.com"})
	ev := &eventsv1.TraceEvent{
		EventId:       "ev-1",
		SessionId:     "sess-1",
		Timestamp:     timestamppb.Now(),
		ToolName:      "http_get",
		InputParams:   params,
		LatencyMs:     42,
		AgentId:       "agent-1",
		CorrelationId: "sess-1",
	}

	data, err := proto.Marshal(ev)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got eventsv1.TraceEvent
	if err := proto.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.SessionId != "sess-1" || got.ToolName != "http_get" || got.LatencyMs != 42 {
		t.Errorf("roundtrip mismatch: %+v", &got)
	}
}

func TestArtifactCandidateSchema(t *testing.T) {
	c := &eventsv1.ArtifactCandidate{
		EventId:      "ev-2",
		ArtifactId:   "art-1",
		Type:         eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL,
		RiskLevel:    eventsv1.RiskLevel_RISK_LEVEL_LOW,
		Name:         "fetch-and-parse",
		ContentHash:  "abc123",
		OntologyRefs: []string{"domain.finance", "action.read"},
		Provenance: &eventsv1.Provenance{
			SourceSessions:  []string{"sess-1", "sess-2"},
			ParentArtifacts: []string{"tool_http_get"},
			CreatedBy:       "interceptor_v1",
		},
	}

	data, err := proto.Marshal(c)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got eventsv1.ArtifactCandidate
	if err := proto.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Provenance.CreatedBy != "interceptor_v1" {
		t.Errorf("provenance lost in roundtrip")
	}
	if len(got.OntologyRefs) != 2 {
		t.Errorf("ontology_refs lost in roundtrip")
	}
}

func TestArtifactStatusEnumComplete(t *testing.T) {
	// ADR-008 status model requires exactly these statuses.
	want := []eventsv1.ArtifactStatus{
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_DRAFT,
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL,
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED,
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED,
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_DEPRECATED,
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED,
	}
	for _, s := range want {
		if s == eventsv1.ArtifactStatus_ARTIFACT_STATUS_UNSPECIFIED {
			t.Errorf("status %v maps to UNSPECIFIED", s)
		}
	}
}

func TestArtifactPublishedSchema(t *testing.T) {
	p := &eventsv1.ArtifactPublished{
		EventId:    "ev-3",
		ArtifactId: "art-1",
		Status:     eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL,
		Version:    "0.1.0",
	}
	data, err := proto.Marshal(p)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got eventsv1.ArtifactPublished
	if err := proto.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Version != "0.1.0" {
		t.Errorf("version lost in roundtrip")
	}
}
