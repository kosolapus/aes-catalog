package catalog_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func setupFeedback(t *testing.T) (*catalog.FeedbackStore, *repository.Store) {
	t.Helper()
	testutil.SkipIfShort(t)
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
	t.Cleanup(func() { _ = db.Close() })
	return catalog.NewFeedbackStore(db), repository.NewStore(db)
}

func TestFeedbackStore_RateIsPerActorUpsert(t *testing.T) {
	fb, store := setupFeedback(t)
	ctx := context.Background()
	art, err := store.Upsert(ctx, repository.Artifact{
		Name: "review", Type: repository.TypeSkill, Status: repository.StatusPublished,
		Content: map[string]any{"catalog_kind": "skill", "body": "x"},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range []catalog.Rating{
		{ArtifactID: art.ID, Actor: "ann", Score: 5},
		{ArtifactID: art.ID, Actor: "bob", Score: 3, Note: "verbose"},
		{ArtifactID: art.ID, Actor: "ann", Score: 4, Note: "re-rated"}, // replaces ann's 5
	} {
		if _, err := fb.Rate(ctx, r); err != nil {
			t.Fatalf("rate %+v: %v", r, err)
		}
	}
	sum, err := fb.Summary(ctx, art.ID, "ann")
	if err != nil {
		t.Fatal(err)
	}
	if sum.Count != 2 || sum.Average != 3.5 || sum.Mine == nil || sum.Mine.Score != 4 || sum.Mine.Note != "re-rated" {
		t.Fatalf("summary = %+v", sum)
	}

	if _, err := fb.Rate(ctx, catalog.Rating{ArtifactID: art.ID, Actor: "eve", Score: 6}); !errors.Is(err, catalog.ErrInvalidScore) {
		t.Fatalf("score 6 must be rejected, got %v", err)
	}

	if _, err := fb.Comment(ctx, catalog.Comment{ArtifactID: art.ID, Version: art.Version, Actor: "bob", Body: "Needs a Vue example"}); err != nil {
		t.Fatal(err)
	}
	got, err := fb.Get(ctx, art.ID, "bob")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Comments) != 1 || got.Rating.Mine == nil || got.Rating.Mine.Score != 3 {
		t.Fatalf("feedback = %+v", got)
	}

	many, err := fb.Summaries(ctx, []string{art.ID, "00000000-0000-0000-0000-000000000000"})
	if err != nil {
		t.Fatal(err)
	}
	if len(many) != 1 || many[art.ID].Count != 2 {
		t.Fatalf("summaries = %+v", many)
	}
}

func TestFeedbackStore_FeedFiltersByTagAndSince(t *testing.T) {
	fb, store := setupFeedback(t)
	ctx := context.Background()
	vue, err := store.Upsert(ctx, repository.Artifact{
		Name: "vue-review", Type: repository.TypeSkill, Status: repository.StatusPublished,
		OntologyRefs: []string{"domain.frontend", "role.frontend-react"},
		Content:      map[string]any{"catalog_kind": "skill", "body": "x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	qa, err := store.Upsert(ctx, repository.Artifact{
		Name: "qa-guard", Type: repository.TypeRule, Status: repository.StatusPublished,
		OntologyRefs: []string{"role.testing"},
		Content:      map[string]any{"catalog_kind": "rule", "body": "y"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fb.Rate(ctx, catalog.Rating{ArtifactID: vue.ID, Actor: "ann", Score: 4, Note: "нужен пример"}); err != nil {
		t.Fatal(err)
	}
	if _, err := fb.Comment(ctx, catalog.Comment{ArtifactID: vue.ID, Version: vue.Version, Actor: "ann", Body: "сработало на Nuxt"}); err != nil {
		t.Fatal(err)
	}
	if _, err := fb.Comment(ctx, catalog.Comment{ArtifactID: qa.ID, Version: qa.Version, Actor: "bob", Body: "не для разработки"}); err != nil {
		t.Fatal(err)
	}

	role, err := fb.Feed(ctx, catalog.FeedFilter{Tag: "role.testing"})
	if err != nil {
		t.Fatal(err)
	}
	if len(role) != 1 || role[0].Kind != "comment" || role[0].Name != "qa-guard" || role[0].PinnedVersion != qa.Version {
		t.Fatalf("role feed = %+v", role)
	}
	front, err := fb.Feed(ctx, catalog.FeedFilter{Tag: "domain.frontend"})
	if err != nil {
		t.Fatal(err)
	}
	if len(front) != 2 {
		t.Fatalf("frontend feed = %+v", front)
	}
	cursor := front[0].At
	later, err := fb.Feed(ctx, catalog.FeedFilter{Tag: "domain.frontend", Since: cursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(later) != 0 {
		t.Fatalf("after cursor = %+v", later)
	}
}

// Feedback records the revision it is about: an explicit one from the
// project's lock, otherwise the published revision, never a newer draft.
func TestFeedbackPinsRevision(t *testing.T) {
	fb, store := setupFeedback(t)
	ctx := context.Background()
	v1, err := store.Upsert(ctx, repository.Artifact{
		Name: "pinned", Type: repository.TypeSkill, Status: repository.StatusDraft,
		Content: map[string]any{"catalog_kind": "skill", "body": "v1"},
	}, repository.UpsertOptions{Publish: true})
	if err != nil {
		t.Fatal(err)
	}
	draft := v1
	draft.Content = map[string]any{"catalog_kind": "skill", "body": "v2 draft"}
	draft.ContentHash = ""
	v2, err := store.Upsert(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	if v2.ContentHash == v1.ContentHash || v2.PublishedHash != v1.ContentHash {
		t.Fatalf("setup: v1 %s v2 %s published %s", v1.ContentHash, v2.ContentHash, v2.PublishedHash)
	}

	def, err := catalog.ResolveFeedbackTarget(ctx, store, nil, v2, "")
	if err != nil || def.Revision != v1.ContentHash {
		t.Fatalf("default target = %+v, %v; want published %s", def, err, v1.ContentHash)
	}
	explicit, err := catalog.ResolveFeedbackTarget(ctx, store, nil, v2, v2.ContentHash[:12])
	if err != nil || explicit.Revision != v2.ContentHash {
		t.Fatalf("explicit target = %+v, %v", explicit, err)
	}
	if _, err := catalog.ResolveFeedbackTarget(ctx, store, nil, v2, "deadbeef"); err == nil {
		t.Fatal("unknown revision accepted")
	}

	if _, err := fb.Comment(ctx, catalog.Comment{ArtifactID: v2.ID, Actor: "agent", Body: "ok", Revision: def.Revision, Version: def.Label}); err != nil {
		t.Fatal(err)
	}
	if _, err := fb.Rate(ctx, catalog.Rating{ArtifactID: v2.ID, Actor: "agent", Score: 4, Revision: explicit.Revision}); err != nil {
		t.Fatal(err)
	}
	got, err := fb.Get(ctx, v2.ID, "agent")
	if err != nil {
		t.Fatal(err)
	}
	if got.Comments[0].Revision != v1.ContentHash || got.Ratings[0].Revision != v2.ContentHash || got.Rating.Mine.Revision != v2.ContentHash {
		t.Fatalf("feedback = %+v", got)
	}
	feed, err := fb.Feed(ctx, catalog.FeedFilter{})
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range feed {
		if ev.Revision == "" {
			t.Errorf("feed event %s has no revision", ev.Kind)
		}
	}
}
