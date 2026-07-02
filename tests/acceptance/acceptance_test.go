// Package acceptance holds the top-level acceptance tests from TRS §14:
// AC-4 (token-cost reduction), dashboards presence (§9) and the compose
// demo startup budget (AC-D1).
package acceptance

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

// repoRoot resolves the repository root from this file's location.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve caller path")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

// TestTokenCostReduction covers AC-4 / TRS §1.3: the projection operator
// must cut the token footprint of the offered toolset by at least 20%
// compared to exposing the full catalog.
func TestTokenCostReduction(t *testing.T) {
	if testing.Short() {
		t.Skip("requires testcontainers")
	}
	dsn := testutil.StartPostgres(t)

	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
	m.Close()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	store := repository.NewStore(db)
	ctx := context.Background()
	emb := projection.StaticEmbedder{}

	// A catalog spread over five domains, four tools each. An agent
	// working in one domain must never pay tokens for the other four.
	domains := []string{"web", "db", "files", "mail", "crm"}
	for _, domain := range domains {
		for i := 0; i < 4; i++ {
			name := fmt.Sprintf("%s-tool-%d", domain, i)
			vec, _ := emb.Embed(ctx, "tool "+name)
			a, err := store.Upsert(ctx, repository.Artifact{
				Name:         name,
				Type:         repository.TypeSkill,
				Status:       repository.StatusDraft,
				Description:  "does " + domain + " work with a reasonably verbose description that costs tokens",
				OntologyRefs: []string{"domain." + domain},
				ParametersSchema: map[string]any{
					"query": map[string]any{"type": "string"},
					"limit": map[string]any{"type": "number"},
				},
				Content:   map[string]any{"steps": []any{map[string]any{"tool": "noop"}}},
				Embedding: vec,
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, st := range []repository.Status{repository.StatusVerified, repository.StatusApproved} {
				if err := store.UpdateStatus(ctx, a.ID, st); err != nil {
					t.Fatal(err)
				}
			}
		}
	}

	svc := projection.NewService(projection.NewPipeline(store, emb, nil), nil, nil, nil)

	sumTokens := func(tools []projection.Tool) int {
		total := 0
		for _, tool := range tools {
			total += tool.EstimatedTokens
		}
		return total
	}

	// Baseline: the whole catalog, as a gateway without projection would
	// expose it.
	baseline, err := svc.Project(ctx, projection.Request{
		AgentID: "baseline-agent",
		Budget:  projection.Budget{MaxTools: 1000, MaxTokens: 1_000_000},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(baseline.Tools) != len(domains)*4 {
		t.Fatalf("baseline tools = %d, want %d", len(baseline.Tools), len(domains)*4)
	}
	baselineTokens := sumTokens(baseline.Tools)

	// Projected: the same agent scoped to one domain with a sane budget.
	projected, err := svc.Project(ctx, projection.Request{
		AgentID:      "scoped-agent",
		Context:      "fetch and process web pages",
		OntologyRefs: []string{"domain.web"},
		Budget:       projection.Budget{MaxTools: 10, MaxTokens: 10_000},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(projected.Tools) == 0 {
		t.Fatal("projection returned no tools")
	}
	projectedTokens := sumTokens(projected.Tools)

	reduction := 1 - float64(projectedTokens)/float64(baselineTokens)
	t.Logf("token cost: baseline=%d projected=%d reduction=%.1f%%",
		baselineTokens, projectedTokens, reduction*100)
	if reduction < 0.20 {
		t.Errorf("token cost reduction = %.1f%%, want >= 20%% (AC-4)", reduction*100)
	}
}

// TestDashboardsExist covers TRS §9: Grafana dashboards ship with the
// repo, parse as valid JSON, contain panels and reference the platform's
// key metrics.
func TestDashboardsExist(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "deploy", "observability", "grafana", "dashboards")
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 4 {
		t.Fatalf("dashboards = %d, want at least 4 (overview, kafka, projection, validation)", len(files))
	}

	var all strings.Builder
	for _, f := range files {
		data, err := os.ReadFile(f) // #nosec G304 -- repo-local test fixture
		if err != nil {
			t.Fatal(err)
		}
		var dash struct {
			Title  string `json:"title"`
			Panels []any  `json:"panels"`
		}
		if err := json.Unmarshal(data, &dash); err != nil {
			t.Errorf("%s: invalid JSON: %v", filepath.Base(f), err)
			continue
		}
		if dash.Title == "" {
			t.Errorf("%s: missing title", filepath.Base(f))
		}
		if len(dash.Panels) == 0 {
			t.Errorf("%s: no panels", filepath.Base(f))
		}
		all.Write(data)
	}

	for _, metric := range []string{
		"aes_kafka_dlq_messages_total",
		"aes_kafka_consumer_lag",
		"aes_projection_cache_hits_total",
		"aes_validation_results_total",
		"aes_interceptor_candidates_published_total",
	} {
		if !strings.Contains(all.String(), metric) {
			t.Errorf("no dashboard references metric %s", metric)
		}
	}
}
