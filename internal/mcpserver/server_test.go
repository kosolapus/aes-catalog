package mcpserver_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/mcpserver"
	"github.com/aes-platform/aes/internal/repository"
)

// --- fakes ---

type memStore struct {
	byName map[string]repository.Artifact
	seq    int
}

func newMemStore(arts ...repository.Artifact) *memStore {
	m := &memStore{byName: map[string]repository.Artifact{}}
	for _, a := range arts {
		if a.ContentHash == "" {
			a.ContentHash = repository.ContentHash(a.Content)
		}
		m.byName[a.Name] = a
	}
	return m
}

func (m *memStore) Get(_ context.Context, id string) (repository.Artifact, error) {
	for _, a := range m.byName {
		if a.ID == id {
			return a, nil
		}
	}
	return repository.Artifact{}, repository.ErrNotFound
}

func (m *memStore) GetByName(_ context.Context, name string) (repository.Artifact, error) {
	if a, ok := m.byName[name]; ok {
		return a, nil
	}
	return repository.Artifact{}, repository.ErrNotFound
}

func (m *memStore) List(_ context.Context, f repository.ListFilter) ([]repository.Artifact, error) {
	var out []repository.Artifact
	for _, a := range m.byName {
		if f.CatalogKind != "" && a.Content["catalog_kind"] != f.CatalogKind {
			continue
		}
		if f.Query != "" && !strings.Contains(strings.ToLower(a.Name+" "+a.Description), strings.ToLower(f.Query)) {
			continue
		}
		if f.OntologyRef != "" {
			hit := false
			for _, r := range a.OntologyRefs {
				hit = hit || r == f.OntologyRef
			}
			if !hit {
				continue
			}
		}
		out = append(out, a)
	}
	return out, nil
}

func (m *memStore) Upsert(_ context.Context, a repository.Artifact, opts ...repository.UpsertOptions) (repository.Artifact, error) {
	var opt repository.UpsertOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	a.ContentHash = repository.ContentHash(a.Content)
	existing, ok := m.byName[a.Name]
	if !ok {
		m.seq++
		a.ID = "id-" + a.Name
		if a.Version == "" {
			a.Version = "0.1.0"
		}
		m.byName[a.Name] = a
		return a, nil
	}
	if opt.ExpectedContentHash != "" && opt.ExpectedContentHash != existing.ContentHash {
		return repository.Artifact{}, repository.ErrPreconditionFailed
	}
	a.ID = existing.ID
	if existing.ContentHash != a.ContentHash {
		bump := repository.BumpMinor
		if opt.Bump != nil {
			bump = *opt.Bump
		}
		next, err := repository.NextVersion(existing.Version, bump)
		if err != nil {
			return repository.Artifact{}, err
		}
		a.Version = next
	} else {
		a.Version = existing.Version
	}
	m.byName[a.Name] = a
	return a, nil
}

func (m *memStore) UpdateStatus(_ context.Context, id string, to repository.Status, meta ...repository.TransitionMeta) error {
	for name, a := range m.byName {
		if a.ID != id {
			continue
		}
		if a.Status != to && !repository.CanTransition(a.Status, to) {
			return fmt.Errorf("invalid status transition %s -> %s", a.Status, to)
		}
		a.Status = to
		m.byName[name] = a
		return nil
	}
	return repository.ErrNotFound
}

type memFeedback struct {
	ratings  map[string]map[string]catalog.Rating
	comments map[string][]catalog.Comment
	lookup   func(id string) (repository.Artifact, bool)
	clock    time.Time
}

func newMemFeedback() *memFeedback {
	return &memFeedback{ratings: map[string]map[string]catalog.Rating{}, comments: map[string][]catalog.Comment{}}
}

func (f *memFeedback) tick() time.Time {
	if f.clock.IsZero() {
		f.clock = time.Date(2026, 9, 23, 12, 0, 0, 0, time.UTC)
	}
	f.clock = f.clock.Add(time.Second)
	return f.clock
}

