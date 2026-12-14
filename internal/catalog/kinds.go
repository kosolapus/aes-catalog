// Package catalog models the slim catalog content shapes (rule, skill,
// prompt, tool), their collections (package, openspec_change) and the
// resolution of a package into a flat snapshot of approved atoms.
//
// Artifact rows keep their content in an untyped JSONB map; the shapes here
// are the typed view of that map, discriminated by the `catalog_kind` field.
package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Catalog kinds stored in artifact content under `catalog_kind`.
const (
	KindRule             = "rule"
	KindSkill            = "skill"
	KindPrompt           = "prompt"
	KindTool             = "tool"
	KindPackage          = "package"
	KindOpenSpecChange   = "openspec_change"
	KindOpenSpecDocument = "openspec_document"
)

// OpenSpec document roles (OpenSpec artifact set per change).
const (
	RoleProposal = "proposal"
	RoleDesign   = "design"
	RoleTasks    = "tasks"
	RoleSpec     = "spec"
)

// Tool backends. Only `mcp` tools are exported into an MCP client config.
const (
	BackendMCP    = "mcp"
	BackendScript = "script"
	BackendDSL    = "dsl"
)

// RuleContent is an always-on or glob-scoped instruction document.
type RuleContent struct {
	Body        string   `json:"body"`
	AlwaysApply bool     `json:"always_apply"`
	Globs       []string `json:"globs,omitempty"`
	CatalogKind string   `json:"catalog_kind"`
}

// SkillContent is a procedural document plus optional companion scripts
// keyed by path relative to the skill directory.
type SkillContent struct {
	FrontMatter map[string]string `json:"front_matter,omitempty"`
	Body        string            `json:"body"`
	Scripts     map[string]string `json:"scripts,omitempty"`
	CatalogKind string            `json:"catalog_kind"`
}

// Prompt deliveries: how a prompt lands in a harness. Agents become
// Task-callable subagents (`agents/*.md`); everything else is a command.
const (
	DeliveryAgent   = "agent"
	DeliveryCommand = "command"
)

// PromptContent is a reusable prompt template. FrontMatter carries extra
// harness fields (model, readonly, is_background for agents).
type PromptContent struct {
	FrontMatter map[string]string `json:"front_matter,omitempty"`
	Body        string            `json:"body"`
	Variables   []string          `json:"variables,omitempty"`
	Role        string            `json:"role,omitempty"`
	Delivery    string            `json:"delivery,omitempty"`
	CatalogKind string            `json:"catalog_kind"`
}

// IsAgent reports whether the prompt is delivered as a subagent.
func (p PromptContent) IsAgent() bool { return p.Delivery == DeliveryAgent }

// ToolContent describes how a tool is invoked. MCPServer, when set, is the
// verbatim client config for MCPSource; without it the export emits an
// environment placeholder rather than inventing a transport.
//
// A `script` tool is a standalone executable shipped as `tools/<ScriptFile>`
// in a bundle. It reads its configuration from `tools/.env` (never committed);
// Env lists the variables it needs so the exporter can write `tools/env.example`.
type ToolContent struct {
	Backend     string         `json:"backend"`
	MCPSource   string         `json:"mcp_source,omitempty"`
	MCPTool     string         `json:"mcp_tool,omitempty"`
	MCPServer   map[string]any `json:"mcp_server,omitempty"`
	InputSchema map[string]any `json:"input_schema,omitempty"`
	ScriptFile  string         `json:"script_file,omitempty"`
	Script      string         `json:"script,omitempty"`
	Usage       string         `json:"usage,omitempty"`
	Env         []ToolEnv      `json:"env,omitempty"`
	CatalogKind string         `json:"catalog_kind"`
}

// ToolEnv is one variable a script tool reads from `tools/.env`.
type ToolEnv struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// ToolsDir is the bundle directory for script tools; EnvExample documents
// their variables and EnvFile is the operator's untracked copy.
const (
	ToolsDir   = "tools"
	EnvExample = "env.example"
	EnvFile    = ".env"
)

