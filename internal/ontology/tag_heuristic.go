package ontology

import (
	"strings"

	"github.com/aes-platform/aes/internal/repository"
)

// TagResult holds heuristic tagging output for one artifact.
type TagResult struct {
	Refs       []string
	Confidence float64
}

// HeuristicTag assigns ontology_refs from artifact metadata (ADR-018 W3).
func HeuristicTag(a repository.Artifact) TagResult {
	refs := append([]string{}, a.OntologyRefs...)
	seen := map[string]bool{}
	for _, r := range refs {
		seen[r] = true
	}
	add := func(ref string) {
		if ref == "" || seen[ref] {
			return
		}
		seen[ref] = true
		refs = append(refs, ref)
	}

	switch a.Type {
	case repository.TypeTool:
		add("DSL_TOOL")
		add("tool." + a.Name)
	case repository.TypeSkill:
		add("Skill")
	case repository.TypeRoutine:
		add("Routine")
	case repository.TypeReflex:
		add("Reflex")
	}

	nameLower := strings.ToLower(a.Name)
	descLower := strings.ToLower(a.Description)
	haystack := nameLower + " " + descLower

	if kind, _ := a.Content["kind"].(string); kind == "dsl_tool" {
		add("DSL_TOOL")
		add("tool." + a.Name)
		add("domain.data")
		add("action.read")
	}

	for _, tool := range []string{"fetch", "parse", "echo", "store", "get_data"} {
		if strings.Contains(haystack, tool) || a.Name == tool {
			add("tool." + tool)
		}
	}

	if strings.HasPrefix(nameLower, "delete_") || strings.Contains(haystack, "destruct") {
		add("action.delete")
		add("risk.high")
	} else if strings.HasPrefix(nameLower, "create_") || strings.HasPrefix(nameLower, "write_") ||
		strings.HasPrefix(nameLower, "update_") || strings.Contains(haystack, "mutat") {
		add("action.write")
		add("risk.medium")
	} else {
		add("action.read")
		add("risk.low")
	}

	confidence := 0.85
	if len(a.OntologyRefs) == 0 {
		confidence = 0.6
	}
	return TagResult{Refs: refs, Confidence: confidence}
}

// LLMTagThreshold is the confidence below which async LLM tagging is suggested.
const LLMTagThreshold = 0.75