func (f *memFeedback) Rate(_ context.Context, r catalog.Rating) (catalog.Rating, error) {
	if r.Score < 1 || r.Score > 5 {
		return catalog.Rating{}, catalog.ErrInvalidScore
	}
	if r.UpdatedAt.IsZero() {
		r.UpdatedAt = f.tick()
	}
	if f.ratings[r.ArtifactID] == nil {
		f.ratings[r.ArtifactID] = map[string]catalog.Rating{}
	}
	f.ratings[r.ArtifactID][r.Actor] = r
	return r, nil
}

func (f *memFeedback) summary(id, actor string) catalog.RatingSummary {
	var s catalog.RatingSummary
	for _, r := range f.ratings[id] {
		s.Average += float64(r.Score)
		s.Count++
	}
	if s.Count > 0 {
		s.Average /= float64(s.Count)
	}
	if r, ok := f.ratings[id][actor]; ok {
		s.Mine = &r
	}
	return s
}

func (f *memFeedback) Summaries(_ context.Context, ids []string) (map[string]catalog.RatingSummary, error) {
	out := map[string]catalog.RatingSummary{}
	for _, id := range ids {
		if s := f.summary(id, ""); s.Count > 0 {
			out[id] = s
		}
	}
	return out, nil
}

func (f *memFeedback) Comment(_ context.Context, c catalog.Comment) (catalog.Comment, error) {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = f.tick()
	}
	c.ID = "c" + c.ArtifactID + c.CreatedAt.Format("150405")
	f.comments[c.ArtifactID] = append(f.comments[c.ArtifactID], c)
	return c, nil
}

func (f *memFeedback) Feed(_ context.Context, filter catalog.FeedFilter) ([]catalog.FeedEvent, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var ev []catalog.FeedEvent
	for id, cs := range f.comments {
		art, ok := f.artifact(id)
		if !ok || !tagMatch(art.OntologyRefs, filter.Tag) {
			continue
		}
		for _, c := range cs {
			if !filter.Since.IsZero() && !c.CreatedAt.After(filter.Since) {
				continue
			}
			ev = append(ev, catalog.FeedEvent{
				ID: c.ID, Kind: "comment", At: c.CreatedAt, Actor: c.Actor,
				ArtifactID: id, Name: art.Name, Version: art.Version, PinnedVersion: c.Version,
				ArtifactKind: string(art.Type), Tags: tagsOf(art), Body: c.Body,
			})
		}
	}
	for id, byActor := range f.ratings {
		art, ok := f.artifact(id)
		if !ok || !tagMatch(art.OntologyRefs, filter.Tag) {
			continue
		}
		for actor, r := range byActor {
			if !filter.Since.IsZero() && !r.UpdatedAt.After(filter.Since) {
				continue
			}
			ev = append(ev, catalog.FeedEvent{
				ID: id + ":" + actor, Kind: "rating", At: r.UpdatedAt, Actor: actor,
				ArtifactID: id, Name: art.Name, Version: art.Version,
				ArtifactKind: string(art.Type), Tags: tagsOf(art), Score: r.Score, Note: r.Note,
			})
		}
	}
	sort.Slice(ev, func(i, j int) bool {
		if ev[i].At.Equal(ev[j].At) {
			return ev[i].ID > ev[j].ID
		}
		return ev[i].At.After(ev[j].At)
	})
	if len(ev) > limit {
		ev = ev[:limit]
	}
	if ev == nil {
		ev = []catalog.FeedEvent{}
	}
	return ev, nil
}

func (f *memFeedback) artifact(id string) (repository.Artifact, bool) {
	if f.lookup == nil {
		return repository.Artifact{}, false
	}
	return f.lookup(id)
}

func tagsOf(a repository.Artifact) []string {
	if a.OntologyRefs == nil {
		return []string{}
	}
	return a.OntologyRefs
}

func tagMatch(tags []string, want string) bool {
	if want == "" {
		return true
	}
	for _, t := range tags {
		if t == want {
			return true
		}
	}
	return false
}

func (f *memFeedback) Get(_ context.Context, id, actor string) (catalog.Feedback, error) {
	cs := f.comments[id]
	if cs == nil {
		cs = []catalog.Comment{}
	}
	return catalog.Feedback{ArtifactID: id, Rating: f.summary(id, actor), Comments: cs}, nil
}

// --- fixtures ---