// IsScript reports whether the tool ships as an executable file.
func (t ToolContent) IsScript() bool { return t.Backend == BackendScript && t.ScriptFile != "" }

// PackagePin references one catalog member by kind and identity:
// `kind:id` follows the latest published revision, `kind:id@<hash>` freezes
// a revision (hash prefix of at least 7 hex characters). kind is a catalog
// kind or `openspec_change`.
type PackagePin struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	// Revision freezes the pin to one content-addressed revision.
	Revision string `json:"revision,omitempty"`
	// Version is the retired per-atom semver. It is kept so stored package
	// content still decodes, and is ignored by resolve.
	Version string `json:"version,omitempty"`
	// Alias is the file name the atom takes inside this package's bundle
	// (`skills/<alias>/SKILL.md`, `agents/<alias>.md`, ...). Empty means the
	// artifact's own slug. Lets one catalog atom ship under a package-local
	// name and keeps imported names stable when a prefix was applied.
	Alias string `json:"alias,omitempty"`
	// Role marks a special delivery for the pin. `agents-md` renders a
	// prompt as the bundle's root `AGENTS.md` (agents.md standard) instead
	// of an agent/command file; at most one pin per package may carry it.
	Role string `json:"role,omitempty"`
}

// PinRoleAgentsMD is the pin role that renders a prompt as `AGENTS.md`.
const PinRoleAgentsMD = "agents-md"

// AgentsMDFile is the root instructions file read by Cursor and other
// harnesses (https://agents.md).
const AgentsMDFile = "AGENTS.md"

// ExportName is the slug used for the pin's files in a bundle.
func (p PackagePin) ExportName(artifactName string) string {
	if p.Alias != "" {
		return p.Alias
	}
	return Slug(artifactName)
}

// PackageInclude pulls every atom of another package's release into this
// one. Version is a semver range (`^1.2`, `~1.2.3`, `1.x`, `1.2.3`) or
// `latest`; it is resolved against published releases.
type PackageInclude struct {
	Package string `json:"package"`
	Version string `json:"version,omitempty"`
}

// PackageContent is an ordered set of pins delivered as one unit, plus the
// packages it includes.
type PackageContent struct {
	Pins        []PackagePin     `json:"pins"`
	Includes    []PackageInclude `json:"includes,omitempty"`
	Changelog   string           `json:"changelog,omitempty"`
	CatalogKind string           `json:"catalog_kind"`
}

// AgentsMD returns the pin rendered as AGENTS.md, if any.
func (c PackageContent) AgentsMD() (PackagePin, bool) {
	for _, pin := range c.Pins {
		if pin.Role == PinRoleAgentsMD {
			return pin, true
		}
	}
	return PackagePin{}, false
}

// OpenSpecArtifactRef points at one document of an OpenSpec change set.
// Role is proposal, design, tasks or spec.
type OpenSpecArtifactRef struct {
	Role       string `json:"role"`
	ArtifactID string `json:"artifact_id"`
	Version    string `json:"version,omitempty"`
}

// OpenSpecChangeContent is a change folder modelled as an artifact set
// rather than a single blob (see openspec-artifacts delta spec).
type OpenSpecChangeContent struct {
	ChangeID    string                `json:"change_id"`
	Meta        map[string]string     `json:"meta,omitempty"`
	Artifacts   []OpenSpecArtifactRef `json:"artifacts"`
	CatalogKind string                `json:"catalog_kind"`
}

// OpenSpecDocumentContent is one markdown document of a change set.
// Capability names the delta spec folder when Role is `spec`.
type OpenSpecDocumentContent struct {
	Role        string `json:"role"`
	ChangeID    string `json:"change_id,omitempty"`
	Capability  string `json:"capability,omitempty"`
	Body        string `json:"body"`
	CatalogKind string `json:"catalog_kind"`
}

