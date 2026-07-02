package repository

import (
	"context"
	"testing"

	"google.golang.org/protobuf/types/known/structpb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

// fakeUpserter records calls in place of the PG store.
type fakeUpserter struct {
	upserts   []Artifact
	statusSet map[string]Status
	byName    map[string]Artifact
	usages    []usageRec
}

func newFakeUpserter() *fakeUpserter {
	return &fakeUpserter{statusSet: map[string]Status{}, byName: map[string]Artifact{}}
}

func (f *fakeUpserter) Upsert(_ context.Context, a Artifact) (Artifact, error) {
	f.upserts = append(f.upserts, a)
	if a.ID == "" {
		a.ID = "generated-" + a.Name
	}
	f.byName[a.Name] = a
	return a, nil
}

func (f *fakeUpserter) UpdateStatus(_ context.Context, id string, to Status) error {
	f.statusSet[id] = to
	return nil
}

type usageRec struct {
	tool      string
	success   bool
	latencyMs int64
}

func (f *fakeUpserter) RecordUsage(_ context.Context, tool string, success bool, latencyMs int64) error {
	f.usages = append(f.usages, usageRec{tool: tool, success: success, latencyMs: latencyMs})
	return nil
}

func TestConsumeCandidateCreatesDraft(t *testing.T) {
	store := newFakeUpserter()
	h := NewEventHandler(store, nil)

	params, _ := structpb.NewStruct(map[string]any{"type": "object"})
	content, _ := structpb.NewStruct(map[string]any{"steps": []any{"a"}})
	candidate := &eventsv1.ArtifactCandidate{
		EventId:      "ev-1",
		ArtifactId:   "art-1",
		Type:         eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL,
		RiskLevel:    eventsv1.RiskLevel_RISK_LEVEL_MEDIUM,
		Name:         "candidate-skill",
		Description:  "auto-mined",
		ParametersSchema: params,
		Content:      content,
		OntologyRefs: []string{"domain.web"},
		Provenance: &eventsv1.Provenance{
			SourceSessions: []string{"sess-1"},
			CreatedBy:      "interceptor_v1",
		},
	}
	data, _ := kafka.Encode(candidate)

	if err := h.HandleCandidateCreated(context.Background(), data); err != nil {
		t.Fatalf("handle: %v", err)
	}

	if len(store.upserts) != 1 {
		t.Fatalf("upserts = %d, want 1", len(store.upserts))
	}
	got := store.upserts[0]
	if got.Status != StatusDraft {
		t.Errorf("status = %s, want draft", got.Status)
	}
	if got.Type != TypeSkill || got.RiskLevel != RiskMedium {
		t.Errorf("type/risk = %s/%s", got.Type, got.RiskLevel)
	}
	if got.Provenance.CreatedBy != "interceptor_v1" {
		t.Error("provenance lost")
	}
}

func TestConsumeCandidateInvalidPayload(t *testing.T) {
	h := NewEventHandler(newFakeUpserter(), nil)
	// Valid proto bytes but empty required fields -> validation error.
	empty, _ := kafka.Encode(&eventsv1.ArtifactCandidate{EventId: "ev-2"})
	if err := h.HandleCandidateCreated(context.Background(), empty); err == nil {
		t.Error("candidate without name/type accepted")
	}
}

// TestConsumeTraceRecordsUsage covers P1: agent traces feed artifact
// metrics used by canary monitoring.
func TestConsumeTraceRecordsUsage(t *testing.T) {
	store := newFakeUpserter()
	h := NewEventHandler(store, nil)

	ok, _ := kafka.Encode(&eventsv1.TraceEvent{
		EventId: "tr-1", SessionId: "s", ToolName: "fetch", LatencyMs: 120,
	})
	failed, _ := kafka.Encode(&eventsv1.TraceEvent{
		EventId: "tr-2", SessionId: "s", ToolName: "fetch", LatencyMs: 300, ErrorCode: "TIMEOUT",
	})
	if err := h.HandleTrace(context.Background(), ok); err != nil {
		t.Fatal(err)
	}
	if err := h.HandleTrace(context.Background(), failed); err != nil {
		t.Fatal(err)
	}

	if len(store.usages) != 2 {
		t.Fatalf("usage records = %d, want 2", len(store.usages))
	}
	if !store.usages[0].success || store.usages[0].latencyMs != 120 {
		t.Errorf("first usage = %+v", store.usages[0])
	}
	if store.usages[1].success {
		t.Error("errored trace recorded as success")
	}

	// Traces without a tool name are ignored, not failed.
	empty, _ := kafka.Encode(&eventsv1.TraceEvent{EventId: "tr-3", SessionId: "s"})
	if err := h.HandleTrace(context.Background(), empty); err != nil {
		t.Errorf("empty tool trace: %v", err)
	}
	if len(store.usages) != 2 {
		t.Error("empty tool trace recorded")
	}
}

func TestConsumeValidationResultUpdatesStatus(t *testing.T) {
	store := newFakeUpserter()
	h := NewEventHandler(store, nil)

	res := &eventsv1.ValidationResult{
		EventId:    "ev-3",
		ArtifactId: "art-1",
		NewStatus:  eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED,
	}
	data, _ := kafka.Encode(res)

	if err := h.HandleValidated(context.Background(), data); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if store.statusSet["art-1"] != StatusVerified {
		t.Errorf("status = %s, want verified", store.statusSet["art-1"])
	}
}
