package interceptor

import (
	"testing"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

func readyPattern(tools ...string) ReadyPattern {
	rp := ReadyPattern{
		Tools:       tools,
		Occurrences: 5,
		Sessions:    []string{"s1", "s2", "s3"},
		ArgSamples:  make([]([]map[string]any), len(tools)),
	}
	for i := range rp.ArgSamples {
		rp.ArgSamples[i] = []map[string]any{
			{"q": "a"}, {"q": "b"},
		}
	}
	return rp
}

func TestBuildSkillCandidate(t *testing.T) {
	c := BuildCandidate(readyPattern("fetch", "parse", "store"))

	if c.GetType() != eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL {
		t.Errorf("type = %v, want SKILL for 3-step pattern", c.GetType())
	}
	if c.GetName() == "" || c.GetArtifactId() == "" || c.GetEventId() == "" {
		t.Error("missing identity fields")
	}
	if c.GetContentHash() == "" {
		t.Error("missing content hash")
	}
	prov := c.GetProvenance()
	if prov.GetCreatedBy() != "interceptor_v1" || len(prov.GetSourceSessions()) != 3 {
		t.Errorf("provenance = %+v", prov)
	}
	steps := c.GetContent().AsMap()["steps"].([]any)
	if len(steps) != 3 {
		t.Errorf("steps = %d, want 3", len(steps))
	}
}

func TestBuildRoutineCandidate(t *testing.T) {
	c := BuildCandidate(readyPattern("a", "b", "c", "d", "e"))
	if c.GetType() != eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE {
		t.Errorf("type = %v, want ROUTINE for 5-step pattern", c.GetType())
	}
}

func TestRiskScoreLowReadOnly(t *testing.T) {
	if r := ScoreRisk([]string{"get_user", "list_items", "read_file"}, 0); r != eventsv1.RiskLevel_RISK_LEVEL_LOW {
		t.Errorf("read-only risk = %v, want LOW", r)
	}
}

func TestRiskScoreMediumMutating(t *testing.T) {
	if r := ScoreRisk([]string{"get_user", "update_record", "read_file"}, 0); r != eventsv1.RiskLevel_RISK_LEVEL_MEDIUM {
		t.Errorf("single-mutation risk = %v, want MEDIUM", r)
	}
}

func TestRiskScoreHighDestructiveOrComplex(t *testing.T) {
	if r := ScoreRisk([]string{"delete_records", "send_email"}, 0); r != eventsv1.RiskLevel_RISK_LEVEL_HIGH {
		t.Errorf("destructive risk = %v, want HIGH", r)
	}
	long := []string{"get_a", "get_b", "get_c", "get_d", "get_e", "get_f", "get_g", "update_x"}
	if r := ScoreRisk(long, 0); r != eventsv1.RiskLevel_RISK_LEVEL_HIGH {
		t.Errorf("complex+mutating risk = %v, want HIGH", r)
	}
}

func TestRiskScoreCostEscalation(t *testing.T) {
	readonly := []string{"get_user", "list_items"}
	// Cost above the threshold escalates one level (P12: cost factor).
	if r := ScoreRisk(readonly, costlyLatencyMs+1); r != eventsv1.RiskLevel_RISK_LEVEL_MEDIUM {
		t.Errorf("costly read-only risk = %v, want MEDIUM", r)
	}
	mutating := []string{"get_user", "update_record"}
	if r := ScoreRisk(mutating, costlyLatencyMs+1); r != eventsv1.RiskLevel_RISK_LEVEL_HIGH {
		t.Errorf("costly mutating risk = %v, want HIGH", r)
	}
	// Cheap patterns keep their base level.
	if r := ScoreRisk(readonly, costlyLatencyMs); r != eventsv1.RiskLevel_RISK_LEVEL_LOW {
		t.Errorf("cheap read-only risk = %v, want LOW", r)
	}
}

func TestDeriveOntologyRefs(t *testing.T) {
	refs := DeriveOntologyRefs([]string{"fetch", "parse", "fetch"})
	want := []string{"tool.fetch", "tool.parse", "action.read"}
	if len(refs) != len(want) {
		t.Fatalf("refs = %v, want %v", refs, want)
	}
	for i := range want {
		if refs[i] != want[i] {
			t.Errorf("refs[%d] = %s, want %s", i, refs[i], want[i])
		}
	}

	refs = DeriveOntologyRefs([]string{"fetch", "update_x"})
	if refs[len(refs)-1] != "action.write" {
		t.Errorf("mutating action ref = %s, want action.write", refs[len(refs)-1])
	}
	refs = DeriveOntologyRefs([]string{"delete_x", "update_y"})
	if refs[len(refs)-1] != "action.delete" {
		t.Errorf("destructive action ref = %s, want action.delete", refs[len(refs)-1])
	}
}

func TestCandidateCarriesOntologyRefs(t *testing.T) {
	c := BuildCandidate(readyPattern("fetch", "parse", "store"))
	if len(c.GetOntologyRefs()) != 4 { // 3 tools + action class
		t.Errorf("ontology_refs = %v", c.GetOntologyRefs())
	}
}

func TestPatternCostFlowsIntoRisk(t *testing.T) {
	p := readyPattern("get_a", "get_b")
	p.AvgLatencyMs = costlyLatencyMs + 1
	if c := BuildCandidate(p); c.GetRiskLevel() != eventsv1.RiskLevel_RISK_LEVEL_MEDIUM {
		t.Errorf("costly candidate risk = %v, want MEDIUM", c.GetRiskLevel())
	}
}

func TestCandidateRiskEmbedded(t *testing.T) {
	c := BuildCandidate(readyPattern("delete_all", "purge"))
	if c.GetRiskLevel() != eventsv1.RiskLevel_RISK_LEVEL_HIGH {
		t.Errorf("risk = %v, want HIGH", c.GetRiskLevel())
	}
}
