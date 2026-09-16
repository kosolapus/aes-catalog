package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func setupStore(t *testing.T) *Store {
	t.Helper()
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
	return NewStore(db)
}

func TestMarshalArtifact(t *testing.T) {
	a := Artifact{
		ParametersSchema: map[string]any{"type": "object"},
		Content:          map[string]any{"kind": "dsl_tool"},
		Provenance:       Provenance{CreatedBy: "test"},
		Metrics:          Metrics{UsageCount: 3, SuccessRate: 0.9, AvgLatencyMs: 42},
	}
	params, content, prov, metrics, err := marshalArtifact(a)
	if err != nil {
		t.Fatal(err)
	}
	for _, blob := range [][]byte{params, content, prov, metrics} {
		if len(blob) == 0 {
			t.Error("expected non-empty JSON blob")
		}
	}

	nilArt := Artifact{}
	params, content, _, _, err = marshalArtifact(nilArt)
	if err != nil {
		t.Fatal(err)
	}
	if string(params) != "{}" || string(content) != "{}" {
		t.Errorf("nil maps not normalized: params=%s content=%s", params, content)
	}
}

func TestVectorLiteral(t *testing.T) {
	got := vectorLiteral([]float32{1, 0.5, -1})
	want := "[1,0.5,-1]"
	if got != want {
		t.Errorf("vectorLiteral = %q, want %q", got, want)
	}
	if vectorLiteral(nil) != "[]" {
		t.Error("nil vector should render as empty bracket list")
	}
}

func TestStoreInsertAndUpdate(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	first, err := store.Upsert(ctx, Artifact{
		Name:        "unit-insert",
		Type:        TypeReflex,
		Status:      StatusDraft,
		RiskLevel:   RiskLow,
		Description: "v1",
		Content:     map[string]any{"version": 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == "" || first.ContentHash == "" {
		t.Errorf("insert incomplete: %+v", first)
	}

	same, err := store.Upsert(ctx, Artifact{
		Name:    "unit-insert",
		Type:    TypeReflex,
		Status:  StatusDraft,
		Content: map[string]any{"version": 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if same.Version != first.Version {
		t.Errorf("dedup changed version: %s -> %s", first.Version, same.Version)
	}

	updated, err := store.Upsert(ctx, Artifact{
		Name:    "unit-insert",
		Type:    TypeReflex,
		Status:  StatusDraft,
		Content: map[string]any{"version": 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Version == first.Version {
		t.Error("content change did not bump version")
	}
	if updated.ContentHash == first.ContentHash {
		t.Error("content hash unchanged after update")
	}
}

func TestListApprovedReflexTools(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	a, err := store.Upsert(ctx, Artifact{
		Name: "fetch", Type: TypeTool, Status: StatusDraft,
		Content: map[string]any{"kind": "dsl_tool"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateStatus(ctx, a.ID, StatusVerified); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateStatus(ctx, a.ID, StatusApproved); err != nil {
		t.Fatal(err)
	}

	names, err := store.ListApprovedReflexTools(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "fetch" {
		t.Errorf("names = %v, want [fetch]", names)
	}
}

func TestUpsertRefreshMetadata(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	first, err := store.Upsert(ctx, Artifact{
		Name:        "refresh-meta",
		Type:        TypeSkill,
		Status:      StatusApproved,
		Description: "v1",
		Content:     map[string]any{"steps": []any{map[string]any{"tool": "echo"}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	same, err := store.Upsert(ctx, Artifact{
		Name:        "refresh-meta",
		Type:        TypeSkill,
		Status:      StatusApproved,
		Description: "v1",
		Content:     map[string]any{"steps": []any{map[string]any{"tool": "echo"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if same.Version != first.Version {
		t.Errorf("dedup bumped version: %s -> %s", first.Version, same.Version)
	}

	updated, err := store.Upsert(ctx, Artifact{
		Name:        "refresh-meta",
		Type:        TypeSkill,
		Status:      StatusApproved,
		Description: "v2 description",
		Content:     map[string]any{"steps": []any{map[string]any{"tool": "echo"}}},
	}, UpsertOptions{RefreshMetadata: true})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Description != "v2 description" {
		t.Errorf("description = %q, want v2", updated.Description)
	}
	if updated.Version != first.Version {
		t.Errorf("metadata refresh bumped version: %s -> %s", first.Version, updated.Version)
	}
}
