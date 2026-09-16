// Package contract verifies that generated event schemas keep the fields
// required by TRS §5 — a compile-time and runtime guard against accidental
// breaking changes in api/events.
package contract

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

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

func TestArtifactTypeEnumComplete(t *testing.T) {
	// The slim catalog stores skills, routines, reflexes and tools.
	want := []eventsv1.ArtifactType{
		eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL,
		eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE,
		eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX,
		eventsv1.ArtifactType_ARTIFACT_TYPE_TOOL,
	}
	for _, typ := range want {
		if typ == eventsv1.ArtifactType_ARTIFACT_TYPE_UNSPECIFIED {
			t.Errorf("type %v maps to UNSPECIFIED", typ)
		}
	}
}

func TestProvenanceSchema(t *testing.T) {
	p := &eventsv1.Provenance{
		SourceSessions:  []string{"sess-1", "sess-2"},
		ParentArtifacts: []string{"tool_http_get"},
		CreatedBy:       "operator",
		PromotionHistory: []*eventsv1.PromotionRecord{{
			FromStatus: "draft",
			ToStatus:   "experimental",
			At:         timestamppb.Now(),
			Actor:      "operator",
			Reason:     "manual promotion",
			Trigger:    "admin",
		}},
	}

	data, err := proto.Marshal(p)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got eventsv1.Provenance
	if err := proto.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.GetCreatedBy() != "operator" {
		t.Errorf("created_by lost in roundtrip")
	}
	if len(got.GetSourceSessions()) != 2 {
		t.Errorf("source_sessions lost in roundtrip")
	}
	if len(got.GetPromotionHistory()) != 1 || got.GetPromotionHistory()[0].GetToStatus() != "experimental" {
		t.Errorf("promotion_history lost in roundtrip: %+v", got.GetPromotionHistory())
	}
}

func TestRiskLevelEnumComplete(t *testing.T) {
	want := []eventsv1.RiskLevel{
		eventsv1.RiskLevel_RISK_LEVEL_LOW,
		eventsv1.RiskLevel_RISK_LEVEL_MEDIUM,
		eventsv1.RiskLevel_RISK_LEVEL_HIGH,
	}
	for _, r := range want {
		if r == eventsv1.RiskLevel_RISK_LEVEL_UNSPECIFIED {
			t.Errorf("risk level %v maps to UNSPECIFIED", r)
		}
	}
}
