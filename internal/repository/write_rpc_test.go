package repository

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
	"github.com/aes-platform/aes/pkg/config"
)

func TestWriteRPCs_UpsertTransitionOntologyRefs(t *testing.T) {
	store := setupStore(t)
	srv := NewGRPCServer(store).WithEmbedder((&StaticEmbedder{}).Embed)
	ctx := context.Background()

	content, err := structpb.NewStruct(map[string]any{
		"body": "always apply style", "always_apply": true, "catalog_kind": "rule",
	})
	if err != nil {
		t.Fatal(err)
	}
	up, err := srv.UpsertArtifact(ctx, &repositoryv1.UpsertArtifactRequest{
		Artifact: &repositoryv1.Artifact{
			Name:        "style-rule",
			Type:        eventsv1.ArtifactType_ARTIFACT_TYPE_RULE,
			Status:      eventsv1.ArtifactStatus_ARTIFACT_STATUS_DRAFT,
			Description: "style",
			Content:     content,
		},
	})
	if err != nil {
		t.Fatalf("UpsertArtifact: %v", err)
	}
	id := up.GetArtifact().GetId()
	if id == "" || up.GetArtifact().GetType() != eventsv1.ArtifactType_ARTIFACT_TYPE_RULE {
		t.Fatalf("upsert response = %+v", up.GetArtifact())
	}

	if _, err := srv.TransitionArtifactStatus(ctx, &repositoryv1.TransitionArtifactStatusRequest{
		ArtifactId:   id,
		TargetStatus: "in_review",
		Actor:        "lead",
		Reason:       "ready",
	}); err != nil {
		t.Fatalf("transition in_review: %v", err)
	}
	if _, err := srv.TransitionArtifactStatus(ctx, &repositoryv1.TransitionArtifactStatusRequest{
		ArtifactId: id,
		ToStatus:   "approved",
		Actor:      "lead",
	}); err != nil {
		t.Fatalf("transition approved: %v", err)
	}

	got, err := srv.GetArtifact(ctx, &repositoryv1.GetArtifactRequest{Id: id})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetArtifact().GetStatus() != eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED {
		t.Fatalf("status = %v", got.GetArtifact().GetStatus())
	}

	if _, err := srv.UpdateArtifactOntologyRefs(ctx, &repositoryv1.UpdateArtifactOntologyRefsRequest{
		ArtifactId:   id,
		OntologyRefs: []string{"rule.style", "domain.platform"},
		Actor:        "admin",
		Reason:       "tag",
	}); err != nil {
		t.Fatalf("UpdateArtifactOntologyRefs: %v", err)
	}
	got, err = srv.GetArtifact(ctx, &repositoryv1.GetArtifactRequest{Id: id})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.GetArtifact().GetOntologyRefs()) != 2 {
		t.Fatalf("ontology_refs = %v", got.GetArtifact().GetOntologyRefs())
	}
}

func TestWriteRPCs_ValidationErrors(t *testing.T) {
	store := setupStore(t)
	srv := NewGRPCServer(store)
	ctx := context.Background()

	if _, err := srv.UpsertArtifact(ctx, &repositoryv1.UpsertArtifactRequest{}); err == nil {
		t.Fatal("expected missing artifact error")
	}
	if _, err := srv.TransitionArtifactStatus(ctx, &repositoryv1.TransitionArtifactStatusRequest{
		ArtifactId: "missing", TargetStatus: "approved",
	}); err == nil {
		t.Fatal("expected not found")
	}
	if _, err := srv.TransitionArtifactStatus(ctx, &repositoryv1.TransitionArtifactStatusRequest{
		ArtifactId: "x", TargetStatus: "nope",
	}); err == nil {
		t.Fatal("expected invalid status")
	}
	if _, err := srv.UpdateArtifactOntologyRefs(ctx, &repositoryv1.UpdateArtifactOntologyRefsRequest{}); err == nil {
		t.Fatal("expected missing id")
	}
}

func TestStaticEmbedderAndFromProto(t *testing.T) {
	emb := &StaticEmbedder{}
	vec, err := emb.Embed(context.Background(), "hello catalog")
	if err != nil {
		t.Fatal(err)
	}
	if len(vec) != EmbeddingDim {
		t.Fatalf("dim = %d, want %d", len(vec), EmbeddingDim)
	}

	if typeFromProto(eventsv1.ArtifactType_ARTIFACT_TYPE_PACKAGE) != TypePackage {
		t.Fatal("package type")
	}
	if typeFromProto(eventsv1.ArtifactType_ARTIFACT_TYPE_OPENSPEC_CHANGE) != TypeOpenSpecChange {
		t.Fatal("openspec type")
	}
	if statusFromProto(eventsv1.ArtifactStatus_ARTIFACT_STATUS_ARCHIVED) != StatusDeprecated {
		t.Fatal("archived status")
	}
	if riskFromProto(eventsv1.RiskLevel_RISK_LEVEL_HIGH) != RiskHigh {
		t.Fatal("risk")
	}

	cfg := config.New("repository")
	if NewEmbedderFromConfig(cfg, nil) == nil {
		t.Fatal("static embedder from config")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"embedding": []float64{0.1, 0.2}}},
		})
	}))
	t.Cleanup(srv.Close)
	httpEmb := NewHTTPEmbedder(srv.URL, "test-model", "key", srv.Client(), nil)
	got, err := httpEmb.Embed(context.Background(), "hi")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != EmbeddingDim || got[0] == 0 {
		t.Fatalf("http embed = %v", got[:3])
	}
	if len(normalizeEmbedding([]float32{1, 2})) != EmbeddingDim {
		t.Fatal("normalizeEmbedding")
	}
}

func TestReindexAndMapWriteErr(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()
	if _, err := store.Upsert(ctx, Artifact{
		Name: "reindex-me", Type: TypeTool, Status: StatusDraft,
		Content: map[string]any{"kind": "dsl"}, Provenance: Provenance{CreatedBy: "t"},
	}); err != nil {
		t.Fatal(err)
	}
	n, err := store.ReindexEmbeddings(ctx, StaticEmbedder{}.Embed, 10)
	if err != nil || n < 1 {
		t.Fatalf("reindex = %d err=%v", n, err)
	}
	srv := NewGRPCServer(store).WithEmbedder(StaticEmbedder{}.Embed)
	resp, err := srv.ReindexEmbeddings(ctx, &repositoryv1.ReindexEmbeddingsRequest{})
	if err != nil || resp.GetReindexed() < 1 {
		t.Fatalf("grpc reindex = %+v err=%v", resp, err)
	}

	if err := mapWriteErr(nil); err != nil {
		t.Fatal(err)
	}
	st, _ := status.FromError(mapWriteErr(ErrNotFound))
	if st.Code() != codes.NotFound {
		t.Fatalf("not found code = %v", st.Code())
	}
	st, _ = status.FromError(mapWriteErr(errors.New("invalid status transition: draft -> archived")))
	if st.Code() != codes.FailedPrecondition {
		t.Fatalf("transition code = %v", st.Code())
	}
	st, _ = status.FromError(mapWriteErr(errors.New("boom")))
	if st.Code() != codes.Internal {
		t.Fatalf("internal code = %v", st.Code())
	}
}
