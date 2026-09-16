package ontology

import (
	"context"
	"testing"

	"github.com/aes-platform/aes/internal/repository"
)

func TestLLMTaggerFallback(t *testing.T) {
	a := repository.Artifact{
		Name:        "unknown-widget",
		Description: "does something unclear",
		Type:        repository.TypeSkill,
	}
	result := HeuristicTag(a)
	if result.Confidence >= LLMTagThreshold {
		t.Fatalf("expected low confidence for sparse artifact, got %v", result.Confidence)
	}
	if err := ApplyTagging(context.Background(), &a, nil); err != nil {
		t.Fatal(err)
	}
	if len(a.OntologyRefs) == 0 {
		t.Fatal("expected heuristic refs when LLM tagger is nil")
	}
}