// ParsePin reads a `kind:id@version` reference.
func ParsePin(ref string) (PackagePin, error) {
	kind, rest, ok := strings.Cut(strings.TrimSpace(ref), ":")
	if !ok || kind == "" || rest == "" {
		return PackagePin{}, fmt.Errorf("invalid pin %q: want kind:id@version", ref)
	}
	id, at, _ := strings.Cut(rest, "@")
	if id == "" {
		return PackagePin{}, fmt.Errorf("invalid pin %q: empty id", ref)
	}
	pin := PackagePin{Kind: kind, ID: id}
	switch {
	case at == "" || at == "latest" || at == "*":
	case IsRevision(at):
		pin.Revision = strings.ToLower(at)
	default:
		pin.Version = at
	}
	return pin, nil
}

var revisionRe = regexp.MustCompile(`^[0-9a-fA-F]{7,64}$`)

// IsRevision reports whether s looks like a revision hash or prefix.
func IsRevision(s string) bool { return revisionRe.MatchString(s) }

// String renders the pin as `kind:id` or `kind:id@<revision>`.
func (p PackagePin) String() string {
	if p.Revision != "" {
		return p.Kind + ":" + p.ID + "@" + ShortHash(p.Revision)
	}
	return p.Kind + ":" + p.ID
}

// ShortHash shortens a revision hash for display.
func ShortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// UnmarshalJSON accepts either an object or the `kind:id@version` shorthand,
// so hand-written package content stays terse.
func (p *PackagePin) UnmarshalJSON(data []byte) error {
	var ref string
	if err := json.Unmarshal(data, &ref); err == nil {
		pin, err := ParsePin(ref)
		if err != nil {
			return err
		}
		*p = pin
		return nil
	}
	type pinFields PackagePin
	var fields pinFields
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("decode pin: %w", err)
	}
	*p = PackagePin(fields)
	return nil
}

// Decode reads a typed content shape out of an artifact content map.
func Decode[T any](content map[string]any) (T, error) {
	var out T
	raw, err := json.Marshal(content)
	if err != nil {
		return out, fmt.Errorf("encode content: %w", err)
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("decode content as %T: %w", out, err)
	}
	return out, nil
}

// Encode converts a typed content shape into an artifact content map.
func Encode(v any) (map[string]any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode content: %w", err)
	}
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode content map: %w", err)
	}
	return out, nil
}

// Parse helpers — typed views of artifact.Content. Each one defaults the
// catalog_kind discriminator so content written before the kind existed
// still reads back as its shape.

// ParseRuleContent reads rule content from an artifact content map.
func ParseRuleContent(m map[string]any) (RuleContent, error) {
	out, err := Decode[RuleContent](m)
	if err != nil {
		return RuleContent{}, err
	}
	if out.CatalogKind == "" {
		out.CatalogKind = KindRule
	}
	return out, nil
}

// ParseSkillContent reads skill content from an artifact content map.
func ParseSkillContent(m map[string]any) (SkillContent, error) {
	out, err := Decode[SkillContent](m)
	if err != nil {
		return SkillContent{}, err
	}
	if out.CatalogKind == "" {
		out.CatalogKind = KindSkill
	}
	return out, nil
}

// ParsePromptContent reads prompt content from an artifact content map.
func ParsePromptContent(m map[string]any) (PromptContent, error) {
	out, err := Decode[PromptContent](m)
	if err != nil {
		return PromptContent{}, err
	}
	if out.CatalogKind == "" {
		out.CatalogKind = KindPrompt
	}
	return out, nil
}