func fixtures() []repository.Artifact {
	return []repository.Artifact{
		{
			ID: "s1", Name: "vue-review", Type: repository.TypeSkill, Version: "1.0.0", Status: repository.StatusPublished,
			Description: "Review Vue components", OntologyRefs: []string{"kind.skill", "domain.frontend"},
			Content: map[string]any{"catalog_kind": "skill", "body": "Check props and emits."},
		},
		{
			ID: "r1", Name: "ts-strict", Type: repository.TypeRule, Version: "1.0.0", Status: repository.StatusPublished,
			Description: "Strict TypeScript", OntologyRefs: []string{"kind.rule", "domain.frontend"},
			Content: map[string]any{"catalog_kind": "rule", "body": "No any.", "globs": []any{"**/*.ts"}},
		},
		{
			ID: "p1", Name: "frontend-lead", Type: repository.TypePrompt, Version: "0.3.0", Status: repository.StatusDraft,
			Description: "Frontend lead agent", OntologyRefs: []string{"kind.prompt"},
			Content: map[string]any{"catalog_kind": "prompt", "body": "You lead.", "delivery": "agent"},
		},
		{
			ID: "pkg1", Name: "frontend-harness", Type: repository.TypePackage, Version: "0.1.0", Status: repository.StatusPublished,
			Description: "Frontend preset", OntologyRefs: []string{"kind.package", "domain.frontend"},
			Content: map[string]any{"catalog_kind": "package", "pins": []any{
				map[string]any{"kind": "skill", "id": "vue-review"},
				map[string]any{"kind": "rule", "id": "ts-strict"},
			}},
		},
	}
}

type harness struct {
	store    *memStore
	feedback *memFeedback
	session  *mcp.ClientSession
}

func connect(t *testing.T) harness {
	t.Helper()
	store := newMemStore(fixtures()...)
	fb := newMemFeedback()
	fb.lookup = func(id string) (repository.Artifact, bool) {
		for _, a := range store.byName {
			if a.ID == id {
				return a, true
			}
		}
		return repository.Artifact{}, false
	}
	srv := mcpserver.New(store, fb, mcpserver.Options{Token: "t"})
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := srv.MCP().Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "cursor", Version: "1"}, nil)
	session, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return harness{store: store, feedback: fb, session: session}
}

func (h harness) call(t *testing.T, name string, args map[string]any, out any) *mcp.CallToolResult {
	t.Helper()
	res, err := h.session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		return res
	}
	if out != nil {
		raw, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("%s: decode %s: %v", name, raw, err)
		}
	}
	return res
}

func errText(res *mcp.CallToolResult) string {
	var sb strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			sb.WriteString(tc.Text)
		}
	}
	return sb.String()
}

// --- tests ---

func TestToolsAreListed(t *testing.T) {
	h := connect(t)
	res, err := h.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, tool := range res.Tools {
		got[tool.Name] = true
	}
	for _, want := range []string{
		"catalog_search", "artifact_get", "package_assess",
		"package_add_pins", "package_update_pin", "package_remove_pins",
		"artifact_create", "artifact_update", "artifact_set_status", "artifact_rate", "artifact_comment", "feedback_feed",
		"catalog_browse", "entity_list", "entity_get", "entity_create", "relation_create", "domain_list",
	} {
		if !got[want] {
			t.Errorf("tool %s missing from %v", want, res.Tools)
		}
	}
}

