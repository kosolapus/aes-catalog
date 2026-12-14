package project_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/project"
	"github.com/aes-platform/aes/internal/repository"
)

// fakeRegistry serves releases and atoms from memory.
type fakeRegistry struct {
	releases map[string][]project.Release
	atoms    map[string][]project.Atom // ref → revisions, last is published
	proposed []project.Proposal
}

func newFake() *fakeRegistry {
	return &fakeRegistry{releases: map[string][]project.Release{}, atoms: map[string][]project.Atom{}}
}

func atom(kind, name, rev string, content map[string]any) project.Atom {
	typ := kind
	content["catalog_kind"] = kind
	return project.Atom{
		ReleaseAtom: catalog.ReleaseAtom{Kind: kind, Name: name, ArtifactID: "id-" + name, Revision: rev},
		Status:      string(repository.StatusPublished),
		Published:   rev,
		Artifact:    project.Artifact{ID: "id-" + name, Type: typ, Name: name, Description: name + " description", Revision: rev, Content: content},
	}
}

func (f *fakeRegistry) addAtom(a project.Atom) {
	ref := a.Ref()
	f.atoms[ref] = append(f.atoms[ref], a)
	for i := range f.atoms[ref] {
		f.atoms[ref][i].Published = a.Revision
	}
}

func (f *fakeRegistry) release(pkg, version string, atoms ...project.Atom) {
	f.releases[pkg] = append(f.releases[pkg], project.Release{Package: pkg, Version: version, Atoms: atoms})
	for _, a := range atoms {
		f.addAtom(a)
	}
}

func (f *fakeRegistry) Versions(_ context.Context, pkg string) ([]string, error) {
	rels, ok := f.releases[pkg]
	if !ok {
		return nil, project.ErrNotFound
	}
	var out []string
	for _, r := range rels {
		out = append(out, r.Version)
	}
	return out, nil
}

func (f *fakeRegistry) Release(_ context.Context, pkg, version string) (project.Release, error) {
	for _, r := range f.releases[pkg] {
		if r.Version == version {
			// Refresh registry state (status, published) like the server does.
			out := r
			out.Atoms = nil
			for _, a := range r.Atoms {
				revs := f.atoms[a.Ref()]
				a.Status, a.Published = revs[len(revs)-1].Status, revs[len(revs)-1].Published
				out.Atoms = append(out.Atoms, a)
			}
			return out, nil
		}
	}
	return project.Release{}, project.ErrNotFound
}

func (f *fakeRegistry) Atom(_ context.Context, ref project.Ref, revision string) (project.Atom, error) {
	revs := f.atoms[ref.String()]
	if len(revs) == 0 {
		return project.Atom{}, project.ErrNotFound
	}
	if revision == "" {
		return revs[len(revs)-1], nil
	}
	for _, a := range revs {
		if strings.HasPrefix(a.Revision, revision) {
			return a, nil
		}
	}
	return project.Atom{}, project.ErrNotFound
}

func (f *fakeRegistry) Providers(_ context.Context, capability string) ([]string, error) {
	var out []string
	for ref, revs := range f.atoms {
		for _, p := range catalog.ContractOf(revs[len(revs)-1].Repository()).Provides {
			if p == capability {
				out = append(out, ref)
			}
		}
	}
	return out, nil
}

func (f *fakeRegistry) Propose(_ context.Context, p project.Proposal) (project.ProposalResult, error) {
	f.proposed = append(f.proposed, p)
	return project.ProposalResult{Ref: p.Ref, Revision: "newrev0000", Parent: p.Parent, Status: "draft"}, nil
}

func writeManifest(t *testing.T, dir, yaml string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".aes"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, project.ManifestFile), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
}

func seeded() *fakeRegistry {
	f := newFake()
	commits := atom("rule", "commits", "aaaaaaa1", map[string]any{"body": "Use conventional commits. Stack: ${project.stack}", "always_apply": true,
		"contract": map[string]any{"provides": []any{"capability:commit-style"}}})
	dev := atom("skill", "sdlc-developer", "bbbbbbb1", map[string]any{"body": "Implement the task.",
		"contract": map[string]any{"requires": []any{"mcp:gitlab"}, "provides": []any{"capability:implement"}}})
	f.release("frontend", "1.4.2", commits, dev)
	dev2 := dev
	dev2.Revision, dev2.Artifact.Revision = "bbbbbbb2", "bbbbbbb2"
	dev2.Artifact.Content = map[string]any{"body": "Implement the task, v2.", "catalog_kind": "skill",
		"contract": map[string]any{"requires": []any{"mcp:gitlab"}, "provides": []any{"capability:implement"}}}
	f.release("frontend", "1.5.0", commits, dev2)
	f.release("frontend", "2.0.0", dev2)
	video := atom("skill", "qa-video", "ccccccc1", map[string]any{"body": "Record a video.",
		"contract": map[string]any{"provides": []any{"capability:video-evidence"}}})
	f.addAtom(video)
	jira := atom("skill", "jira-link", "ddddddd1", map[string]any{"body": "Link MR to Jira",
		"contract": map[string]any{"provides": []any{"capability:mr-jira-link"}}})
	f.addAtom(jira)
	return f
}

