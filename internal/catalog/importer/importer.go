// Package importer turns a harness directory (Cursor Plugin, Cursor
// multi-plugin repository, Agent Plugin, or a workspace `.cursor/` /
// `.claude/` / `.agents/` tree) into catalog artifacts plus one package per
// plugin, so a set exported from AES — or authored anywhere in the standard
// layout — round-trips back into the catalog.
package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// Formats detected by Parse.
const (
	FormatMarketplace = "cursor-marketplace"
	FormatPlugin      = "cursor-plugin"
	FormatAgentPlugin = "agent-plugin"
	FormatWorkspace   = "workspace"
)

// ErrNothingToImport is returned when no component is recognised.
var ErrNothingToImport = errors.New("import: no rules, skills, agents, commands or mcp servers found")

// Options tune how files become artifacts.
type Options struct {
	// Prefix is prepended to every atom name (e.g. `shift-dsc-`) so imports
	// from different sources do not collide.
	Prefix string
	// PackageName overrides the package name (plugin manifest name wins when
	// several plugins are imported).
	PackageName string
	// OntologyRefs are attached to every created artifact and package.
	OntologyRefs []string
	// Actor is recorded as provenance.created_by.
	Actor string
}

// Item is one atom parsed from a file.
type Item struct {
	Artifact   repository.Artifact `json:"artifact"`
	Kind       string              `json:"kind"`
	SourcePath string              `json:"source_path"`
	// Alias is the file name the component had in the archive when it
	// differs from the artifact name (a prefix was applied), so re-export
	// reproduces the original layout.
	Alias string `json:"alias,omitempty"`
	// PinRole is set for AGENTS.md (`agents-md`).
	PinRole string `json:"pin_role,omitempty"`
	// Unpinned items are stored but not pinned by the package: OpenSpec
	// documents arrive through their change.
	Unpinned bool `json:"unpinned,omitempty"`
}

// PluginPlan is one installable unit: atoms plus the package that pins them.
type PluginPlan struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description,omitempty"`
	Root        string   `json:"root"`
	Items       []Item   `json:"items"`
	Variables   []string `json:"variables,omitempty"`
}

// Plan is the parsed import before anything is written.
type Plan struct {
	Format   string       `json:"format"`
	Plugins  []PluginPlan `json:"plugins"`
	Warnings []string     `json:"warnings,omitempty"`
}

// Parse recognises the layout and builds a plan. files map forward-slash
// paths relative to the archive root onto bytes.
func Parse(files map[string][]byte, opts Options) (Plan, error) {
	files = stripCommonRoot(files)
	p := &parser{files: files, opts: opts}

	switch {
	case has(files, ".cursor-plugin/marketplace.json"):
		return p.marketplace()
	case has(files, ".cursor-plugin/plugin.json"):
		plan := Plan{Format: FormatPlugin}
		plug, err := p.plugin("", pluginLayout)
		if err != nil {
			return Plan{}, err
		}
		plan.Plugins = []PluginPlan{plug}
		plan.Warnings = p.warnings
		return plan, nil
	case has(files, "plugin.json"):
		plan := Plan{Format: FormatAgentPlugin}
		plug, err := p.plugin("", agentPluginLayout)
		if err != nil {
			return Plan{}, err
		}
		plan.Plugins = []PluginPlan{plug}
		plan.Warnings = p.warnings
		return plan, nil
	default:
		plan, err := p.workspace()
		if !errors.Is(err, ErrNothingToImport) {
			return plan, err
		}
		// A plugin directory shipped without its manifest.
		plug, err := p.plugin("", pluginLayout)
		if err != nil {
			return Plan{}, err
		}
		return Plan{Format: FormatPlugin, Plugins: []PluginPlan{plug}, Warnings: p.warnings}, nil
	}
}

type componentLayout struct {
	manifest string
	rules    string
	skills   []string
	agents   []string
	commands []string
	mcp      []string
	tools    string
}

