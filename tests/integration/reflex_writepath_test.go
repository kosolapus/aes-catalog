package integration

import (
	"context"
	"testing"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/testutil"
)

// TestIntegrationConsumePublishedStoresReflexInMinio covers P3 / ADR-005:
// a REFLEX candidate ingested from Kafka has its code offloaded to MinIO;
// PostgreSQL keeps only a code_ref.
func TestIntegrationConsumePublishedStoresReflexInMinio(t *testing.T) {
	db := migratedDB(t)
	endpoint, accessKey, secretKey := testutil.StartMinio(t)
	ctx := context.Background()

	reflexStore, err := repository.NewReflexStore(ctx, endpoint, accessKey, secretKey, false)
	if err != nil {
		t.Fatal(err)
	}

	store := repository.NewStore(db)
	handler := repository.NewEventHandler(store, nil).WithReflexStore(reflexStore)

	const code = "def run(input):\n    return transform(input)\n"
	content, _ := structpb.NewStruct(map[string]any{"code": code, "entrypoint": "run"})
	ev := &eventsv1.ArtifactCandidate{
		EventId:     "reflex-ev-1",
		ArtifactId:  "",
		Type:        eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX,
		RiskLevel:   eventsv1.RiskLevel_RISK_LEVEL_LOW,
		Name:        "transform-input-reflex",
		Description: "compiled reflex",
		Content:     content,
		ContentHash: "reflex-hash-123",
		Provenance:  &eventsv1.Provenance{CreatedBy: "interceptor_v1"},
		CreatedAt:   timestamppb.Now(),
	}
	payload, err := kafka.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	if err := handler.HandleCandidateCreated(ctx, payload); err != nil {
		t.Fatal(err)
	}

	// PG row holds a reference, not the code.
	art, err := store.GetByName(ctx, "transform-input-reflex")
	if err != nil {
		t.Fatal(err)
	}
	if _, hasCode := art.Content["code"]; hasCode {
		t.Error("code still inline in PostgreSQL, want offloaded")
	}
	ref, _ := art.Content["code_ref"].(string)
	if ref == "" {
		t.Fatal("no code_ref in artifact content")
	}

	// MinIO holds the code, retrievable by content hash.
	got, err := reflexStore.Retrieve(ctx, "reflex-hash-123")
	if err != nil {
		t.Fatalf("retrieve from minio: %v", err)
	}
	if string(got) != code {
		t.Errorf("minio code = %q, want %q", got, code)
	}
}
