package interceptor

import (
	"strings"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/internal/repository"
)

// mutatingPrefixes and destructivePrefixes drive risk scoring
// (E05-F04-T02). Tool naming conventions come from the ontology.
var (
	mutatingPrefixes    = []string{"update_", "create_", "write_", "post_", "put_", "set_", "send_"}
	destructivePrefixes = []string{"delete_", "drop_", "purge_", "remove_", "destroy_"}
)

func hasPrefix(tool string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(tool, p) || strings.HasPrefix(tool, strings.TrimSuffix(p, "_")) {
			return true
		}
	}
	return false
}

// costlyLatencyMs is the average pattern execution time above which the
// cost factor escalates the risk level by one (TRS §4.3: Cost).
const costlyLatencyMs = 10_000

// ScoreRisk classifies a tool sequence: destructive tools or long
// mutating chains are HIGH; any mutation is MEDIUM; read-only is LOW.
// An expensive pattern (avg latency above costlyLatencyMs) is escalated
// one level: costly mistakes are costly to retry.
func ScoreRisk(tools []string, avgLatencyMs int64) eventsv1.RiskLevel {
	mutations := 0
	base := eventsv1.RiskLevel_RISK_LEVEL_LOW
	for _, t := range tools {
		if hasPrefix(t, destructivePrefixes) {
			return eventsv1.RiskLevel_RISK_LEVEL_HIGH
		}
		if hasPrefix(t, mutatingPrefixes) {
			mutations++
		}
	}
	switch {
	case mutations > 0 && len(tools) > 5:
		base = eventsv1.RiskLevel_RISK_LEVEL_HIGH
	case mutations > 0:
		base = eventsv1.RiskLevel_RISK_LEVEL_MEDIUM
	}
	if avgLatencyMs > costlyLatencyMs && base < eventsv1.RiskLevel_RISK_LEVEL_HIGH {
		base++
	}
	return base
}

// DeriveOntologyRefs maps a tool sequence to ontology references so the
// projection operator can filter synthesized artifacts by ontology
// (TRS §4.1/§4.3): one `tool.<name>` ref per unique step plus an
// `action.*` class describing the dominant effect.
func DeriveOntologyRefs(tools []string) []string {
	refs := make([]string, 0, len(tools)+1)
	seen := map[string]bool{}
	action := "action.read"
	for _, t := range tools {
		if !seen[t] {
			seen[t] = true
			refs = append(refs, "tool."+t)
		}
		switch {
		case hasPrefix(t, destructivePrefixes):
			action = "action.delete"
		case hasPrefix(t, mutatingPrefixes) && action != "action.delete":
			action = "action.write"
		}
	}
	return append(refs, action)
}

// skillMaxSteps separates Skills (short compositions) from Routines.
const skillMaxSteps = 3

// BuildCandidate synthesizes an ArtifactCandidate from a mined pattern
// (E05-F04-T01). Constant parameters are baked into step definitions;
// variable ones become the artifact's parameters schema.
func BuildCandidate(p ReadyPattern) *eventsv1.ArtifactCandidate {
	steps := make([]any, len(p.Tools))
	merged := map[string]ParamClass{}
	for i, tool := range p.Tools {
		var classes map[string]ParamClass
		if i < len(p.ArgSamples) {
			classes = ClassifyParams(p.ArgSamples[i])
		}
		step := map[string]any{"tool": tool}
		constants := map[string]any{}
		for name, pc := range classes {
			if pc.Constant {
				constants[name] = pc.Value
			} else {
				merged[name] = pc
			}
		}
		if len(constants) > 0 {
			step["constants"] = constants
		}
		steps[i] = step
	}

	content := map[string]any{"steps": steps}
	contentStruct, _ := structpb.NewStruct(content)
	schemaStruct, _ := structpb.NewStruct(GenerateSchema(merged))

	artifactType := eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE
	if len(p.Tools) <= skillMaxSteps {
		artifactType = eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL
	}

	return &eventsv1.ArtifactCandidate{
		EventId:          uuid.NewString(),
		ArtifactId:       uuid.NewString(),
		Type:             artifactType,
		RiskLevel:        ScoreRisk(p.Tools, p.AvgLatencyMs),
		Name:             strings.Join(p.Tools, "-then-"),
		Description:      "Auto-mined pattern: " + strings.Join(p.Tools, " → "),
		ParametersSchema: schemaStruct,
		Content:          contentStruct,
		ContentHash:      repository.ContentHash(content),
		OntologyRefs:     DeriveOntologyRefs(p.Tools),
		Provenance: &eventsv1.Provenance{
			SourceSessions:  p.Sessions,
			ParentArtifacts: p.Tools,
			CreatedBy:       "interceptor_v1",
		},
		CreatedAt: timestamppb.Now(),
	}
}
