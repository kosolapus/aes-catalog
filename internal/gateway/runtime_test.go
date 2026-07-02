package gateway

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
)

// fakeRepoClient serves canned artifacts by name.
type fakeRepoClient struct {
	repositoryv1.RepositoryServiceClient
	artifacts map[string]*repositoryv1.Artifact
}

func (f *fakeRepoClient) ListArtifacts(_ context.Context, req *repositoryv1.ListArtifactsRequest, _ ...grpc.CallOption) (*repositoryv1.ListArtifactsResponse, error) {
	if a, ok := f.artifacts[req.GetName()]; ok {
		return &repositoryv1.ListArtifactsResponse{Artifacts: []*repositoryv1.Artifact{a}}, nil
	}
	return &repositoryv1.ListArtifactsResponse{}, nil
}

func (f *fakeRepoClient) GetArtifact(_ context.Context, _ *repositoryv1.GetArtifactRequest, _ ...grpc.CallOption) (*repositoryv1.GetArtifactResponse, error) {
	return nil, status.Error(codes.NotFound, "not found")
}

func skillArtifact(t *testing.T, name string, artStatus eventsv1.ArtifactStatus, steps []any) *repositoryv1.Artifact {
	t.Helper()
	content, err := structpb.NewStruct(map[string]any{"steps": steps})
	if err != nil {
		t.Fatal(err)
	}
	return &repositoryv1.Artifact{
		Name:    name,
		Type:    eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL,
		Status:  artStatus,
		Version: "1.2.0",
		Content: content,
	}
}

func newRuntime(t *testing.T, artifacts map[string]*repositoryv1.Artifact) (*ArtifactExecutor, *fakeExecutor) {
	t.Helper()
	primitives := &fakeExecutor{results: map[string]map[string]any{
		"fetch": {"body": "raw"},
		"parse": {"data": "parsed"},
		"store": {"stored": true},
	}}
	return NewArtifactExecutor(&fakeRepoClient{artifacts: artifacts}, primitives), primitives
}

// TestArtifactExecutorRunsSkillSteps covers P7 / TRS §4.6: a Skill from
// the repository executes as a sequence of primitive tool calls.
func TestArtifactExecutorRunsSkillSteps(t *testing.T) {
	skill := skillArtifact(t, "fetch-then-parse-then-store",
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED,
		[]any{
			map[string]any{"tool": "fetch", "constants": map[string]any{"timeout": 30.0}},
			map[string]any{"tool": "parse"},
			map[string]any{"tool": "store"},
		})
	exec, primitives := newRuntime(t, map[string]*repositoryv1.Artifact{skill.GetName(): skill})

	out, err := exec.Execute(context.Background(), Session{ID: "s"}, "fetch-then-parse-then-store",
		map[string]any{"url": "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}

	// First call is the delegate probe for the artifact name itself.
	if got := primitives.calls; len(got) != 4 || got[1] != "fetch" || got[2] != "parse" || got[3] != "store" {
		t.Errorf("primitive calls = %v", got)
	}
	if out["artifact"] != "fetch-then-parse-then-store" || out["version"] != "1.2.0" {
		t.Errorf("result meta = %v", out)
	}
	result, _ := out["result"].(map[string]any)
	if result["stored"] != true {
		t.Errorf("final result = %v", result)
	}
	if steps, _ := out["steps"].([]any); len(steps) != 3 {
		t.Errorf("step outputs = %v", out["steps"])
	}
}

func TestArtifactExecutorPrefersBuiltins(t *testing.T) {
	exec, primitives := newRuntime(t, nil)
	out, err := exec.Execute(context.Background(), Session{}, "fetch", nil)
	if err != nil {
		t.Fatal(err)
	}
	if out["body"] != "raw" {
		t.Errorf("out = %v", out)
	}
	if len(primitives.calls) != 1 {
		t.Errorf("calls = %v", primitives.calls)
	}
}

func TestArtifactExecutorUnknownTool(t *testing.T) {
	exec, _ := newRuntime(t, nil)
	_, err := exec.Execute(context.Background(), Session{}, "missing", nil)
	if !errors.Is(err, ErrToolNotFound) {
		t.Errorf("err = %v, want ErrToolNotFound", err)
	}
}

func TestArtifactExecutorRefusesDraft(t *testing.T) {
	draft := skillArtifact(t, "unsafe-draft", eventsv1.ArtifactStatus_ARTIFACT_STATUS_DRAFT,
		[]any{map[string]any{"tool": "fetch"}})
	exec, primitives := newRuntime(t, map[string]*repositoryv1.Artifact{draft.GetName(): draft})

	_, err := exec.Execute(context.Background(), Session{}, "unsafe-draft", nil)
	if err == nil {
		t.Fatal("draft artifact executed")
	}
	// Only the delegate probe for the name itself; no step execution.
	if len(primitives.calls) != 1 {
		t.Errorf("primitives reached: %v", primitives.calls)
	}
}

func TestArtifactExecutorFailingStepAborts(t *testing.T) {
	skill := skillArtifact(t, "fetch-then-boom", eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED,
		[]any{
			map[string]any{"tool": "fetch"},
			map[string]any{"tool": "boom"}, // not registered -> fails
			map[string]any{"tool": "store"},
		})
	exec, primitives := newRuntime(t, map[string]*repositoryv1.Artifact{skill.GetName(): skill})

	_, err := exec.Execute(context.Background(), Session{}, "fetch-then-boom", nil)
	if err == nil {
		t.Fatal("failing step did not abort execution")
	}
	// Probe + fetch + boom attempt; store never runs.
	if len(primitives.calls) != 3 {
		t.Errorf("calls = %v, want probe,fetch,boom only", primitives.calls)
	}
}