// ParseToolContent reads tool content from an artifact content map.
func ParseToolContent(m map[string]any) (ToolContent, error) {
	out, err := Decode[ToolContent](m)
	if err != nil {
		return ToolContent{}, err
	}
	if out.CatalogKind == "" {
		out.CatalogKind = KindTool
	}
	if out.ScriptFile != "" {
		if out.Backend != BackendScript {
			return ToolContent{}, fmt.Errorf("script_file is only valid for backend %q, got %q", BackendScript, out.Backend)
		}
		if strings.ContainsAny(out.ScriptFile, "/\\") || out.ScriptFile == "." || out.ScriptFile == ".." ||
			out.ScriptFile == EnvExample || strings.HasPrefix(out.ScriptFile, ".env") {
			return ToolContent{}, fmt.Errorf("script_file %q must be a plain file name inside %s/", out.ScriptFile, ToolsDir)
		}
		if strings.TrimSpace(out.Script) == "" {
			return ToolContent{}, errors.New("script tool has an empty script body")
		}
	}
	seen := map[string]bool{}
	for _, e := range out.Env {
		if !envNameRe.MatchString(e.Name) {
			return ToolContent{}, fmt.Errorf("env %q: name must match %s", e.Name, envNameRe)
		}
		if seen[e.Name] {
			return ToolContent{}, fmt.Errorf("env %q listed twice", e.Name)
		}
		seen[e.Name] = true
	}
	return out, nil
}

var envNameRe = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

// ParsePackageContent reads and validates the pins of a package artifact.
func ParsePackageContent(m map[string]any) (PackageContent, error) {
	if m == nil {
		return PackageContent{}, errors.New("package content is nil")
	}
	out, err := Decode[PackageContent](m)
	if err != nil {
		return PackageContent{}, err
	}
	agentsMD := 0
	for i, pin := range out.Pins {
		if pin.Kind == "" || pin.ID == "" {
			return PackageContent{}, fmt.Errorf("pin %d: kind and id are required", i)
		}
		if pin.Alias != "" && !ValidPluginName(pin.Alias) {
			return PackageContent{}, fmt.Errorf("pin %s: alias %q must match %s", pin, pin.Alias, pluginNameRe)
		}
		switch pin.Role {
		case "":
		case PinRoleAgentsMD:
			if pin.Kind != KindPrompt {
				return PackageContent{}, fmt.Errorf("pin %s: role %s requires a prompt, got %s", pin, PinRoleAgentsMD, pin.Kind)
			}
			agentsMD++
		default:
			return PackageContent{}, fmt.Errorf("pin %s: unknown role %q", pin, pin.Role)
		}
	}
	if agentsMD > 1 {
		return PackageContent{}, fmt.Errorf("package declares %d %s pins; at most one is allowed", agentsMD, PinRoleAgentsMD)
	}
	for i, pin := range out.Pins {
		if pin.Revision != "" && !IsRevision(pin.Revision) {
			return PackageContent{}, fmt.Errorf("pin %d: revision %q must be a hex hash prefix (7+ chars)", i, pin.Revision)
		}
	}
	seenInclude := map[string]bool{}
	for i, inc := range out.Includes {
		if strings.TrimSpace(inc.Package) == "" {
			return PackageContent{}, fmt.Errorf("include %d: package is required", i)
		}
		if seenInclude[inc.Package] {
			return PackageContent{}, fmt.Errorf("include %s listed twice", inc.Package)
		}
		seenInclude[inc.Package] = true
		if _, err := ParseRange(inc.Version); err != nil {
			return PackageContent{}, fmt.Errorf("include %s: %w", inc.Package, err)
		}
	}
	if out.CatalogKind == "" {
		out.CatalogKind = KindPackage
	}
	return out, nil
}

// ParseOpenSpecChangeContent reads an OpenSpec change set from a content map.
func ParseOpenSpecChangeContent(m map[string]any) (OpenSpecChangeContent, error) {
	if m == nil {
		return OpenSpecChangeContent{}, errors.New("openspec_change content is nil")
	}
	out, err := Decode[OpenSpecChangeContent](m)
	if err != nil {
		return OpenSpecChangeContent{}, err
	}
	if out.CatalogKind == "" {
		out.CatalogKind = KindOpenSpecChange
	}
	return out, nil
}
