package integration

import (
	"context"
	"math"
	"testing"

	"github.com/aes-platform/aes/internal/repository"
)

// TestIntegrationRecordUsage covers P1: trace-driven incremental metrics
// (usage_count, success_rate, avg_latency_ms) in the artifacts table.
func TestIntegrationRecordUsage(t *testing.T) {
	db := migratedDB(t)
	store := repository.NewStore(db)
	ctx := context.Background()

	art, err := store.Upsert(ctx, repository.Artifact{
		Name: "measured-skill", Type: repository.TypeSkill, Status: repository.StatusExperimental,
		Content: map[string]any{"v": 1.0},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 3 successes at 100ms, 1 failure at 500ms.
	for i := 0; i < 3; i++ {
		if err := store.RecordUsage(ctx, "measured-skill", true, 100); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.RecordUsage(ctx, "measured-skill", false, 500); err != nil {
		t.Fatal(err)
	}
	// Unknown tool is a silent no-op.
	if err := store.RecordUsage(ctx, "nonexistent-tool", true, 10); err != nil {
		t.Fatal(err)
	}

	got, err := store.Get(ctx, art.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Metrics.UsageCount != 4 {
		t.Errorf("usage_count = %d, want 4", got.Metrics.UsageCount)
	}
	if math.Abs(got.Metrics.SuccessRate-0.75) > 1e-6 {
		t.Errorf("success_rate = %f, want 0.75", got.Metrics.SuccessRate)
	}
	if got.Metrics.AvgLatencyMs != 200 {
		t.Errorf("avg_latency_ms = %d, want 200", got.Metrics.AvgLatencyMs)
	}
}
