// Package export renders a resolved catalog package into the file layout of
// an agent harness. Two Cursor layouts are implemented: a Cursor Plugin
// (the installable unit, `.cursor-plugin/plugin.json` + component dirs) and
// the workspace `.cursor/` tree. Other SOTA targets report
// `compat: unsupported` instead of inventing files.
package export

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// Export targets.
const (
	// TargetCursorPlugin is the default: a Cursor Plugin directory.
	TargetCursorPlugin = "cursor-plugin"
	// TargetCursor is the workspace `.cursor/` layout of a repository.
	TargetCursor = "cursor"
)

// LockFile is the bundle manifest written next to the rendered files.
const LockFile = "harness.lock"

// PluginManifest is the Cursor Plugin manifest path inside a plugin.
const PluginManifest = ".cursor-plugin/plugin.json"

// MarketplaceManifest indexes a multi-plugin bundle.
const MarketplaceManifest = ".cursor-plugin/marketplace.json"

// Bundle maps a path relative to the bundle root onto file bytes.
type Bundle map[string][]byte

// layout is where each component kind lands for a target.
type layout struct {
	target   string
	rules    string
	skills   string
	agents   string
	commands string
	mcp      string
	tools    string
	openspec string
	manifest string
}

var layouts = map[string]layout{
	TargetCursorPlugin: {
		target: TargetCursorPlugin, rules: "rules", skills: "skills", agents: "agents",
		commands: "commands", mcp: "mcp.json", tools: catalog.ToolsDir, openspec: "openspec/changes", manifest: PluginManifest,
	},
	TargetCursor: {
		target: TargetCursor, rules: ".cursor/rules", skills: ".cursor/skills", agents: ".cursor/agents",
		commands: ".cursor/commands", mcp: ".cursor/mcp.json", tools: ".cursor/" + catalog.ToolsDir, openspec: "openspec/changes",
	},
}

// lockAtom records one resolved atom and the files it produced.
type lockAtom struct {
	ID          string   `json:"id,omitempty"`
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	ContentHash string   `json:"content_hash"`
	Pin         string   `json:"pin"`
	ChangeID    string   `json:"change_id,omitempty"`
	Role        string   `json:"role,omitempty"`
	Files       []string `json:"files"`
}

// Lock is the harness.lock document.
type Lock struct {
	Package string     `json:"package"`
	Version string     `json:"version"`
	Digest  string     `json:"digest"`
	Target  string     `json:"target"`
	Atoms   []lockAtom `json:"atoms"`
}

// RenderCursor renders the workspace `.cursor/` layout.
func RenderCursor(snap catalog.Snapshot) (Bundle, error) {
	return render(layouts[TargetCursor], snap, true)
}

// RenderCursorPlugin renders a Cursor Plugin directory.
func RenderCursorPlugin(snap catalog.Snapshot) (Bundle, error) {
	return render(layouts[TargetCursorPlugin], snap, true)
}

// RenderUnchecked renders without bundle validation so a caller can report
// every format problem (see Problems) instead of failing on the first.
func RenderUnchecked(target string, snap catalog.Snapshot) (Bundle, error) {
	l, ok := layouts[NormalizeTarget(target)]
	if !ok {
		return nil, fmt.Errorf("%w: target %q", ErrUnsupportedTarget, target)
	}
	return render(l, snap, false)
}

func render(l layout, snap catalog.Snapshot, validate bool) (Bundle, error) {
	bundle := Bundle{}
	atoms := make([]lockAtom, 0, len(snap.Atoms))
	// mcpServers is accumulated across tool atoms into a single config file.
	mcpServers := map[string]any{}
	mcpOwner := map[string]string{}
	// envs is accumulated across script tools into tools/env.example.
	var envs []toolEnvOwner

	for _, atom := range snap.Atoms {
		var files []string
		var err error
		switch {
		case atom.IsOpenSpecDocument():
			files, err = renderOpenSpecDocument(l, bundle, atom)
		case atom.Pin.Role == catalog.PinRoleAgentsMD:
			files, err = renderAgentsMD(bundle, atom)
		case atom.Artifact.Type == repository.TypeRule:
			files, err = renderRule(l, bundle, atom)
		case atom.Artifact.Type == repository.TypeSkill:
			files, err = renderSkill(l, bundle, atom)
		case atom.Artifact.Type == repository.TypePrompt:
			files, err = renderPrompt(l, bundle, atom)
		case atom.Artifact.Type == repository.TypeTool:
			files, err = renderTool(l, bundle, mcpServers, mcpOwner, &envs, atom)
		default:
			err = fmt.Errorf("no %s renderer for type %q", l.target, atom.Artifact.Type)
		}
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", atom.Artifact.Name, err)
		}
		atoms = append(atoms, lockAtom{
			ID:          atom.Artifact.ID,
			Kind:        string(atom.Artifact.Type),
			Name:        atom.Artifact.Name,
			Version:     atom.Artifact.Version,
			ContentHash: atom.Artifact.ContentHash,
			Pin:         atom.Pin.String(),
			ChangeID:    atom.ChangeID,
			Role:        atom.Role,
			Files:       files,
		})
	}

	if len(envs) > 0 {
		bundle[path.Join(l.tools, catalog.EnvExample)] = renderEnvExample(envs)
	}

	var variables []string
	if len(mcpServers) > 0 {
		raw, err := marshalJSON(map[string]any{"mcpServers": mcpServers})
		if err != nil {
			return nil, err
		}
		bundle[l.mcp] = raw
		variables = placeholders(raw)
	}

	if l.manifest != "" {
		raw, err := marshalJSON(pluginManifest(snap, variables))
		if err != nil {
			return nil, err
		}
		bundle[l.manifest] = raw
	}

	raw, err := marshalJSON(Lock{
		Package: snap.Name,
		Version: snap.Version,
		Digest:  snap.Digest,
		Target:  l.target,
		Atoms:   atoms,
	})
	if err != nil {
		return nil, err
	}
	bundle[LockFile] = raw

	if validate {
		if err := Validate(l.target, bundle); err != nil {
			return nil, err
		}
	}
	return bundle, nil
}