var pluginLayout = componentLayout{
	manifest: ".cursor-plugin/plugin.json", rules: "rules", skills: []string{"skills"},
	agents: []string{"agents"}, commands: []string{"commands"}, mcp: []string{"mcp.json"},
	tools: catalog.ToolsDir,
}

var agentPluginLayout = componentLayout{
	manifest: "plugin.json", skills: []string{"skills"}, mcp: []string{"mcp.json"},
}

// workspaceLayout covers Cursor, Claude Code and the Agent Skills shared dir.
var workspaceLayout = componentLayout{
	rules:    ".cursor/rules",
	skills:   []string{".cursor/skills", ".claude/skills", ".agents/skills"},
	agents:   []string{".cursor/agents", ".claude/agents"},
	commands: []string{".cursor/commands", ".cursor/prompts", ".claude/commands"},
	mcp:      []string{".cursor/mcp.json", ".mcp.json"},
	tools:    ".cursor/" + catalog.ToolsDir,
}

type parser struct {
	files    map[string][]byte
	opts     Options
	warnings []string
}

func (p *parser) warn(format string, args ...any) {
	p.warnings = append(p.warnings, fmt.Sprintf(format, args...))
}

func (p *parser) marketplace() (Plan, error) {
	var mk struct {
		Name     string `json:"name"`
		Metadata struct {
			PluginRoot string `json:"pluginRoot"`
		} `json:"metadata"`
		Plugins []struct {
			Name        string          `json:"name"`
			Source      json.RawMessage `json:"source"`
			Description string          `json:"description"`
			Version     string          `json:"version"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(p.files[".cursor-plugin/marketplace.json"], &mk); err != nil {
		return Plan{}, fmt.Errorf("marketplace.json: %w", err)
	}
	plan := Plan{Format: FormatMarketplace}
	for _, entry := range mk.Plugins {
		src := sourcePath(entry.Source)
		if src == "" {
			src = entry.Name
		}
		root := path.Clean(path.Join(mk.Metadata.PluginRoot, src))
		if root == "." {
			root = ""
		}
		layout := pluginLayout
		if !has(p.files, path.Join(root, pluginLayout.manifest)) && has(p.files, path.Join(root, "plugin.json")) {
			layout = agentPluginLayout
		}
		plug, err := p.plugin(root, layout)
		if err != nil {
			return Plan{}, fmt.Errorf("plugin %s: %w", entry.Name, err)
		}
		if plug.Name == "" {
			plug.Name = entry.Name
		}
		if plug.Description == "" {
			plug.Description = entry.Description
		}
		if plug.Version == "" {
			plug.Version = entry.Version
		}
		plan.Plugins = append(plan.Plugins, plug)
	}
	if len(plan.Plugins) == 0 {
		return Plan{}, errors.New("marketplace.json lists no plugins")
	}
	plan.Warnings = p.warnings
	return plan, nil
}

func sourcePath(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var obj struct {
		Path string `json:"path"`
	}
	_ = json.Unmarshal(raw, &obj)
	return obj.Path
}

// plugin parses one plugin rooted at root using the given layout.
func (p *parser) plugin(root string, l componentLayout) (PluginPlan, error) {
	plug := PluginPlan{Root: root}
	var man struct {
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
		Variables   *struct {
			Properties map[string]any `json:"properties"`
		} `json:"variables"`
	}
	if raw, ok := p.files[path.Join(root, l.manifest)]; ok {
		if err := json.Unmarshal(raw, &man); err != nil {
			return PluginPlan{}, fmt.Errorf("%s: %w", l.manifest, err)
		}
	}
	plug.Name, plug.Version, plug.Description = man.Name, man.Version, man.Description
	if man.Variables != nil {
		for k := range man.Variables.Properties {
			plug.Variables = append(plug.Variables, k)
		}
		sort.Strings(plug.Variables)
	}
	items, err := p.components(root, l)
	if err != nil {
		return PluginPlan{}, err
	}
	if plug.Name == "" {
		plug.Name = p.opts.PackageName
	}
	if it, ok := p.agentsMD(root, plug.Name); ok {
		items = append(items, it)
	}
	if len(items) == 0 {
		return PluginPlan{}, ErrNothingToImport
	}
	plug.Items = items
	return plug, nil
}

// agentsMD turns a root AGENTS.md into a prompt pinned with role
// `agents-md`, so the package round-trips the harness's root instructions.
func (p *parser) agentsMD(root, pkgName string) (Item, bool) {
	file := path.Join(root, catalog.AgentsMDFile)
	raw, ok := p.files[file]
	if !ok || strings.TrimSpace(string(raw)) == "" {
		return Item{}, false
	}
	_, body, _ := catalog.SplitFrontMatter(string(raw))
	name := firstNonEmpty(pkgName, p.opts.PackageName, "workspace") + "-agents-md"
	content := catalog.PromptContent{
		Body:        strings.TrimSpace(body) + "\n",
		Delivery:    catalog.DeliveryCommand,
		CatalogKind: catalog.KindPrompt,
	}
	it := p.item(file, catalog.KindPrompt, repository.TypePrompt, name,
		firstNonEmpty(headline(body), "Root AGENTS.md instructions"), mustEncode(content))
	it.Alias = ""
	it.PinRole = catalog.PinRoleAgentsMD
	return it, true
}

func (p *parser) workspace() (Plan, error) {
	items, err := p.components("", workspaceLayout)
	if err != nil {
		return Plan{}, err
	}
	plug := PluginPlan{Name: p.opts.PackageName}
	if raw, ok := p.files["harness.lock"]; ok {
		var lock struct {
			Package string `json:"package"`
			Version string `json:"version"`
		}
		if json.Unmarshal(raw, &lock) == nil && plug.Name == "" {
			plug.Name, plug.Version = lock.Package, lock.Version
		}
	}
	if it, ok := p.agentsMD("", plug.Name); ok {
		items = append(items, it)
	}
	items = append(items, p.openSpecChanges()...)
	if len(items) == 0 {
		return Plan{}, ErrNothingToImport
	}
	plug.Items = items
	if has(p.files, "CLAUDE.md") {
		p.warn("CLAUDE.md is not imported: rename it to AGENTS.md or model it as a rule with always_apply")
	}
	return Plan{Format: FormatWorkspace, Plugins: []PluginPlan{plug}, Warnings: p.warnings}, nil
}

// components walks the layout directories under root.
func (p *parser) components(root string, l componentLayout) ([]Item, error) {
	var items []Item
	seen := map[string]Item{}
	add := func(it Item) error {
		if prev, dup := seen[it.Artifact.Name]; dup {
			sameKind := prev.Kind == it.Kind
			if sameKind && it.Kind == catalog.KindPrompt && promptDelivery(prev) != promptDelivery(it) && promptDelivery(it) != "" {
				sameKind = false
			}
			if sameKind {
				return fmt.Errorf("%s and %s both import as %q", prev.SourcePath, it.SourcePath, it.Artifact.Name)
			}
			// A skill and its subagent legitimately share a name in a Cursor
			// plugin (`skills/x/SKILL.md` + `agents/x.md`). Artifact names are
			// unique per catalog, so the later kind gets `<prefix><kind>-<name>`
			// while the alias keeps the file name the harness saw.
			if it.Kind == catalog.KindTool {
				return fmt.Errorf("%s and %s both import as %q", prev.SourcePath, it.SourcePath, it.Artifact.Name)
			}
			base := strings.TrimPrefix(it.Artifact.Name, p.opts.Prefix)
			if it.Alias == "" {
				it.Alias = base
			}
			// Skill + agent is the common pair. A command with the same slug
			// is a third atom (also kind=prompt), so the kind-prefix is not
			// enough and the delivery (`agent` / `command`) is added.
			it.Artifact.Name = p.opts.Prefix + it.Kind + "-" + base
			if _, again := seen[it.Artifact.Name]; again {
				delivery, _ := it.Artifact.Content["delivery"].(string)
				if delivery == "" {
					return fmt.Errorf("%s: disambiguated name %q is already taken", it.SourcePath, it.Artifact.Name)
				}
				it.Artifact.Name = p.opts.Prefix + it.Kind + "-" + delivery + "-" + base
				if _, again := seen[it.Artifact.Name]; again {
					return fmt.Errorf("%s: disambiguated name %q is already taken", it.SourcePath, it.Artifact.Name)
				}
			}
		}
		seen[it.Artifact.Name] = it
		items = append(items, it)
		return nil
	}

	if l.rules != "" {
		for _, f := range p.filesUnder(path.Join(root, l.rules)) {
			if !isMarkdown(f) {
				continue
			}
			if err := add(p.rule(f)); err != nil {
				return nil, err
			}
		}
	}
	for _, dir := range l.skills {
		for _, skillDir := range p.skillDirs(path.Join(root, dir)) {
			it, err := p.skill(skillDir)
			if err != nil {
				return nil, err
			}
			if err := add(it); err != nil {
				return nil, err
			}
		}
	}
	for _, dir := range l.agents {
		for _, f := range p.filesUnder(path.Join(root, dir)) {
			if !isMarkdown(f) || strings.EqualFold(path.Base(f), "README.md") {
				continue
			}
			if err := add(p.prompt(f, catalog.DeliveryAgent)); err != nil {
				return nil, err
			}
		}
	}
	for _, dir := range l.commands {
		for _, f := range p.filesUnder(path.Join(root, dir)) {
			if !(isMarkdown(f) || strings.HasSuffix(f, ".txt")) || strings.EqualFold(path.Base(f), "README.md") {
				continue
			}
			if err := add(p.prompt(f, catalog.DeliveryCommand)); err != nil {
				return nil, err
			}
		}
	}
	for _, mcp := range l.mcp {
		f := path.Join(root, mcp)
		raw, ok := p.files[f]
		if !ok {
			continue
		}
		tools, err := p.tools(f, raw)
		if err != nil {
			return nil, err
		}
		for _, it := range tools {
			if err := add(it); err != nil {
				return nil, err
			}
		}
	}
	if l.tools != "" {
		for _, it := range p.scriptTools(path.Join(root, l.tools)) {
			if err := add(it); err != nil {
				return nil, err
			}
		}
	}
	if has(p.files, path.Join(root, "hooks/hooks.json")) {
		p.warn("%s: hooks are not a catalog kind and were skipped", path.Join(root, "hooks/hooks.json"))
	}
	return items, nil
}

func promptDelivery(it Item) string {
	delivery, _ := it.Artifact.Content["delivery"].(string)
	return delivery
}

func (p *parser) rule(file string) Item {
	fields, body, _ := catalog.SplitFrontMatter(string(p.files[file]))
	desc, _ := catalog.GetField(fields, "description")
	always, _ := catalog.GetField(fields, "alwaysApply")
	globsRaw, _ := catalog.GetField(fields, "globs")
	content := catalog.RuleContent{
		Body:        strings.TrimSpace(body) + "\n",
		AlwaysApply: always == "true",
		Globs:       splitList(globsRaw),
		CatalogKind: catalog.KindRule,
	}
	name := stem(file)
	encoded := mustEncode(content)
	if contract, _ := catalog.ContractFromFields(fields); contract != nil {
		encoded["contract"] = contract
	}
	return p.item(file, catalog.KindRule, repository.TypeRule, name, firstNonEmpty(desc, headline(body)), encoded)
}

func (p *parser) skill(dir string) (Item, error) {
	file := path.Join(dir, "SKILL.md")
	fields, body, _ := catalog.SplitFrontMatter(string(p.files[file]))
	name, _ := catalog.GetField(fields, "name")
	desc, _ := catalog.GetField(fields, "description")
	extra := map[string]string{}
	skillContract, plain := catalog.ContractFromFields(fields)
	for _, f := range plain {
		if f.Key != "name" && f.Key != "description" {
			extra[f.Key] = f.Value
		}
	}
	scripts := map[string]string{}
	prefix := dir + "/"
	for _, f := range p.filesUnder(dir) {
		if f == file {
			continue
		}
		if !utf8.Valid(p.files[f]) {
			p.warn("%s: binary companion file skipped", f)
			continue
		}
		scripts[strings.TrimPrefix(f, prefix)] = string(p.files[f])
	}
	content := catalog.SkillContent{
		Body:        strings.TrimSpace(body) + "\n",
		CatalogKind: catalog.KindSkill,
	}
	if len(extra) > 0 {
		content.FrontMatter = extra
	}
	if len(scripts) > 0 {
		content.Scripts = scripts
	}
	if name == "" {
		name = path.Base(dir)
	}
	encoded := mustEncode(content)
	if skillContract != nil {
		encoded["contract"] = skillContract
	}
	return p.item(file, catalog.KindSkill, repository.TypeSkill, name, firstNonEmpty(desc, headline(body)), encoded), nil
}

func (p *parser) prompt(file, delivery string) Item {
	fields, body, _ := catalog.SplitFrontMatter(string(p.files[file]))
	name, _ := catalog.GetField(fields, "name")
	desc, _ := catalog.GetField(fields, "description")
	extra := map[string]string{}
	for _, f := range fields {
		if f.Key != "name" && f.Key != "description" {
			extra[f.Key] = f.Value
		}
	}
	content := catalog.PromptContent{
		Body:        strings.TrimSpace(body) + "\n",
		Delivery:    delivery,
		CatalogKind: catalog.KindPrompt,
	}
	if delivery == catalog.DeliveryAgent {
		content.Role = firstNonEmpty(name, stem(file))
	}
	if v, ok := extra["variables"]; ok {
		content.Variables = splitList(v)
		delete(extra, "variables")
	}
	if len(extra) > 0 {
		content.FrontMatter = extra
	}
	if name == "" {
		name = stem(file)
	}
	return p.item(file, catalog.KindPrompt, repository.TypePrompt, name, firstNonEmpty(desc, headline(body)), mustEncode(content))
}

func (p *parser) tools(file string, raw []byte) ([]Item, error) {
	var cfg struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	names := make([]string, 0, len(cfg.MCPServers))
	for n := range cfg.MCPServers {
		names = append(names, n)
	}
	sort.Strings(names)
	items := make([]Item, 0, len(names))
	for _, n := range names {
		server := cfg.MCPServers[n]
		content := catalog.ToolContent{Backend: catalog.BackendMCP, MCPSource: n, CatalogKind: catalog.KindTool}
		// A bare `${VAR}` url is the exporter's placeholder for an unknown
		// transport; keep the server config only when it is concrete.
		if !isPlaceholderOnly(server) {
			content.MCPServer = server
		}
		desc := "MCP server " + n
		if d, ok := server["description"].(string); ok && d != "" {
			desc = d
		}
		items = append(items, p.item(file, catalog.KindTool, repository.TypeTool, n, desc, mustEncode(content)))
	}
	return items, nil
}

// scriptTools turns every executable under tools/ into a `script` tool.
// A tool declares itself in a comment header near the top of the file:
//
//	# tool: gitlab-mr-create
//	# usage: gitlab-mr-create --title <t> [--target main]
//	# env: GITLAB_URL GITLAB_TOKEN GITLAB_PROJECT [GITLAB_DEFAULT_BRANCH]
//
// (`//` comments work the same; `[NAME]` marks an optional variable.)
// Descriptions and defaults for the variables come from tools/env.example.
// Files without a header (`env.example`, `.env*`, README, helpers) are
// skipped with a warning so nothing silently disappears from the bundle.
func (p *parser) scriptTools(dir string) []Item {
	example := parseEnvExample(p.files[path.Join(dir, catalog.EnvExample)])
	var items []Item
	for _, f := range p.filesUnder(dir) {
		base := path.Base(f)
		if base == catalog.EnvExample || strings.EqualFold(base, "README.md") {
			continue
		}
		if strings.HasPrefix(base, ".env") {
			p.warn("%s: env files are never imported", f)
			continue
		}
		raw := p.files[f]
		if !utf8.Valid(raw) {
			p.warn("%s: binary file skipped", f)
			continue
		}
		h := parseToolHeader(string(raw))
		if h.name == "" {
			p.warn("%s: no `tool:` header, skipped", f)
			continue
		}
		if path.Dir(f) != strings.TrimSuffix(dir, "/") {
			p.warn("%s: tools must sit directly in %s/, skipped", f, dir)
			continue
		}
		content := catalog.ToolContent{
			Backend:     catalog.BackendScript,
			ScriptFile:  base,
			Script:      strings.TrimRight(string(raw), "\n") + "\n",
			Usage:       h.usage,
			CatalogKind: catalog.KindTool,
		}
		for _, e := range h.env {
			ex := example[e.Name]
			e.Description, e.Default = ex.Description, ex.Default
			content.Env = append(content.Env, e)
		}
		desc := firstNonEmpty(h.description, h.usage, "Script tool "+h.name)
		items = append(items, p.item(f, catalog.KindTool, repository.TypeTool, h.name, desc, mustEncode(content)))
	}
	return items
}

type toolHeader struct {
	name, usage, description string
	env                      []catalog.ToolEnv
}

var toolHeaderKeyRe = regexp.MustCompile(`^(?:#|//)\s*(tool|usage|env|description):\s*(.*)$`)

func parseToolHeader(src string) toolHeader {
	var h toolHeader
	for i, line := range strings.SplitN(src, "\n", 41) {
		if i == 40 {
			break
		}
		m := toolHeaderKeyRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		val := strings.TrimSpace(m[2])
		switch m[1] {
		case "tool":
			h.name = val
		case "usage":
			h.usage = val
		case "description":
			h.description = val
		case "env":
			for _, tok := range strings.FieldsFunc(val, func(r rune) bool { return r == ' ' || r == ',' }) {
				optional := strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]")
				name := strings.Trim(tok, "[]")
				if name == "" {
					continue
				}
				h.env = append(h.env, catalog.ToolEnv{Name: name, Required: !optional})
			}
		}
	}
	return h
}

// parseEnvExample reads `KEY=default` lines with the `# description` comments
// above them. The exporter's own `# required; used by:` line is skipped.
func parseEnvExample(raw []byte) map[string]catalog.ToolEnv {
	out := map[string]catalog.ToolEnv{}
	if len(raw) == 0 {
		return out
	}
	var comments []string
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
			comments = nil
		case strings.HasPrefix(line, "#"):
			c := strings.TrimSpace(strings.TrimPrefix(line, "#"))
			if !strings.HasPrefix(c, "required;") && !strings.HasPrefix(c, "optional;") && !strings.HasPrefix(c, "Copy to ") {
				comments = append(comments, c)
			}
		default:
			k, v, ok := strings.Cut(line, "=")
			if ok {
				out[strings.TrimSpace(k)] = catalog.ToolEnv{Name: strings.TrimSpace(k), Default: strings.Trim(strings.TrimSpace(v), `"'`), Description: strings.Join(comments, " ")}
			}
			comments = nil
		}
	}
	return out
}

