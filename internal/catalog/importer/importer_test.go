package importer_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/catalog/importer"
	"github.com/aes-platform/aes/internal/repository"
)

// memWriter mimics Store.Upsert semantics: dedup by hash, minor bump on change.
type memWriter struct {
	byName map[string]repository.Artifact
	seq    int
}

func newWriter(arts ...repository.Artifact) *memWriter {
	w := &memWriter{byName: map[string]repository.Artifact{}}
	for _, a := range arts {
		w.byName[a.Name] = a
	}
	return w
}

func (w *memWriter) Get(_ context.Context, id string) (repository.Artifact, error) {
	for _, a := range w.byName {
		if a.ID == id {
			return a, nil
		}
	}
	return repository.Artifact{}, repository.ErrNotFound
}

func (w *memWriter) GetByName(_ context.Context, name string) (repository.Artifact, error) {
	a, ok := w.byName[name]
	if !ok {
		return repository.Artifact{}, repository.ErrNotFound
	}
	return a, nil
}

func (w *memWriter) Upsert(_ context.Context, a repository.Artifact, _ ...repository.UpsertOptions) (repository.Artifact, error) {
	a.ContentHash = repository.ContentHash(a.Content)
	if a.Version == "" {
		a.Version = "0.1.0"
	}
	if existing, ok := w.byName[a.Name]; ok {
		if existing.ContentHash == a.ContentHash {
			return existing, nil
		}
		next, err := repository.NextVersion(existing.Version, repository.BumpMinor)
		if err != nil {
			return repository.Artifact{}, err
		}
		a.ID, a.Version = existing.ID, next
	} else {
		w.seq++
		a.ID = "id-" + a.Name
	}
	w.byName[a.Name] = a
	return a, nil
}

func pluginFiles() map[string][]byte {
	return map[string][]byte{
		"repo-main/.cursor-plugin/plugin.json": []byte(`{"name":"sdlc.roles","version":"0.4.0","description":"SDLC roles",
			"variables":{"type":"object","properties":{"AES_MCP_WEB_URL":{"type":"string"}}}}`),
		"repo-main/rules/style.mdc":           []byte("---\ndescription: House style\nglobs: \"**/*.go\"\nalwaysApply: true\n---\n\nBe concise.\n"),
		"repo-main/skills/review-pr/SKILL.md": []byte("---\nname: review-pr\ndescription: Review a PR\ndisable-model-invocation: true\n---\n\n# Review\n\nRead the diff.\n"),
		"repo-main/skills/review-pr/run.sh":   []byte("#!/bin/sh\necho hi\n"),
		"repo-main/agents/sdlc-devops.md":     []byte("---\nname: sdlc-devops\ndescription: DevOps agent\nmodel: inherit\nreadonly: true\n---\n\nYou are DevOps.\n"),
		"repo-main/commands/summarize.md":     []byte("---\nname: summarize\ndescription: Summarize a diff\n---\n\nSummarize.\n"),
		"repo-main/mcp.json":                  []byte(`{"mcpServers":{"web":{"url":"${AES_MCP_WEB_URL}"},"pg":{"command":"npx","args":["pg"]}}}`),
		"repo-main/hooks/hooks.json":          []byte(`{"hooks":{}}`),
		"repo-main/README.md":                 []byte("# readme"),
	}
}

