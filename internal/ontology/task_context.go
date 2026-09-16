package ontology

import (
	"fmt"
	"strings"
)

// TaskContextInput mirrors the aes_set_task_context JSON schema (ADR-018).
type TaskContextInput struct {
	Domain          string   `json:"domain"`
	Stack           []string `json:"stack"`
	SkillLevel      string   `json:"skill_level"`
	Methodology     string   `json:"methodology"`
	RiskTolerance   string   `json:"risk_tolerance"`
	Responsibility  string   `json:"responsibility"`
}

// ResolveTaskContext maps structured task context to ontology_refs (deterministic).
func ResolveTaskContext(in TaskContextInput) ([]string, error) {
	var refs []string
	seen := map[string]bool{}
	add := func(ref string) {
		if ref == "" || seen[ref] {
			return
		}
		seen[ref] = true
		refs = append(refs, ref)
	}

	if in.Domain == "" {
		return nil, fmt.Errorf("task context: domain is required")
	}
	add("domain." + normalizeToken(in.Domain))

	for _, item := range in.Stack {
		add("stack." + normalizeToken(item))
	}

	switch strings.ToLower(strings.TrimSpace(in.SkillLevel)) {
	case "junior", "jr":
		add("level.junior")
	case "mid", "middle", "intermediate":
		add("level.mid")
	case "senior", "sr":
		add("level.senior")
	case "":
	default:
		add("level." + normalizeToken(in.SkillLevel))
	}

	switch strings.ToLower(strings.TrimSpace(in.Methodology)) {
	case "tdd", "test-driven", "test_driven":
		add("method.tdd")
	case "exploratory", "explore":
		add("method.exploratory")
	case "":
	default:
		add("method." + normalizeToken(in.Methodology))
	}

	switch strings.ToLower(strings.TrimSpace(in.RiskTolerance)) {
	case "low":
		add("risk.low")
	case "medium", "med":
		add("risk.medium")
	case "high":
		add("risk.high")
	case "":
		add("risk.low")
	default:
		add("risk." + normalizeToken(in.RiskTolerance))
	}

	switch strings.ToLower(strings.TrimSpace(in.Responsibility)) {
	case "read", "read_only", "readonly":
		add("action.read")
	case "write", "mutating":
		add("action.write")
	case "read_write", "read-write", "readwrite":
		add("action.read_write")
		add("action.read")
		add("action.write")
	case "":
		add("action.read")
	default:
		add("action." + normalizeToken(in.Responsibility))
	}

	if len(refs) == 0 {
		return nil, fmt.Errorf("task context: no ontology refs resolved")
	}
	return refs, nil
}

func normalizeToken(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")
	return s
}

// NormalizeToken canonicalizes task-context tokens for ontology ref matching.
func NormalizeToken(s string) string {
	return normalizeToken(s)
}