func isPlaceholderOnly(server map[string]any) bool {
	if len(server) != 1 {
		return false
	}
	u, ok := server["url"].(string)
	return ok && strings.HasPrefix(u, "${") && strings.HasSuffix(u, "}")
}

func (p *parser) item(file, kind string, typ repository.Type, name, desc string, content map[string]any) Item {
	refs := append([]string{"kind." + kind}, p.opts.OntologyRefs...)
	art := repository.Artifact{
		Name:         p.opts.Prefix + catalog.Slug(name),
		Type:         typ,
		Status:       repository.StatusDraft,
		RiskLevel:    repository.RiskLow,
		Description:  truncate(strings.TrimSpace(desc), 400),
		OntologyRefs: refs,
		Content:      content,
	}
	art.Provenance.CreatedBy = firstNonEmpty(p.opts.Actor, "import")
	if kind != catalog.KindOpenSpecChange && kind != catalog.KindOpenSpecDocument {
		inferContract(&art)
	}
	it := Item{Artifact: art, Kind: kind, SourcePath: file}
	// A prefix changes the artifact name; the alias keeps the file name the
	// harness saw so export reproduces the archive byte for byte.
	if p.opts.Prefix != "" && kind != catalog.KindTool {
		it.Alias = catalog.Slug(name)
	}
	return it
}

