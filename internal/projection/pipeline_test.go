package projection

import (
	"context"
	"testing"

	"github.com/aes-platform/aes/internal/repository"
)

// fakeStore implements ArtifactSource for pipeline tests.
type fakeStore struct {
	artifacts []repository.Artifact
	// captured filters
	lastFilter repository.ListFilter
	searched   [][]float32
}

func (f *fakeStore) List(_ context.Context, filter repository.ListFilter) ([]repository.Artifact, error) {
	f.lastFilter = filter
	var out []repository.Artifact
	for _, a := range f.artifacts {
		if filter.OntologyRef != "" && !contains(a.OntologyRefs, filter.OntologyRef) {
			continue
		}
		if filter.Status != "" && a.Status != filter.Status {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

func (f *fakeStore) SearchByEmbedding(_ context.Context, emb []float32, topK int, minSim float64) ([]repository.SearchResult, error) {
	f.searched = append(f.searched, emb)
	var out []repository.SearchResult
	for i, a := range f.artifacts {
		out = append(out, repository.SearchResult{Artifact: a, Similarity: 1.0 - float64(i)*0.1})
		if len(out) >= topK {
			break
		}
	}
	return out, nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func art(name string, status repository.Status, refs ...string) repository.Artifact {
	return repository.Artifact{
		ID: "id-" + name, Name: name, Type: repository.TypeSkill,
		Status: status, OntologyRefs: refs,
		Description: "tool " + name,
	}
}

func TestStatusPriority(t *testing.T) {
	arts := []repository.Artifact{
		art("exp", repository.StatusExperimental),
		art("appr", repository.StatusApproved),
		art("verif", repository.StatusVerified),
	}
	ranked := RankByBusinessRules(arts)
	if ranked[0].Name != "appr" || ranked[1].Name != "verif" || ranked[2].Name != "exp" {
		t.Errorf("order = %s,%s,%s; want appr,verif,exp", ranked[0].Name, ranked[1].Name, ranked[2].Name)
	}
}

func TestDeprecatedAndDraftExcluded(t *testing.T) {
	arts := []repository.Artifact{
		art("dep", repository.StatusDeprecated),
		art("rej", repository.StatusRejected),
		art("draft", repository.StatusDraft),
		art("ok", repository.StatusApproved),
	}
	ranked := RankByBusinessRules(arts)
	if len(ranked) != 1 || ranked[0].Name != "ok" {
		t.Errorf("ranked = %v, want only 'ok'", names(ranked))
	}
}

func TestBudgetLimitsCount(t *testing.T) {
	arts := []repository.Artifact{
		art("a", repository.StatusApproved),
		art("b", repository.StatusApproved),
		art("c", repository.StatusApproved),
	}
	got := ApplyBudget(arts, Budget{MaxTools: 2, MaxTokens: 100000})
	if len(got) != 2 {
		t.Errorf("len = %d, want 2", len(got))
	}
}

func TestBudgetLimitsTokens(t *testing.T) {
	big := art("big", repository.StatusApproved)
	big.Description = string(make([]byte, 4000)) // ~1000 tokens
	small := art("small", repository.StatusApproved)

	got := ApplyBudget([]repository.Artifact{big, small}, Budget{MaxTools: 10, MaxTokens: 500})
	// big exceeds budget alone; small fits after skip
	for _, a := range got {
		if a.Name == "big" {
			t.Error("oversized tool not excluded by token budget")
		}
	}
	if len(got) != 1 || got[0].Name != "small" {
		t.Errorf("got %v, want [small]", names(got))
	}
}

func TestBudgetZeroMeansDefaults(t *testing.T) {
	arts := []repository.Artifact{art("a", repository.StatusApproved)}
	got := ApplyBudget(arts, Budget{})
	if len(got) != 1 {
		t.Errorf("zero budget should use defaults, got %d tools", len(got))
	}
}

func TestPipelineEndToEnd(t *testing.T) {
	store := &fakeStore{artifacts: []repository.Artifact{
		art("web-fetch", repository.StatusApproved, "domain.web"),
		art("db-query", repository.StatusVerified, "domain.db"),
		art("web-parse", repository.StatusExperimental, "domain.web"),
		art("dead", repository.StatusDeprecated, "domain.web"),
	}}
	p := NewPipeline(store, StaticEmbedder{}, nil)

	tools, err := p.Project(context.Background(), Request{
		OntologyRefs: []string{"domain.web"},
		Context:      "fetch a web page",
		Budget:       Budget{MaxTools: 10, MaxTokens: 10000},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := toolNames(tools)
	for _, n := range got {
		if n == "dead" {
			t.Error("deprecated artifact in projection")
		}
		if n == "db-query" {
			t.Error("ontology filter did not exclude db-query")
		}
	}
	if len(got) != 2 {
		t.Errorf("tools = %v, want web-fetch + web-parse", got)
	}
	// business rules: approved first
	if got[0] != "web-fetch" {
		t.Errorf("first = %s, want web-fetch (approved)", got[0])
	}
}

func TestPipelineEmptyResult(t *testing.T) {
	p := NewPipeline(&fakeStore{}, StaticEmbedder{}, nil)
	tools, err := p.Project(context.Background(), Request{Context: "anything"})
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) != 0 {
		t.Errorf("tools = %d, want 0", len(tools))
	}
}

func names(arts []repository.Artifact) []string {
	var out []string
	for _, a := range arts {
		out = append(out, a.Name)
	}
	return out
}

func toolNames(tools []Tool) []string {
	var out []string
	for _, t := range tools {
		out = append(out, t.Name)
	}
	return out
}