func TestFeedbackFeed(t *testing.T) {
	h := connect(t)
	h.call(t, "artifact_comment", map[string]any{"ref": "vue-review", "body": "сработало на Nuxt", "actor": "ann"}, nil)
	h.call(t, "artifact_rate", map[string]any{"ref": "vue-review", "score": 4, "note": "нужен пример", "actor": "ann"}, nil)
	h.call(t, "artifact_comment", map[string]any{"ref": "ts-strict", "body": "мешает в прототипе", "actor": "bob"}, nil)

	var page mcpserver.FeedOutput
	h.call(t, "feedback_feed", map[string]any{"tag": "domain.frontend"}, &page)
	if len(page.Events) != 3 || page.NextSince == "" {
		t.Fatalf("feed = %+v", page)
	}
	if page.Events[0].Kind != "comment" || page.Events[0].Name != "ts-strict" || page.Events[0].PinnedVersion != "1.0.0" {
		t.Fatalf("newest = %+v", page.Events[0])
	}
	var role mcpserver.FeedOutput
	h.call(t, "feedback_feed", map[string]any{"tag": "role.testing"}, &role)
	if len(role.Events) != 0 {
		t.Fatalf("role feed = %+v", role.Events)
	}
	var next mcpserver.FeedOutput
	h.call(t, "feedback_feed", map[string]any{"since": page.NextSince, "tag": "domain.frontend"}, &next)
	if len(next.Events) != 0 {
		t.Fatalf("poll after cursor = %+v", next.Events)
	}
	h.call(t, "artifact_comment", map[string]any{"ref": "vue-review", "body": "форкнуть под React", "actor": "ann"}, nil)
	var again mcpserver.FeedOutput
	h.call(t, "feedback_feed", map[string]any{"since": page.NextSince, "tag": "domain.frontend"}, &again)
	if len(again.Events) != 1 || again.Events[0].Body != "форкнуть под React" {
		t.Fatalf("new comment = %+v", again.Events)
	}
	res := h.call(t, "feedback_feed", map[string]any{"since": "yesterday"}, nil)
	if !res.IsError || !strings.Contains(errText(res), "RFC3339") {
		t.Fatalf("bad since = %s", errText(res))
	}
}

func TestSearchAndAssess(t *testing.T) {
	h := connect(t)
	_, _ = h.feedback.Rate(context.Background(), catalog.Rating{ArtifactID: "s1", Actor: "ann", Score: 5})
	_, _ = h.feedback.Comment(context.Background(), catalog.Comment{ArtifactID: "s1", Actor: "ann", Body: "great on Nuxt"})

	var search mcpserver.SearchOutput
	h.call(t, "catalog_search", map[string]any{"query": "vue", "tag": "domain.frontend"}, &search)
	if len(search.Items) != 1 || search.Items[0].Name != "vue-review" || search.Items[0].Rating == nil || search.Items[0].Rating.Average != 5 {
		t.Fatalf("search = %+v", search.Items)
	}

	var assess mcpserver.AssessOutput
	h.call(t, "package_assess", map[string]any{"package": "frontend-harness", "task": "review a Nuxt PR"}, &assess)
	if assess.Task != "review a Nuxt PR" || len(assess.Atoms) != 2 {
		t.Fatalf("assess = %+v", assess)
	}
	skill := assess.Atoms[0]
	if skill.ExportPath != "skills/vue-review/SKILL.md" || !skill.Exportable || len(skill.Comments) != 1 || !strings.Contains(skill.WhenToUse, "Loaded by the model") {
		t.Errorf("skill assessment = %+v", skill)
	}
	if rule := assess.Atoms[1]; !strings.Contains(rule.WhenToUse, "**/*.ts") || rule.ExportPath != "rules/ts-strict.mdc" {
		t.Errorf("rule assessment = %+v", rule)
	}
	if !strings.Contains(assess.Summary, "2 atoms") || !strings.Contains(assess.Summary, "2 exportable") {
		t.Errorf("summary = %q", assess.Summary)
	}

	// Subset by identifier + unknown id reported as unresolved.
	h.call(t, "package_assess", map[string]any{"package": "frontend-harness", "atoms": []string{"r1", "nope"}}, &assess)
	if len(assess.Atoms) != 1 || assess.Atoms[0].Name != "ts-strict" || len(assess.Unresolved) != 1 || assess.Unresolved[0] != "nope" {
		t.Fatalf("subset assess = %+v", assess)
	}
}

