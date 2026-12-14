package ontology

import (
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/repository"
)

func TestResolveTaskContextDataStack(t *testing.T) {
	refs, err := ResolveTaskContext(TaskContextInput{
		Domain:         "data",
		Stack:          []string{"go", "postgres"},
		SkillLevel:     "mid",
		Methodology:    "tdd",
		RiskTolerance:  "low",
		Responsibility: "read",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"domain.data": true, "stack.go": true, "stack.postgres": true,
		"level.mid": true, "method.tdd": true, "risk.low": true, "action.read": true,
	}
	for _, r := range refs {
		if !want[r] {
			t.Errorf("unexpected ref %q", r)
		}
		delete(want, r)
	}
	if len(want) > 0 {
		t.Errorf("missing refs: %v", want)
	}
}

func TestResolveTaskContextStackDoesNotEmitToolRefs(t *testing.T) {
	refs, err := ResolveTaskContext(TaskContextInput{
		Domain: "data",
		Stack:  []string{"fetch", "parse"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range refs {
		if strings.HasPrefix(r, "tool.") {
			t.Fatalf("stack must not resolve to tool refs, got %q", r)
		}
	}
}

func TestResolveTaskContextRequiresDomain(t *testing.T) {
	if _, err := ResolveTaskContext(TaskContextInput{}); err == nil {
		t.Fatal("expected error for missing domain")
	}
}

func TestHeuristicTagsBaselineFetch(t *testing.T) {
	result := HeuristicTag(repositoryArtifact("fetch", "Fetch remote content"))
	foundTool := false
	for _, r := range result.Refs {
		if r == "tool.fetch" {
			foundTool = true
		}
	}
	if !foundTool {
		t.Fatalf("refs = %v, want tool.fetch", result.Refs)
	}
}

func repositoryArtifact(name, desc string) repository.Artifact {
	return repository.Artifact{
		Name: name, Description: desc,
		Content: map[string]any{"kind": "dsl_tool"},
	}
}