// inferContract pre-fills content.contract with what the content implies
// (env placeholders, script env, MCP servers) and marks those entries as
// inferred so an operator confirms them. Declared front matter is kept.
func inferContract(a *repository.Artifact) {
	requires, provides := catalog.InferContract(*a)
	if len(requires) == 0 && len(provides) == 0 {
		return
	}
	contract, _ := a.Content["contract"].(map[string]any)
	if contract == nil {
		contract = map[string]any{}
	}
	inferred, _ := contract["inferred"].([]any)
	merge := func(key string, vals []string) {
		list, _ := contract[key].([]any)
		for _, v := range vals {
			seen := false
			for _, x := range list {
				if x == v {
					seen = true
				}
			}
			if seen {
				continue
			}
			list = append(list, v)
			inferred = append(inferred, v)
		}
		if len(list) > 0 {
			contract[key] = list
		}
	}
	merge("requires", requires)
	merge("provides", provides)
	if len(inferred) > 0 {
		contract["inferred"] = inferred
	}
	a.Content["contract"] = contract
}

// --- file helpers ---

func has(files map[string][]byte, p string) bool {
	_, ok := files[p]
	return ok
}

func (p *parser) filesUnder(dir string) []string {
	prefix := strings.TrimSuffix(dir, "/") + "/"
	var out []string
	for f := range p.files {
		if strings.HasPrefix(f, prefix) {
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

// skillDirs lists direct children of dir that contain SKILL.md.
func (p *parser) skillDirs(dir string) []string {
	prefix := strings.TrimSuffix(dir, "/") + "/"
	seen := map[string]bool{}
	var out []string
	for f := range p.files {
		if !strings.HasPrefix(f, prefix) || path.Base(f) != "SKILL.md" {
			continue
		}
		d := path.Dir(f)
		if path.Dir(d) != strings.TrimSuffix(dir, "/") || seen[d] {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}

// stripCommonRoot removes a single shared top-level directory (as produced
// by GitHub archives) unless it is itself a component directory.
func stripCommonRoot(files map[string][]byte) map[string][]byte {
	root := ""
	for f := range files {
		top, _, ok := strings.Cut(f, "/")
		if !ok {
			return files
		}
		if root == "" {
			root = top
		} else if root != top {
			return files
		}
	}
	if root == "" || root == ".cursor" || root == ".cursor-plugin" || root == ".claude" || root == ".agents" ||
		root == "rules" || root == "skills" || root == "agents" || root == "commands" {
		return files
	}
	out := make(map[string][]byte, len(files))
	for f, raw := range files {
		out[strings.TrimPrefix(f, root+"/")] = raw
	}
	return out
}

func isMarkdown(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".mdc", ".markdown":
		return true
	}
	return false
}

func stem(file string) string {
	base := path.Base(file)
	return strings.TrimSuffix(base, path.Ext(base))
}

func splitList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// headline returns the first heading or the first non-empty line of body.
func headline(body string) string {
	for _, line := range strings.Split(body, "\n") {
		l := strings.TrimSpace(strings.TrimLeft(line, "# "))
		if l != "" {
			return l
		}
	}
	return ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func mustEncode(v any) map[string]any {
	m, err := catalog.Encode(v)
	if err != nil {
		return map[string]any{}
	}
	return m
}