func TestPackageComposition(t *testing.T) {
	h := connect(t)
	ctx := context.Background()

	var out mcpserver.PackageOutput
	h.call(t, "package_add_pins", map[string]any{
		"package": "frontend-harness",
		"pins":    []map[string]any{{"id": "frontend-lead", "alias": "lead", "role": "agents-md"}},
		"reason":  "root instructions",
	}, &out)
	if !out.Changed || len(out.Pins) != 3 || out.Package.Status != "draft" || out.Package.Version != "0.2.0" {
		t.Fatalf("add = %+v", out)
	}
	pkg, _ := h.store.GetByName(ctx, "frontend-harness")
	content, err := catalog.ParsePackageContent(pkg.Content)
	if err != nil {
		t.Fatal(err)
	}
	if pin, ok := content.AgentsMD(); !ok || pin.ID != "frontend-lead" || pin.Alias != "lead" {
		t.Fatalf("agents-md pin = %+v (%v)", pin, ok)
	}
	if !strings.Contains(content.Changelog, "mcp:cursor added 1 pin(s): root instructions") {
		t.Errorf("changelog = %q", content.Changelog)
	}

	// Second agents-md is rejected by package validation.
	res := h.call(t, "package_add_pins", map[string]any{
		"package": "frontend-harness",
		"pins":    []map[string]any{{"id": "ts-strict", "role": "agents-md"}},
	}, nil)
	if !res.IsError || !strings.Contains(errText(res), "requires a prompt") {
		t.Fatalf("expected role/kind error, got %+v", res)
	}

	h.call(t, "package_update_pin", map[string]any{"package": "frontend-harness", "id": "vue-review", "alias": "review", "version": "1.0.0"}, &out)
	pkg, _ = h.store.GetByName(ctx, "frontend-harness")
	content, _ = catalog.ParsePackageContent(pkg.Content)
	if content.Pins[0].Alias != "review" || content.Pins[0].Version != "1.0.0" {
		t.Fatalf("update = %+v", content.Pins[0])
	}

	h.call(t, "package_remove_pins", map[string]any{"package": "frontend-harness", "ids": []string{"r1", "missing"}}, &out)
	if len(out.Pins) != 2 {
		t.Fatalf("remove = %+v", out)
	}
	// Nested packages are refused.
	res = h.call(t, "package_add_pins", map[string]any{"package": "frontend-harness", "pins": []map[string]any{{"id": "frontend-harness"}}}, nil)
	if !res.IsError || !strings.Contains(errText(res), "nested") {
		t.Fatalf("nested package must fail, got %+v", res)
	}
}

func TestArtifactCreateUpdateFeedback(t *testing.T) {
	h := connect(t)

	var created mcpserver.ArtifactOutput
	h.call(t, "artifact_create", map[string]any{
		"name": "a11y-check", "kind": "skill", "description": "Audit accessibility", "body": "Run axe.", "tags": []string{"domain.frontend"},
	}, &created)
	if created.Status != "draft" || created.Kind != "skill" || created.Version != "0.1.0" {
		t.Fatalf("create = %+v", created)
	}
	res := h.call(t, "artifact_create", map[string]any{"name": "Bad Name", "kind": "rule", "description": "x", "body": "y"}, nil)
	if !res.IsError || !strings.Contains(errText(res), "lowercase slug") {
		t.Fatalf("bad name must fail: %+v", res)
	}

	var updated mcpserver.ArtifactOutput
	h.call(t, "artifact_update", map[string]any{
		"ref": "vue-review", "body": "Check props, emits and slots.", "bump": "patch", "if_match": h.store.byName["vue-review"].ContentHash,
	}, &updated)
	if updated.Version != "1.0.1" || updated.Status != "draft" {
		t.Fatalf("update = %+v", updated)
	}
	res = h.call(t, "artifact_update", map[string]any{"ref": "vue-review", "body": "stale", "if_match": "old"}, nil)
	if !res.IsError || !strings.Contains(errText(res), "if_match") {
		t.Fatalf("stale if_match must fail: %+v", res)
	}
	res = h.call(t, "artifact_update", map[string]any{"ref": "frontend-harness", "description": "x"}, nil)
	if !res.IsError || !strings.Contains(errText(res), "package_*") {
		t.Fatalf("package edit via artifact_update must be redirected: %+v", res)
	}

	var rated mcpserver.RateOutput
	h.call(t, "artifact_rate", map[string]any{"ref": "vue-review", "score": 4, "note": "solid"}, &rated)
	if rated.Rating.Count != 1 || rated.Rating.Mine == nil || rated.Rating.Mine.Actor != "mcp:cursor" {
		t.Fatalf("rate = %+v", rated)
	}
	res = h.call(t, "artifact_rate", map[string]any{"ref": "vue-review", "score": 9}, nil)
	if !res.IsError {
		t.Fatalf("score 9 must fail")
	}
	var commented mcpserver.CommentOutput
	h.call(t, "artifact_comment", map[string]any{"ref": "s1", "body": "Misses slots in 1.0.0"}, &commented)
	if commented.Comment.Version != "1.0.1" || commented.Comment.Actor != "mcp:cursor" {
		t.Fatalf("comment = %+v", commented)
	}

	var got mcpserver.GetOutput
	h.call(t, "artifact_get", map[string]any{"ref": "vue-review"}, &got)
	if got.Feedback.Rating.Count != 1 || len(got.Feedback.Comments) != 1 || got.Content["body"] != "Check props, emits and slots.\n" {
		t.Fatalf("get = %+v", got)
	}
}

