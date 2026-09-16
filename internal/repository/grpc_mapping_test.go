package repository

import (
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

func TestTypeToProto(t *testing.T) {
	cases := []struct {
		in   Type
		want eventsv1.ArtifactType
	}{
		{TypeTool, eventsv1.ArtifactType_ARTIFACT_TYPE_TOOL},
		{TypeSkill, eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL},
		{TypeRoutine, eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE},
		{TypeReflex, eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX},
		{TypeRule, eventsv1.ArtifactType_ARTIFACT_TYPE_RULE},
		{TypePrompt, eventsv1.ArtifactType_ARTIFACT_TYPE_PROMPT},
		{TypePackage, eventsv1.ArtifactType_ARTIFACT_TYPE_PACKAGE},
		{TypeOpenSpecChange, eventsv1.ArtifactType_ARTIFACT_TYPE_OPENSPEC_CHANGE},
		{Type("bogus"), eventsv1.ArtifactType_ARTIFACT_TYPE_UNSPECIFIED},
	}
	for _, tc := range cases {
		if got := typeToProto(tc.in); got != tc.want {
			t.Errorf("typeToProto(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestStatusToProto(t *testing.T) {
	cases := []struct {
		in   Status
		want eventsv1.ArtifactStatus
	}{
		{StatusDraft, eventsv1.ArtifactStatus_ARTIFACT_STATUS_DRAFT},
		{StatusExperimental, eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL},
		{StatusVerified, eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED},
		{StatusApproved, eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED},
		{StatusDeprecated, eventsv1.ArtifactStatus_ARTIFACT_STATUS_DEPRECATED},
		{StatusRejected, eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED},
		{StatusInReview, eventsv1.ArtifactStatus_ARTIFACT_STATUS_IN_REVIEW},
		{StatusArchived, eventsv1.ArtifactStatus_ARTIFACT_STATUS_ARCHIVED},
		{Status("nope"), eventsv1.ArtifactStatus_ARTIFACT_STATUS_UNSPECIFIED},
	}
	for _, tc := range cases {
		if got := statusToProto(tc.in); got != tc.want {
			t.Errorf("statusToProto(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestStatusFromProto(t *testing.T) {
	cases := []struct {
		in   eventsv1.ArtifactStatus
		want Status
	}{
		{eventsv1.ArtifactStatus_ARTIFACT_STATUS_DRAFT, StatusDraft},
		{eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED, StatusApproved},
		{eventsv1.ArtifactStatus_ARTIFACT_STATUS_DEPRECATED, StatusDeprecated},
		{eventsv1.ArtifactStatus_ARTIFACT_STATUS_UNSPECIFIED, ""},
	}
	for _, tc := range cases {
		if got := statusFromProto(tc.in); got != tc.want {
			t.Errorf("statusFromProto(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRiskToProto(t *testing.T) {
	if riskToProto(RiskLow) != eventsv1.RiskLevel_RISK_LEVEL_LOW {
		t.Error("risk low mapping")
	}
	if riskToProto(RiskMedium) != eventsv1.RiskLevel_RISK_LEVEL_MEDIUM {
		t.Error("risk medium mapping")
	}
	if riskToProto(RiskHigh) != eventsv1.RiskLevel_RISK_LEVEL_HIGH {
		t.Error("risk high mapping")
	}
	if riskToProto(RiskLevel("x")) != eventsv1.RiskLevel_RISK_LEVEL_UNSPECIFIED {
		t.Error("unknown risk mapping")
	}
}

func TestProvenanceToProto(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	pb := provenanceToProto(Provenance{
		SourceSessions:  []string{"s1"},
		ParentArtifacts: []string{"p1"},
		CreatedBy:       "seed",
		PromotionHistory: []PromotionRecord{{
			From: string(StatusDraft), To: string(StatusApproved), At: at,
		}},
	})
	if len(pb.GetPromotionHistory()) != 1 || pb.GetCreatedBy() != "seed" {
		t.Errorf("provenance = %+v", pb)
	}
}

func TestArtifactToProto(t *testing.T) {
	a := Artifact{
		ID: "id-1", Name: "fetch", Type: TypeReflex, Status: StatusApproved,
		RiskLevel: RiskLow, Version: "1.0.0", ContentHash: "abc",
		Description: "fetch tool",
		ParametersSchema: map[string]any{"type": "object"},
		Content:          map[string]any{"kind": "dsl_tool"},
		Provenance:       Provenance{CreatedBy: "seed"},
		Metrics:          Metrics{UsageCount: 1, SuccessRate: 1, AvgLatencyMs: 10},
		CreatedAt:        time.Now(), UpdatedAt: time.Now(),
	}
	pb, err := artifactToProto(a)
	if err != nil {
		t.Fatal(err)
	}
	if pb.GetName() != "fetch" || pb.GetStatus() != eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED {
		t.Errorf("artifact proto = %+v", pb)
	}
}

func TestMapErr(t *testing.T) {
	if mapErr(nil) != nil {
		t.Error("nil should stay nil")
	}
	st, ok := status.FromError(mapErr(ErrNotFound))
	if !ok || st.Code() != codes.NotFound {
		t.Errorf("not found code = %v", st)
	}
	st, ok = status.FromError(mapErr(errors.New("boom")))
	if !ok || st.Code() != codes.Internal {
		t.Errorf("internal code = %v", st)
	}
}