const baseManifest = `registry: http://fake
name: demo
targets: [cursor]
sources:
  - package: frontend
    version: ^1.4
  - atom: skill:qa-video
variables:
  stack: react-19
environment:
  mcp: [gitlab]
requirements:
  - id: R1
    text: Every MR links a Jira issue
    needs: [capability:mr-jira-link]
  - id: R2
    text: Video evidence
    needs: [video-evidence]
`

func TestSyncResolvesRangeAndWritesLock(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, baseManifest)
	reg := seeded()
	ctx := context.Background()

	res, err := project.Sync(ctx, dir, reg, project.SyncOptions{Now: time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if res.Lock.Packages["frontend"] != "1.5.0" {
		t.Fatalf("packages = %v, want frontend 1.5.0 (^1.4)", res.Lock.Packages)
	}
	if len(res.Lock.Atoms) != 3 {
		t.Fatalf("atoms = %+v", res.Lock.Atoms)
	}
	rule, err := os.ReadFile(filepath.Join(dir, ".cursor/rules/commits.mdc"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rule), "Stack: react-19") {
		t.Fatalf("variable not substituted:\n%s", rule)
	}
	if _, err := os.Stat(filepath.Join(dir, "harness.lock")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("harness.lock leaked into the project")
	}
	lock, ok, err := project.LoadLock(dir)
	if err != nil || !ok {
		t.Fatalf("lock: %v %v", ok, err)
	}
	if la, _ := lock.Atom("skill:sdlc-developer"); la.Revision != "bbbbbbb2" || len(la.Files) == 0 {
		t.Fatalf("locked developer = %+v", la)
	}
	// R1 is uncovered: a warning, not an error.
	var cov bool
	for _, f := range res.Report.Findings {
		if f.ID == "coverage.requirement" && strings.Contains(f.Message, "R1") {
			cov = true
			if !strings.Contains(f.Hint, "skill:jira-link") {
				t.Errorf("hint = %q, want registry provider", f.Hint)
			}
		}
	}
	if !cov {
		t.Fatalf("findings = %+v, want coverage.requirement for R1", res.Report.Findings)
	}
	for _, c := range res.Report.Coverage {
		if c.Requirement == "R2" && (!c.Covered || c.CoveredBy[0] != "skill:qa-video") {
			t.Errorf("R2 coverage = %+v", c)
		}
	}

	// Re-sync is a no-op; frozen sync renders the same files.
	again, err := project.Sync(ctx, dir, reg, project.SyncOptions{Frozen: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Changes) != 0 {
		t.Fatalf("frozen changes = %+v", again.Changes)
	}
}

func TestSyncBlocksOnErrorsUnlessWaived(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, strings.Replace(baseManifest, "  mcp: [gitlab]\n", "  mcp: []\n", 1))
	reg := seeded()
	ctx := context.Background()

	res, err := project.Sync(ctx, dir, reg, project.SyncOptions{})
	if !errors.Is(err, project.ErrCheckFailed) {
		t.Fatalf("err = %v, want check failed (deps.mcp)", err)
	}
	if res.Report.Errors != 1 {
		t.Fatalf("errors = %d, findings %+v", res.Report.Errors, res.Report.Findings)
	}
	if _, err := os.Stat(filepath.Join(dir, project.LockFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("lock written despite errors")
	}

	writeManifest(t, dir, strings.Replace(baseManifest, "  mcp: [gitlab]\n", "  mcp: []\n", 1)+
		"waivers:\n  - finding: deps.mcp@skill:sdlc-developer\n    reason: GitLab MCP is rolled out next sprint\n")
	res, err = project.Sync(ctx, dir, reg, project.SyncOptions{})
	if err != nil {
		t.Fatalf("waived sync: %v", err)
	}
	waived := false
	for _, f := range res.Report.Findings {
		if f.ID == "deps.mcp" && f.Waived {
			waived = true
		}
	}
	if !waived {
		t.Fatal("deps.mcp not waived")
	}

	// An expired waiver no longer suppresses.
	writeManifest(t, dir, strings.Replace(baseManifest, "  mcp: [gitlab]\n", "  mcp: []\n", 1)+
		"waivers:\n  - finding: deps.mcp\n    reason: temporary\n    until: 2020-01-01\n")
	if _, err := project.Sync(ctx, dir, reg, project.SyncOptions{}); !errors.Is(err, project.ErrCheckFailed) {
		t.Fatalf("expired waiver err = %v", err)
	}
}

func TestExcludeAliasAndCollision(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, baseManifest+"exclude: [skill:qa-video]\nalias:\n  skill:sdlc-developer: developer\n")
	res, err := project.Sync(context.Background(), dir, seeded(), project.SyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Lock.Atom("skill:qa-video"); ok {
		t.Fatal("excluded atom locked")
	}
	if _, err := os.Stat(filepath.Join(dir, ".cursor/skills/developer/SKILL.md")); err != nil {
		t.Fatalf("alias not applied: %v", err)
	}

	writeManifest(t, dir, baseManifest+"alias:\n  skill:qa-video: sdlc-developer\n")
	res, err = project.Sync(context.Background(), dir, seeded(), project.SyncOptions{DryRun: true})
	found := false
	for _, f := range res.Report.Findings {
		if f.ID == "conflict.name" {
			found = true
		}
	}
	if !found || !errors.Is(err, project.ErrCheckFailed) {
		t.Fatalf("collision not reported: err=%v findings=%+v", err, res.Report.Findings)
	}
}

func TestDiffAndProposeRestoreVariables(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, baseManifest)
	reg := seeded()
	ctx := context.Background()
	if _, err := project.Sync(ctx, dir, reg, project.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, ".cursor/rules/commits.mdc")
	raw, _ := os.ReadFile(p)
	edited := strings.Replace(string(raw), "Use conventional commits.", "Use conventional commits with a Jira key.", 1)
	if err := os.WriteFile(p, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	changed, _, err := project.Diff(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 1 || changed[0].Atom != "rule:commits" || changed[0].State != "modified" {
		t.Fatalf("diff = %+v", changed)
	}
	results, err := project.Propose(ctx, dir, reg, reg, "tester", "jira keys")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Err != "" {
		t.Fatalf("propose = %+v", results)
	}
	got := reg.proposed[0]
	body, _ := got.Content["body"].(string)
	if got.Parent != "aaaaaaa1" || !strings.Contains(body, "with a Jira key") || !strings.Contains(body, "${project.stack}") {
		t.Fatalf("proposal = parent %s body %q", got.Parent, body)
	}
}

func TestBudgetAndStack(t *testing.T) {
	reg := seeded()
	big := atom("rule", "huge", "eeeeeee1", map[string]any{"body": strings.Repeat("word ", 9000), "always_apply": true,
		"contract": map[string]any{"applies_when": map[string]any{"stack": []any{"vue"}}}})
	reg.addAtom(big)
	dir := t.TempDir()
	writeManifest(t, dir, baseManifest+"  # extra\n")
	writeManifest(t, dir, strings.Replace(baseManifest, "  - atom: skill:qa-video\n", "  - atom: skill:qa-video\n  - atom: rule:huge\n", 1))
	res, err := project.Sync(context.Background(), dir, reg, project.SyncOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, f := range res.Report.Findings {
		ids[f.ID] = true
	}
	if !ids["budget.always-on"] || !ids["applies.stack"] {
		t.Fatalf("findings = %+v", res.Report.Findings)
	}
	if res.Report.Budget.Contributors[0].Atom != "rule:huge" {
		t.Fatalf("budget = %+v", res.Report.Budget)
	}
}

func TestOutdated(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, baseManifest)
	reg := seeded()
	if _, err := project.Sync(context.Background(), dir, reg, project.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	entries, err := project.Outdated(context.Background(), dir, reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Locked != "1.5.0" || entries[0].Latest != "2.0.0" {
		t.Fatalf("outdated = %+v", entries)
	}
}

func TestManifestValidation(t *testing.T) {
	bad := []string{
		"sources:\n  - package: a\n    atom: skill:b\n",
		"sources:\n  - atom: widget:x\n",
		"sources:\n  - package: a\n    version: ^x\n",
		"waivers:\n  - finding: deps.mcp\n",
		"unknown_key: 1\n",
	}
	for _, y := range bad {
		if _, err := project.ParseManifest([]byte(y)); err == nil {
			t.Errorf("accepted:\n%s", y)
		}
	}
}

func TestFrozenRejectsEditedManifest(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, baseManifest)
	reg := seeded()
	ctx := context.Background()
	if _, err := project.Sync(ctx, dir, reg, project.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	again, err := project.Sync(ctx, dir, reg, project.SyncOptions{Frozen: true})
	if err != nil || len(again.Written) != 0 {
		t.Fatalf("frozen re-sync wrote %v, err %v", again.Written, err)
	}
	writeManifest(t, dir, baseManifest+"exclude: [skill:qa-video]\n")
	if _, err := project.Sync(ctx, dir, reg, project.SyncOptions{Frozen: true}); !errors.Is(err, project.ErrLockStale) {
		t.Fatalf("err = %v, want ErrLockStale", err)
	}
}