func TestParse_CursorPlugin_StripsRootAndMapsComponents(t *testing.T) {
	plan, err := importer.Parse(pluginFiles(), importer.Options{Prefix: "dsc-"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Format != importer.FormatPlugin || len(plan.Plugins) != 1 {
		t.Fatalf("plan = %+v", plan)
	}
	plug := plan.Plugins[0]
	if plug.Name != "sdlc.roles" || plug.Version != "0.4.0" || plug.Variables[0] != "AES_MCP_WEB_URL" {
		t.Fatalf("plugin = %+v", plug)
	}
	byName := map[string]importer.Item{}
	for _, it := range plug.Items {
		byName[it.Artifact.Name] = it
	}
	if len(byName) != 6 {
		t.Fatalf("items = %v", keys(byName))
	}
	rule, err := catalog.ParseRuleContent(byName["dsc-style"].Artifact.Content)
	if err != nil || !rule.AlwaysApply || rule.Globs[0] != "**/*.go" || rule.Body != "Be concise.\n" {
		t.Fatalf("rule = %+v (%v)", rule, err)
	}
	if byName["dsc-style"].Artifact.Description != "House style" || byName["dsc-style"].Artifact.Status != repository.StatusDraft {
		t.Fatalf("rule artifact = %+v", byName["dsc-style"].Artifact)
	}
	skill, _ := catalog.ParseSkillContent(byName["dsc-review-pr"].Artifact.Content)
	if skill.FrontMatter["disable-model-invocation"] != "true" || skill.Scripts["run.sh"] == "" || strings.Contains(skill.Body, "---") {
		t.Fatalf("skill = %+v", skill)
	}
	agent, _ := catalog.ParsePromptContent(byName["dsc-sdlc-devops"].Artifact.Content)
	if !agent.IsAgent() || agent.FrontMatter["model"] != "inherit" || agent.FrontMatter["readonly"] != "true" || agent.Role != "sdlc-devops" {
		t.Fatalf("agent = %+v", agent)
	}
	cmd, _ := catalog.ParsePromptContent(byName["dsc-summarize"].Artifact.Content)
	if cmd.Delivery != catalog.DeliveryCommand {
		t.Fatalf("command = %+v", cmd)
	}
	web, _ := catalog.ParseToolContent(byName["dsc-web"].Artifact.Content)
	if web.MCPSource != "web" || web.MCPServer != nil {
		t.Fatalf("placeholder server must not be stored: %+v", web)
	}
	pg, _ := catalog.ParseToolContent(byName["dsc-pg"].Artifact.Content)
	if pg.MCPServer["command"] != "npx" {
		t.Fatalf("pg = %+v", pg)
	}
	if len(plan.Warnings) != 1 || !strings.Contains(plan.Warnings[0], "hooks") {
		t.Fatalf("warnings = %v", plan.Warnings)
	}
}

func TestParse_WorkspaceAndClaudeLayouts(t *testing.T) {
	files := map[string][]byte{
		".cursor/rules/a.mdc":        []byte("---\ndescription: A\n---\nrule a\n"),
		".claude/agents/reviewer.md": []byte("---\nname: reviewer\ndescription: R\n---\nreview\n"),
		".agents/skills/s1/SKILL.md": []byte("---\nname: s1\ndescription: S\n---\nskill\n"),
		".cursor/prompts/legacy.md":  []byte("---\ndescription: L\n---\nlegacy prompt\n"),
		".mcp.json":                  []byte(`{"mcpServers":{"fs":{"command":"fs"}}}`),
		"harness.lock":               []byte(`{"package":"pkg-demo","version":"0.2.0"}`),
		"AGENTS.md":                  []byte("# agents"),
		".cursor/agents/README.md":   []byte("# not an agent"),
	}
	plan, err := importer.Parse(files, importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Format != importer.FormatWorkspace || plan.Plugins[0].Name != "pkg-demo" || plan.Plugins[0].Version != "0.2.0" {
		t.Fatalf("plan = %+v", plan)
	}
	items := plan.Plugins[0].Items
	if got := len(items); got != 6 {
		t.Fatalf("items = %d: %+v", got, items)
	}
	// Root AGENTS.md rides along as a prompt pinned with role agents-md.
	last := items[len(items)-1]
	if last.Kind != "prompt" || last.PinRole != catalog.PinRoleAgentsMD || last.Artifact.Name != "pkg-demo-agents-md" {
		t.Fatalf("AGENTS.md item = %+v", last)
	}
	if len(plan.Warnings) != 0 {
		t.Fatalf("warnings = %v", plan.Warnings)
	}
}

func TestParse_PrefixKeepsFileNamesAsAlias(t *testing.T) {
	files := map[string][]byte{
		".cursor-plugin/plugin.json": []byte(`{"name":"demo","version":"1.0.0"}`),
		"skills/review/SKILL.md":     []byte("---\nname: review\ndescription: R\n---\nreview\n"),
		"mcp.json":                   []byte(`{"mcpServers":{"fs":{"command":"fs"}}}`),
	}
	plan, err := importer.Parse(files, importer.Options{Prefix: "dsc-"})
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]importer.Item{}
	for _, it := range plan.Plugins[0].Items {
		byName[it.Artifact.Name] = it
	}
	if it := byName["dsc-review"]; it.Alias != "review" {
		t.Fatalf("skill alias = %q, want review (%+v)", it.Alias, it)
	}
	if it := byName["dsc-fs"]; it.Alias != "" {
		t.Fatalf("tools take no alias, got %q", it.Alias)
	}
}

func TestParse_Errors(t *testing.T) {
	if _, err := importer.Parse(map[string][]byte{"README.md": []byte("x")}, importer.Options{}); !errors.Is(err, importer.ErrNothingToImport) {
		t.Fatalf("err = %v", err)
	}
	dup := map[string][]byte{
		"rules/a.mdc":     []byte("---\ndescription: A\n---\nx\n"),
		"rules/sub/a.mdc": []byte("---\ndescription: A\n---\ny\n"),
	}
	if _, err := importer.Parse(dup, importer.Options{}); err == nil || !strings.Contains(err.Error(), "both import as") {
		t.Fatalf("duplicate names accepted: %v", err)
	}
}

// A Cursor plugin routinely ships `skills/x/SKILL.md` next to `agents/x.md`.
// Catalog names are unique, so the agent becomes `<prefix>prompt-x` and keeps
// `x` as its alias; export reproduces `agents/x.md` with `name: x`.
func TestParse_SkillAndAgentShareName(t *testing.T) {
	files := map[string][]byte{
		".cursor-plugin/plugin.json":   []byte(`{"name":"demo","version":"1.0.0"}`),
		"skills/sdlc-analyst/SKILL.md": []byte("---\nname: sdlc-analyst\ndescription: S\n---\nskill\n"),
		"agents/sdlc-analyst.md":       []byte("---\nname: sdlc-analyst\ndescription: A\n---\nagent\n"),
	}
	plan, err := importer.Parse(files, importer.Options{Prefix: "fe-"})
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]importer.Item{}
	for _, it := range plan.Plugins[0].Items {
		byName[it.Artifact.Name] = it
	}
	if _, ok := byName["fe-sdlc-analyst"]; !ok {
		t.Fatalf("skill keeps its name; got %v", keysOf(byName))
	}
	agent, ok := byName["fe-prompt-sdlc-analyst"]
	if !ok || agent.Kind != catalog.KindPrompt || agent.Alias != "sdlc-analyst" {
		t.Fatalf("agent = %+v, want kind prompt alias sdlc-analyst (names %v)", agent, keysOf(byName))
	}

	w := newWriter()
	if _, err := importer.Apply(context.Background(), w, plan, importer.Options{Prefix: "fe-"}, false); err != nil {
		t.Fatal(err)
	}
	for _, a := range w.byName {
		a.Status = repository.StatusPublished
		w.byName[a.Name] = a
	}
	pkg, err := w.GetByName(context.Background(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	atoms, err := catalog.ResolvePackage(context.Background(), w, pkg, catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := export.RenderCursorPlugin(catalog.NewSnapshot(pkg, atoms))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(bundle["agents/sdlc-analyst.md"]); !strings.Contains(got, "name: sdlc-analyst") {
		t.Fatalf("agents/sdlc-analyst.md = %q", got)
	}
	if _, ok := bundle["skills/sdlc-analyst/SKILL.md"]; !ok {
		t.Fatalf("skill missing from bundle: %v", export.SortedPaths(bundle))
	}
}

// Skill, subagent, and slash command may share one slug. The agent keeps the
// kind-prefixed name; the command adds its delivery so both prompts fit.
func TestParse_SkillAgentAndCommandShareName(t *testing.T) {
	files := map[string][]byte{
		".cursor-plugin/plugin.json":              []byte(`{"name":"demo","version":"1.0.0"}`),
		"skills/artifact-semantic-dedup/SKILL.md": []byte("---\nname: artifact-semantic-dedup\ndescription: S\n---\nskill\n"),
		"agents/artifact-semantic-dedup.md":       []byte("---\nname: artifact-semantic-dedup\ndescription: A\n---\nagent\n"),
		"commands/artifact-semantic-dedup.md":     []byte("---\ndescription: C\n---\ncommand\n"),
	}
	plan, err := importer.Parse(files, importer.Options{Prefix: "qa-"})
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]importer.Item{}
	for _, it := range plan.Plugins[0].Items {
		byName[it.Artifact.Name] = it
	}
	agent, ok := byName["qa-prompt-artifact-semantic-dedup"]
	if !ok || agent.Alias != "artifact-semantic-dedup" {
		t.Fatalf("agent = %+v, names %v", agent, keysOf(byName))
	}
	cmd, ok := byName["qa-prompt-command-artifact-semantic-dedup"]
	if !ok || cmd.Alias != "artifact-semantic-dedup" || cmd.Kind != catalog.KindPrompt {
		t.Fatalf("command = %+v, names %v", cmd, keysOf(byName))
	}

	w := newWriter()
	if _, err := importer.Apply(context.Background(), w, plan, importer.Options{Prefix: "qa-"}, false); err != nil {
		t.Fatal(err)
	}
	for _, a := range w.byName {
		a.Status = repository.StatusPublished
		w.byName[a.Name] = a
	}
	pkg, err := w.GetByName(context.Background(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	atoms, err := catalog.ResolvePackage(context.Background(), w, pkg, catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := export.RenderCursorPlugin(catalog.NewSnapshot(pkg, atoms))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"skills/artifact-semantic-dedup/SKILL.md",
		"agents/artifact-semantic-dedup.md",
		"commands/artifact-semantic-dedup.md",
	} {
		if _, ok := bundle[path]; !ok {
			t.Fatalf("missing %s in %v", path, export.SortedPaths(bundle))
		}
	}
}

func TestParse_AgentAndCommandShareName(t *testing.T) {
	files := map[string][]byte{
		".cursor-plugin/plugin.json":          []byte(`{"name":"demo","version":"1.0.0"}`),
		"agents/tc-case-fix-from-review.md":   []byte("---\nname: tc-case-fix-from-review\ndescription: A\n---\nagent\n"),
		"commands/tc-case-fix-from-review.md": []byte("---\ndescription: C\n---\ncommand\n"),
	}
	plan, err := importer.Parse(files, importer.Options{Prefix: "qa-"})
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]importer.Item{}
	for _, it := range plan.Plugins[0].Items {
		byName[it.Artifact.Name] = it
	}
	if _, ok := byName["qa-tc-case-fix-from-review"]; !ok {
		t.Fatalf("agent keeps the slug; names %v", keysOf(byName))
	}
	cmd, ok := byName["qa-prompt-tc-case-fix-from-review"]
	if !ok || cmd.Alias != "tc-case-fix-from-review" {
		t.Fatalf("command = %+v, names %v", cmd, keysOf(byName))
	}
}

// tools/*.mjs with a `tool:` header become script tools; env.example is
// regenerated on export from the union of their `env:` declarations.
func TestScriptTools_RoundTrip(t *testing.T) {
	script := "#!/usr/bin/env node\n// tool: jira-issue\n// usage: jira-issue --key <KEY>\n// env: JIRA_URL JIRA_TOKEN [JIRA_FIELDS]\nconsole.log('hi');\n"
	files := map[string][]byte{
		".cursor-plugin/plugin.json": []byte(`{"name":"demo","version":"1.0.0"}`),
		"tools/jira-issue.mjs":       []byte(script),
		"tools/gitlab-push.mjs":      []byte("// tool: gitlab-push\n// env: GITLAB_TOKEN JIRA_URL\nx\n"),
		"tools/helper.mjs":           []byte("export const x = 1;\n"),
		"tools/.env":                 []byte("JIRA_TOKEN=secret\n"),
		"tools/env.example":          []byte("# Jira base URL\nJIRA_URL=https://jira.example.com\n\n# PAT\nJIRA_TOKEN=\n\n# Fields for jira-issue\nJIRA_FIELDS=summary,status\n"),
	}
	plan, err := importer.Parse(files, importer.Options{Prefix: "fe-"})
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]importer.Item{}
	for _, it := range plan.Plugins[0].Items {
		byName[it.Artifact.Name] = it
	}
	it, ok := byName["fe-jira-issue"]
	if !ok || it.Kind != catalog.KindTool {
		t.Fatalf("jira-issue tool missing: %v", keysOf(byName))
	}
	content, err := catalog.ParseToolContent(it.Artifact.Content)
	if err != nil {
		t.Fatal(err)
	}
	if content.ScriptFile != "jira-issue.mjs" || content.Script != script || content.Usage != "jira-issue --key <KEY>" {
		t.Fatalf("content = %+v", content)
	}
	if len(content.Env) != 3 || content.Env[0].Name != "JIRA_URL" || !content.Env[0].Required || content.Env[0].Default != "https://jira.example.com" ||
		content.Env[2].Name != "JIRA_FIELDS" || content.Env[2].Required || content.Env[2].Description != "Fields for jira-issue" {
		t.Fatalf("env = %+v", content.Env)
	}
	if _, leaked := byName["fe-helper"]; leaked {
		t.Fatal("helper without header must not become a tool")
	}
	if !strings.Contains(strings.Join(plan.Warnings, "\n"), "helper.mjs") || !strings.Contains(strings.Join(plan.Warnings, "\n"), ".env") {
		t.Fatalf("warnings = %v", plan.Warnings)
	}

	w := newWriter()
	if _, err := importer.Apply(context.Background(), w, plan, importer.Options{Prefix: "fe-"}, false); err != nil {
		t.Fatal(err)
	}
	for _, a := range w.byName {
		a.Status = repository.StatusPublished
		w.byName[a.Name] = a
	}
	pkg, _ := w.GetByName(context.Background(), "demo")
	atoms, err := catalog.ResolvePackage(context.Background(), w, pkg, catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := export.RenderCursorPlugin(catalog.NewSnapshot(pkg, atoms))
	if err != nil {
		t.Fatal(err)
	}
	if string(bundle["tools/jira-issue.mjs"]) != script {
		t.Fatalf("script not reproduced: %q", bundle["tools/jira-issue.mjs"])
	}
	if _, leaked := bundle["tools/.env"]; leaked {
		t.Fatal(".env must never be exported")
	}
	example := string(bundle["tools/env.example"])
	for _, want := range []string{"JIRA_URL=https://jira.example.com", "JIRA_TOKEN=", "JIRA_FIELDS=summary,status", "GITLAB_TOKEN=", "used by: gitlab-push.mjs, jira-issue.mjs", "# Fields for jira-issue"} {
		if !strings.Contains(example, want) {
			t.Fatalf("env.example lacks %q:\n%s", want, example)
		}
	}
}

func keysOf(m map[string]importer.Item) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestApply_DryRunThenWriteThenUnchanged(t *testing.T) {
	ctx := context.Background()
	plan, err := importer.Parse(pluginFiles(), importer.Options{Prefix: "dsc-"})
	if err != nil {
		t.Fatal(err)
	}
	w := newWriter()
	dry, err := importer.Apply(ctx, w, plan, importer.Options{OntologyRefs: []string{"role.ai-sdlc"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !dry.DryRun || len(w.byName) != 0 || dry.Packages[0].Action != importer.ActionCreate {
		t.Fatalf("dry run wrote or misreported: %+v", dry)
	}

	rep, err := importer.Apply(ctx, w, plan, importer.Options{OntologyRefs: []string{"role.ai-sdlc"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	pkg := rep.Packages[0]
	if pkg.Name != "sdlc.roles" || pkg.Action != importer.ActionCreate || pkg.Version != "0.4.0" || len(pkg.Items) != 6 {
		t.Fatalf("package = %+v", pkg)
	}
	saved := w.byName["sdlc.roles"]
	content, err := catalog.ParsePackageContent(saved.Content)
	if err != nil || len(content.Pins) != 6 || content.Pins[0].Version != "0.1.0" {
		t.Fatalf("pins = %+v (%v)", content, err)
	}
	if saved.OntologyRefs[1] != "role.ai-sdlc" || w.byName["dsc-style"].OntologyRefs[1] != "role.ai-sdlc" {
		t.Fatalf("refs not attached: %v / %v", saved.OntologyRefs, w.byName["dsc-style"].OntologyRefs)
	}

	again, err := importer.Apply(ctx, w, plan, importer.Options{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if again.Packages[0].Action != importer.ActionUnchanged {
		t.Fatalf("second import = %+v", again.Packages[0])
	}
	for _, it := range again.Packages[0].Items {
		if it.Action != importer.ActionUnchanged {
			t.Fatalf("item %s = %s", it.Name, it.Action)
		}
	}

	files := pluginFiles()
	files["repo-main/rules/style.mdc"] = []byte("---\ndescription: House style\n---\n\nBe terse.\n")
	plan2, _ := importer.Parse(files, importer.Options{Prefix: "dsc-"})
	w.byName["dsc-style"] = withRefs(w.byName["dsc-style"], "domain.go")
	rep3, err := importer.Apply(ctx, w, plan2, importer.Options{}, false)
	if err != nil {
		t.Fatal(err)
	}
	var styleRes importer.Result
	for _, it := range rep3.Packages[0].Items {
		if it.Name == "dsc-style" {
			styleRes = it
		}
	}
	if styleRes.Action != importer.ActionUpdate || styleRes.Version != "0.2.0" {
		t.Fatalf("changed rule = %+v", styleRes)
	}
	if rep3.Packages[0].Action != importer.ActionUpdate || w.byName["sdlc.roles"].Version != "0.5.0" {
		t.Fatalf("package after change = %+v (v%s)", rep3.Packages[0], w.byName["sdlc.roles"].Version)
	}
	if refs := w.byName["dsc-style"].OntologyRefs; !contains(refs, "domain.go") || !contains(refs, "role.ai-sdlc") {
		t.Fatalf("re-import dropped tags: %v", refs)
	}
}

// TestRoundTrip_ExportImportExport is the acceptance check: a plugin
// rendered by AES imports back into an equivalent set and re-renders to the
// same component files.
func TestRoundTrip_ExportImportExport(t *testing.T) {
	ctx := context.Background()
	rule := repository.Artifact{
		ID: "r1", Name: "style", Type: repository.TypeRule, Version: "1.0.0", Status: repository.StatusPublished,
		ContentHash: "h1", Description: "House style",
		Content: map[string]any{"catalog_kind": "rule", "body": "Be concise.\n", "always_apply": true, "globs": []any{"**/*.go"}},
	}
	skill := repository.Artifact{
		ID: "s1", Name: "review-pr", Type: repository.TypeSkill, Version: "1.0.0", Status: repository.StatusPublished,
		ContentHash: "h2", Description: "Review a PR",
		Content: map[string]any{"catalog_kind": "skill", "body": "# Review\n\nRead the diff.\n",
			"front_matter": map[string]any{"disable-model-invocation": "true"}, "scripts": map[string]any{"run.sh": "echo\n"}},
	}
	agent := repository.Artifact{
		ID: "a1", Name: "sdlc-devops", Type: repository.TypePrompt, Version: "1.0.0", Status: repository.StatusPublished,
		ContentHash: "h3", Description: "DevOps agent",
		Content: map[string]any{"catalog_kind": "prompt", "delivery": "agent", "body": "You are DevOps.\n",
			"front_matter": map[string]any{"model": "inherit"}},
	}
	tool := repository.Artifact{
		ID: "t1", Name: "pg", Type: repository.TypeTool, Version: "1.0.0", Status: repository.StatusPublished,
		ContentHash: "h4", Description: "MCP server pg",
		Content: map[string]any{"catalog_kind": "tool", "backend": "mcp", "mcp_source": "pg", "mcp_server": map[string]any{"command": "npx"}},
	}
	pkg := repository.Artifact{
		Name: "sdlc.roles", Type: repository.TypePackage, Version: "0.4.0", Status: repository.StatusPublished, Description: "SDLC roles",
		Content: map[string]any{"catalog_kind": "package"},
	}
	first, err := export.RenderCursorPlugin(catalog.NewSnapshot(pkg, []catalog.ResolvedAtom{
		{Pin: catalog.PackagePin{Kind: "rule", ID: "style"}, Artifact: rule},
		{Pin: catalog.PackagePin{Kind: "skill", ID: "review-pr"}, Artifact: skill},
		{Pin: catalog.PackagePin{Kind: "prompt", ID: "sdlc-devops"}, Artifact: agent},
		{Pin: catalog.PackagePin{Kind: "tool", ID: "pg"}, Artifact: tool},
	}))
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := export.WriteZip(&buf, first); err != nil {
		t.Fatal(err)
	}
	files, err := importer.FromZip(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := importer.Parse(files, importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	w := newWriter()
	if _, err := importer.Apply(ctx, w, plan, importer.Options{}, false); err != nil {
		t.Fatal(err)
	}

	// Approve everything the import produced and render again.
	for name, a := range w.byName {
		a.Status = repository.StatusPublished
		w.byName[name] = a
	}
	savedPkg := w.byName["sdlc.roles"]
	atoms, err := catalog.ResolvePackage(ctx, w, savedPkg, catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := export.RenderCursorPlugin(catalog.NewSnapshot(savedPkg, atoms))
	if err != nil {
		t.Fatal(err)
	}
	for p, raw := range first {
		if p == export.LockFile {
			continue
		}
		if got := second[p]; !bytes.Equal(got, raw) {
			t.Fatalf("%s drifted after round trip:\n--- first\n%s\n--- second\n%s", p, raw, got)
		}
	}
	if len(second) != len(first) {
		t.Fatalf("file count %d vs %d: %v", len(second), len(first), export.SortedPaths(second))
	}
}

func withRefs(a repository.Artifact, refs ...string) repository.Artifact {
	a.OntologyRefs = append(a.OntologyRefs, refs...)
	return a
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// OpenSpec change folders import as documents plus a change atom; the
// package pins only the change, and export reproduces the folder.
func TestParse_OpenSpecChange(t *testing.T) {
	files := map[string][]byte{
		".cursor/rules/style.mdc":                       []byte("---\ndescription: style\n---\nBe brief.\n"),
		"openspec/changes/add-x/proposal.md":            []byte("# Add X\n\nWhy.\n"),
		"openspec/changes/add-x/tasks.md":               []byte("- [ ] do it\n"),
		"openspec/changes/add-x/specs/catalog/spec.md":  []byte("## ADDED Requirements\n"),
		"openspec/changes/archive/2020-old/proposal.md": []byte("# Old\n"),
		"openspec/changes/add-x/notes.txt":              []byte("ignored"),
	}
	plan, err := importer.Parse(files, importer.Options{PackageName: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	for _, it := range plan.Plugins[0].Items {
		kinds[it.Artifact.Name] = it.Kind
	}
	for name, kind := range map[string]string{
		"add-x-proposal": catalog.KindOpenSpecDocument, "add-x-tasks": catalog.KindOpenSpecDocument,
		"add-x-spec-catalog": catalog.KindOpenSpecDocument, "add-x": catalog.KindOpenSpecChange,
	} {
		if kinds[name] != kind {
			t.Errorf("%s = %q, want %s (all: %v)", name, kinds[name], kind, kinds)
		}
	}
	if _, ok := kinds["2020-old"]; ok {
		t.Error("archived change imported")
	}

	w := newWriter()
	rep, err := importer.Apply(context.Background(), w, plan, importer.Options{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rep.Packages[0].Pins, ","); strings.Contains(got, "proposal") || !strings.Contains(got, "openspec_change:add-x") {
		t.Fatalf("pins = %s", got)
	}
	for _, a := range w.byName {
		a.Status = repository.StatusPublished
		w.byName[a.Name] = a
	}
	pkg, _ := w.GetByName(context.Background(), "demo")
	atoms, err := catalog.ResolvePackage(context.Background(), w, pkg, catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := export.RenderCursorPlugin(catalog.NewSnapshot(pkg, atoms))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"openspec/changes/add-x/proposal.md", "openspec/changes/add-x/tasks.md", "openspec/changes/add-x/specs/catalog/spec.md"} {
		if _, ok := bundle[p]; !ok {
			t.Errorf("bundle lacks %s; has %v", p, keysOfBundle(bundle))
		}
	}
}

func keysOfBundle(b export.Bundle) []string {
	out := make([]string, 0, len(b))
	for k := range b {
		out = append(out, k)
	}
	return out
}