// pluginManifest builds `.cursor-plugin/plugin.json`. Components are found
// by Cursor's default folder discovery, so only identity and variables are
// declared.
func pluginManifest(snap catalog.Snapshot, variables []string) map[string]any {
	m := map[string]any{
		"name":    catalog.PluginName(snap.Name),
		"version": snap.Version,
	}
	if snap.Description != "" {
		m["description"] = snap.Description
	}
	if len(variables) > 0 {
		props := map[string]any{}
		for _, v := range variables {
			props[v] = map[string]any{
				"type":        "string",
				"title":       v,
				"description": "Set in Cursor → Plugins → Configure; substituted into ${" + v + "} in mcp.json.",
			}
		}
		m["variables"] = map[string]any{
			"type":       "object",
			"properties": props,
			"required":   variables,
		}
	}
	return m
}

// placeholderRe matches `${VAR}` plugin variable tokens.
var placeholderRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// builtinPlaceholders are expanded by Cursor itself and must not be declared.
var builtinPlaceholders = map[string]bool{"CURSOR_PLUGIN_ROOT": true, "CLAUDE_PLUGIN_ROOT": true}

// placeholders lists the distinct variable names referenced in raw.
func placeholders(raw []byte) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range placeholderRe.FindAllSubmatch(raw, -1) {
		name := string(m[1])
		if builtinPlaceholders[name] || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// splitBody strips a front matter block an author may have left in the
// stored body so the renderer never emits two blocks.
func splitBody(body string) ([]catalog.FrontMatterField, string) {
	fields, rest, ok := catalog.SplitFrontMatter(body)
	if !ok {
		return nil, body
	}
	return fields, rest
}

// mergeFront layers stored fields over what the body carried, with the
// renderer's own identity fields winning.
func mergeFront(bodyFields []catalog.FrontMatterField, stored map[string]string, identity ...catalog.FrontMatterField) []catalog.FrontMatterField {
	out := append([]catalog.FrontMatterField{}, bodyFields...)
	for _, f := range catalog.FieldsFromMap(stored) {
		out = catalog.SetField(out, f.Key, f.Value)
	}
	for _, f := range identity {
		if f.Value == "" {
			if _, has := catalog.GetField(out, f.Key); has {
				continue
			}
		}
		out = catalog.SetField(out, f.Key, f.Value)
	}
	// Identity keys first for readability.
	order := make([]string, 0, len(identity))
	for _, f := range identity {
		order = append(order, f.Key)
	}
	return reorder(out, order)
}

func reorder(fields []catalog.FrontMatterField, first []string) []catalog.FrontMatterField {
	out := make([]catalog.FrontMatterField, 0, len(fields))
	for _, k := range first {
		if v, ok := catalog.GetField(fields, k); ok {
			out = append(out, catalog.FrontMatterField{Key: k, Value: v})
		}
	}
	for _, f := range fields {
		if _, done := catalog.GetField(out, f.Key); !done {
			out = append(out, f)
		}
	}
	return out
}

// renderRule writes one `rules/<name>.mdc` file.
func renderRule(l layout, bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.ParseRuleContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	bodyFields, body := splitBody(content.Body)
	if strings.TrimSpace(body) == "" {
		return nil, fmt.Errorf("rule body is empty")
	}
	front := mergeFront(bodyFields, nil,
		catalog.FrontMatterField{Key: "description", Value: atom.Artifact.Description},
		catalog.FrontMatterField{Key: "globs", Value: strings.Join(content.Globs, ",")},
		catalog.FrontMatterField{Key: "alwaysApply", Value: fmt.Sprintf("%t", content.AlwaysApply)},
	)
	if g, _ := catalog.GetField(front, "globs"); g == "" {
		front = dropField(front, "globs")
	}
	p := path.Join(l.rules, atom.Pin.ExportName(atom.Artifact.Name)+".mdc")
	bundle[p] = []byte(catalog.JoinFrontMatter(front, strings.TrimRight(body, "\n")+"\n"))
	return []string{p}, nil
}

// renderSkill writes `skills/<name>/SKILL.md` plus companion scripts.
func renderSkill(l layout, bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.ParseSkillContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	bodyFields, body := splitBody(content.Body)
	if strings.TrimSpace(body) == "" {
		return nil, fmt.Errorf("skill body is empty")
	}
	name := atom.Pin.ExportName(atom.Artifact.Name)
	dir := path.Join(l.skills, name)
	front := mergeFront(bodyFields, content.FrontMatter,
		catalog.FrontMatterField{Key: "name", Value: name},
		catalog.FrontMatterField{Key: "description", Value: atom.Artifact.Description},
	)
	files := []string{path.Join(dir, "SKILL.md")}
	bundle[files[0]] = []byte(catalog.JoinFrontMatter(front, strings.TrimRight(body, "\n")+"\n"))
	for _, name := range sortedKeys(content.Scripts) {
		rel := path.Clean(name)
		if strings.HasPrefix(rel, "..") || path.IsAbs(rel) {
			return nil, fmt.Errorf("script path %q escapes the skill directory", name)
		}
		p := path.Join(dir, rel)
		bundle[p] = []byte(content.Scripts[name])
		files = append(files, p)
	}
	return files, nil
}

// renderPrompt writes an agent (`agents/<name>.md`) or a command
// (`commands/<name>.md`) depending on the prompt delivery.
func renderPrompt(l layout, bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.ParsePromptContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	bodyFields, body := splitBody(content.Body)
	if strings.TrimSpace(body) == "" {
		return nil, fmt.Errorf("prompt body is empty")
	}
	slug := atom.Pin.ExportName(atom.Artifact.Name)
	identity := []catalog.FrontMatterField{
		{Key: "name", Value: slug},
		{Key: "description", Value: atom.Artifact.Description},
	}
	dir := l.commands
	if content.IsAgent() {
		dir = l.agents
		identity = append(identity, catalog.FrontMatterField{Key: "model", Value: ""})
	}
	front := mergeFront(bodyFields, content.FrontMatter, identity...)
	if content.IsAgent() {
		if m, _ := catalog.GetField(front, "model"); m == "" {
			front = catalog.SetField(front, "model", "inherit")
		}
	} else if len(content.Variables) > 0 {
		front = catalog.SetField(front, "variables", strings.Join(content.Variables, ","))
	}
	p := path.Join(dir, slug+".md")
	bundle[p] = []byte(catalog.JoinFrontMatter(front, strings.TrimRight(body, "\n")+"\n"))
	return []string{p}, nil
}

// renderAgentsMD writes the package's root AGENTS.md from a prompt pinned
// with role `agents-md`. AGENTS.md is plain markdown: any front matter the
// author left in the body is dropped, harness fields do not apply.
func renderAgentsMD(bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	if atom.Artifact.Type != repository.TypePrompt {
		return nil, fmt.Errorf("%s pin must be a prompt, got %s", catalog.PinRoleAgentsMD, atom.Artifact.Type)
	}
	content, err := catalog.ParsePromptContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	_, body := splitBody(content.Body)
	if strings.TrimSpace(body) == "" {
		return nil, fmt.Errorf("AGENTS.md prompt body is empty")
	}
	if _, clash := bundle[catalog.AgentsMDFile]; clash {
		return nil, fmt.Errorf("two pins render to %s", catalog.AgentsMDFile)
	}
	bundle[catalog.AgentsMDFile] = []byte(strings.TrimRight(body, "\n") + "\n")
	return []string{catalog.AgentsMDFile}, nil
}

// toolEnvOwner is one env declaration together with the tool that needs it.
type toolEnvOwner struct {
	tool string
	env  catalog.ToolEnv
}

// renderTool folds an MCP-backed tool into the shared mcp.json config and
// writes a script-backed tool as `tools/<script_file>`. DSL tools have no
// Cursor file and are recorded in the lock only.
func renderTool(l layout, bundle Bundle, servers map[string]any, owner map[string]string, envs *[]toolEnvOwner, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.ParseToolContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	if content.IsScript() {
		p := path.Join(l.tools, content.ScriptFile)
		if _, clash := bundle[p]; clash {
			return nil, fmt.Errorf("two tools render to %s", p)
		}
		bundle[p] = []byte(strings.TrimRight(content.Script, "\n") + "\n")
		for _, e := range content.Env {
			*envs = append(*envs, toolEnvOwner{tool: content.ScriptFile, env: e})
		}
		return []string{p}, nil
	}
	if content.Backend != catalog.BackendMCP {
		return nil, nil
	}
	source := content.MCPSource
	if source == "" {
		return nil, fmt.Errorf("mcp tool has no mcp_source")
	}
	cfg := any(content.MCPServer)
	if len(content.MCPServer) == 0 {
		// No transport is stored on the artifact: declare a plugin variable
		// instead of guessing a URL.
		cfg = map[string]any{"url": "${" + envVar(source) + "}"}
	}
	if existing, ok := servers[source]; ok {
		if !jsonEqual(existing, cfg) {
			return nil, fmt.Errorf("mcp source %q has conflicting server config in %s and %s",
				source, owner[source], atom.Artifact.Name)
		}
		return []string{l.mcp}, nil
	}
	servers[source] = cfg
	owner[source] = atom.Artifact.Name
	return []string{l.mcp}, nil
}

// renderEnvExample writes `tools/env.example`: every variable the script
// tools read, once, with the tools that use it, its description and default.
// The operator copies it to `tools/.env`, which stays out of git.
func renderEnvExample(envs []toolEnvOwner) []byte {
	type entry struct {
		env   catalog.ToolEnv
		tools []string
	}
	byName := map[string]*entry{}
	var order []string
	for _, e := range envs {
		en, ok := byName[e.env.Name]
		if !ok {
			en = &entry{env: e.env}
			byName[e.env.Name] = en
			order = append(order, e.env.Name)
		}
		en.tools = append(en.tools, e.tool)
		if en.env.Description == "" {
			en.env.Description = e.env.Description
		}
		if en.env.Default == "" {
			en.env.Default = e.env.Default
		}
		en.env.Required = en.env.Required || e.env.Required
	}
	sort.Strings(order)
	var b strings.Builder
	b.WriteString("# Copy to " + catalog.ToolsDir + "/" + catalog.EnvFile + " and fill in. The tools read only that file; never commit it.\n")
	for _, name := range order {
		en := byName[name]
		sort.Strings(en.tools)
		b.WriteString("\n")
		if en.env.Description != "" {
			b.WriteString("# " + en.env.Description + "\n")
		}
		req := "optional"
		if en.env.Required {
			req = "required"
		}
		b.WriteString("# " + req + "; used by: " + strings.Join(dedupe(en.tools), ", ") + "\n")
		b.WriteString(name + "=" + en.env.Default + "\n")
	}
	return []byte(b.String())
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// renderOpenSpecDocument writes one document of a change folder.
func renderOpenSpecDocument(l layout, bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.Decode[catalog.OpenSpecDocumentContent](atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	dir := path.Join(l.openspec, catalog.Slug(atom.ChangeID))
	var p string
	switch atom.Role {
	case catalog.RoleProposal, catalog.RoleDesign, catalog.RoleTasks:
		p = path.Join(dir, atom.Role+".md")
	case catalog.RoleSpec:
		capability := content.Capability
		if capability == "" {
			capability = atom.Artifact.Name
		}
		p = path.Join(dir, "specs", catalog.Slug(capability), "spec.md")
	default:
		return nil, fmt.Errorf("unknown openspec role %q", atom.Role)
	}
	if _, clash := bundle[p]; clash {
		return nil, fmt.Errorf("two documents render to %s", p)
	}
	bundle[p] = []byte(strings.TrimRight(content.Body, "\n") + "\n")
	return []string{p}, nil
}

func dropField(fields []catalog.FrontMatterField, key string) []catalog.FrontMatterField {
	out := fields[:0]
	for _, f := range fields {
		if f.Key != key {
			out = append(out, f)
		}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// envVar builds the plugin variable name for an MCP source.
func envVar(source string) string {
	upper := strings.ToUpper(source)
	var sb strings.Builder
	for _, r := range upper {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
			continue
		}
		sb.WriteByte('_')
	}
	return "AES_MCP_" + sb.String() + "_URL"
}

// marshalJSON produces stable, newline-terminated JSON.
func marshalJSON(v any) ([]byte, error) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal json: %w", err)
	}
	return append(raw, '\n'), nil
}

func jsonEqual(a, b any) bool {
	ja, err := json.Marshal(a)
	if err != nil {
		return false
	}
	jb, err := json.Marshal(b)
	if err != nil {
		return false
	}
	return string(ja) == string(jb)
}
