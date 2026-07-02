package validation

import (
	"testing"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestReviewCardCallGraph(t *testing.T) {
	content, _ := structpb.NewStruct(map[string]any{
		"steps": []any{
			map[string]any{"tool": "fetch"},
			map[string]any{"tool": "delete_all"},
		},
	})
	schema, _ := structpb.NewStruct(map[string]any{"type": "object"})
	c := &eventsv1.ArtifactCandidate{
		ArtifactId:       "art-1",
		RiskLevel:        eventsv1.RiskLevel_RISK_LEVEL_HIGH,
		Content:          content,
		ParametersSchema: schema,
		Provenance:       &eventsv1.Provenance{SourceSessions: []string{"s1"}, CreatedBy: "interceptor_v1"},
	}

	card := BuildReviewCard(c)

	graph := card["call_graph"].(map[string]any)
	nodes := graph["nodes"].([]any)
	edges := graph["edges"].([]any)
	if len(nodes) != 2 || len(edges) != 1 {
		t.Errorf("graph = %d nodes / %d edges, want 2/1", len(nodes), len(edges))
	}

	risk := card["risk_breakdown"].(map[string]any)
	if risk["level"] != "RISK_LEVEL_HIGH" || risk["step_count"] != 2 {
		t.Errorf("risk = %v", risk)
	}
	if card["param_diff"] == nil {
		t.Error("param_diff missing")
	}
	if card["provenance"] == nil {
		t.Error("provenance missing")
	}
}