func TestHTTPBearer(t *testing.T) {
	srv := mcpserver.New(newMemStore(fixtures()...), newMemFeedback(), mcpserver.Options{Token: "secret"})
	fallthroughHit := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fallthroughHit = true; w.WriteHeader(http.StatusTeapot) })
	ts := httptest.NewServer(mcpserver.Wrap(next, "/mcp", srv))
	defer ts.Close()

	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`
	post := func(auth string) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if res := post(""); res.StatusCode != http.StatusUnauthorized || res.Header.Get("WWW-Authenticate") == "" {
		t.Fatalf("no token: %d", res.StatusCode)
	}
	if res := post("Bearer wrong"); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong token: %d", res.StatusCode)
	}
	res := post("Bearer secret")
	if res.StatusCode != http.StatusOK || res.Header.Get("Mcp-Session-Id") == "" {
		t.Fatalf("initialize: %d %v", res.StatusCode, res.Header)
	}
	if r, _ := http.Get(ts.URL + "/api/v1/artifacts"); r.StatusCode != http.StatusTeapot || !fallthroughHit {
		t.Fatalf("other routes must fall through")
	}

	disabled := httptest.NewServer(mcpserver.New(newMemStore(), newMemFeedback(), mcpserver.Options{}).Handler())
	defer disabled.Close()
	if r, _ := http.Get(disabled.URL); r.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("empty token must disable the endpoint, got %d", r.StatusCode)
	}
}

type memOntology struct {
	entities  map[string]mcpserver.Entity
	relations []mcpserver.Relation
	domains   []mcpserver.Domain
	seq       int
}

func (m *memOntology) ListDomains(context.Context) ([]mcpserver.Domain, error) {
	return append([]mcpserver.Domain{}, m.domains...), nil
}
func (m *memOntology) UpsertDomain(_ context.Context, d mcpserver.Domain) (mcpserver.Domain, error) {
	m.domains = append(m.domains, d)
	return d, nil
}
func (m *memOntology) DeleteDomain(context.Context, string) error { return nil }
func (m *memOntology) ListEntities(context.Context, string) ([]mcpserver.Entity, error) {
	out := make([]mcpserver.Entity, 0, len(m.entities))
	for _, e := range m.entities {
		out = append(out, e)
	}
	return out, nil
}
func (m *memOntology) GetEntity(_ context.Context, ref string) (mcpserver.Entity, error) {
	for _, e := range m.entities {
		if e.ID == ref || e.Name == ref {
			return e, nil
		}
	}
	return mcpserver.Entity{}, fmt.Errorf("entity %q not found", ref)
}
func (m *memOntology) CreateEntity(_ context.Context, name, kind string, schema map[string]any) (mcpserver.Entity, error) {
	m.seq++
	e := mcpserver.Entity{ID: fmt.Sprintf("e%d", m.seq), Name: name, Kind: kind, Schema: schema}
	m.entities[e.ID] = e
	return e, nil
}
func (m *memOntology) UpdateEntity(_ context.Context, ref string, schema map[string]any) (mcpserver.Entity, error) {
	e, err := m.GetEntity(context.Background(), ref)
	if err != nil {
		return mcpserver.Entity{}, err
	}
	e.Schema = schema
	m.entities[e.ID] = e
	return e, nil
}
func (m *memOntology) DeleteEntity(_ context.Context, ref string) error {
	e, err := m.GetEntity(context.Background(), ref)
	if err != nil {
		return err
	}
	delete(m.entities, e.ID)
	return nil
}
func (m *memOntology) ListRelations(_ context.Context, ref string) ([]mcpserver.Relation, error) {
	e, err := m.GetEntity(context.Background(), ref)
	if err != nil {
		return nil, err
	}
	var out []mcpserver.Relation
	for _, r := range m.relations {
		if r.FromID == e.ID || r.ToID == e.ID {
			out = append(out, r)
		}
	}
	return out, nil
}
func (m *memOntology) CreateRelation(_ context.Context, from, to, relType string) (mcpserver.Relation, error) {
	src, err := m.GetEntity(context.Background(), from)
	if err != nil {
		return mcpserver.Relation{}, err
	}
	dst, err := m.GetEntity(context.Background(), to)
	if err != nil {
		return mcpserver.Relation{}, err
	}
	m.seq++
	r := mcpserver.Relation{ID: fmt.Sprintf("r%d", m.seq), FromID: src.ID, ToID: dst.ID, FromName: src.Name, ToName: dst.Name, Type: relType}
	m.relations = append(m.relations, r)
	return r, nil
}
func (m *memOntology) DeleteRelation(_ context.Context, id string) error {
	next := m.relations[:0]
	for _, r := range m.relations {
		if r.ID != id {
			next = append(next, r)
		}
	}
	m.relations = next
	return nil
}

func TestBrowseAndEntityCRUD(t *testing.T) {
	store := newMemStore(fixtures()...)
	ont := &memOntology{
		entities: map[string]mcpserver.Entity{"e1": {ID: "e1", Name: "domain.frontend", Kind: "skill"}},
		domains:  []mcpserver.Domain{{Name: "domain.frontend", Parent: "domain", Description: "UI"}},
		seq:      1,
	}
	srv := mcpserver.New(store, newMemFeedback(), mcpserver.Options{Token: "t", Ontology: ont})
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := srv.MCP().Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "cursor", Version: "1"}, nil)
	session, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	h := harness{store: store, session: session}

	var index mcpserver.BrowseOutput
	h.call(t, "catalog_browse", map[string]any{}, &index)
	if len(index.Domains) != 1 || index.Domains[0].Name != "domain.frontend" {
		t.Fatalf("index domains = %+v", index.Domains)
	}
	foundPkg := false
	for _, a := range index.Artifacts {
		if a.Name == "frontend-harness" {
			foundPkg = true
		}
	}
	if !foundPkg {
		t.Fatalf("index artifacts = %+v", index.Artifacts)
	}

	var walked mcpserver.BrowseOutput
	h.call(t, "catalog_browse", map[string]any{"ref": "frontend-harness"}, &walked)
	if len(walked.Pins) != 2 {
		t.Fatalf("pins = %+v", walked.Pins)
	}

	var created mcpserver.Entity
	h.call(t, "entity_create", map[string]any{"name": "package.testing.guard", "kind": "skill"}, &created)
	if created.Name != "package.testing.guard" || created.ID == "" {
		t.Fatalf("created = %+v", created)
	}
	var rel mcpserver.Relation
	relRes := h.call(t, "relation_create", map[string]any{"from": "domain.frontend", "to": "package.testing.guard", "type": "requires"}, &rel)
	if relRes.IsError {
		t.Fatal(errText(relRes))
	}
	if rel.Type != "requires" || rel.ToName != "package.testing.guard" {
		t.Fatalf("relation = %+v", rel)
	}

	if res := h.call(t, "artifact_set_status", map[string]any{"ref": "frontend-lead", "status": "published"}, nil); !res.IsError {
		t.Fatal("agent published an artifact")
	}
	var status mcpserver.ArtifactOutput
	h.call(t, "artifact_set_status", map[string]any{"ref": "frontend-lead", "status": "deprecated", "reason": "superseded"}, &status)
	if status.Status != string(repository.StatusDeprecated) {
		t.Fatalf("status = %+v", status)
	}

	bare := connect(t)
	res := bare.call(t, "entity_list", map[string]any{}, nil)
	if !res.IsError || !strings.Contains(errText(res), "AES_REPOSITORY_ONTOLOGY_URL") {
		t.Fatalf("entity_list without ontology: %v %s", res.IsError, errText(res))
	}
}
