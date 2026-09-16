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

// PromptContent is a reusable prompt template.
type PromptContent struct {
	Body        string   `json:"body"`
	Variables   []string `json:"variables,omitempty"`
	Role        string   `json:"role,omitempty"`
	CatalogKind string   `json:"catalog_kind"`
}

// ToolContent describes how a tool is invoked. MCPServer, when set, is the
// verbatim client config for MCPSource; without it the export emits an
// environment placeholder rather than inventing a transport.
type ToolContent struct {
	Backend     string         `json:"backend"`
	MCPSource   string         `json:"mcp_source,omitempty"`
	MCPTool     string         `json:"mcp_tool,omitempty"`
	MCPServer   map[string]any `json:"mcp_server,omitempty"`
	InputSchema map[string]any `json:"input_schema,omitempty"`
	CatalogKind string         `json:"catalog_kind"`
}

// PackagePin references one catalog member by kind, identity and version:
// `kind:id@version`, where kind is a catalog kind or `openspec_change`.
// An empty or `latest` version matches whatever version is current.
type PackagePin struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Version string `json:"version,omitempty"`
}

// PackageContent is an ordered set of pins delivered as one unit.
type PackageContent struct {
	Pins        []PackagePin `json:"pins"`
	Changelog   string       `json:"changelog,omitempty"`
	CatalogKind string       `json:"catalog_kind"`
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
	id, version, _ := strings.Cut(rest, "@")
	if id == "" {
		return PackagePin{}, fmt.Errorf("invalid pin %q: empty id", ref)
	}
	return PackagePin{Kind: kind, ID: id, Version: version}, nil
}

// String renders the pin as `kind:id@version`.
func (p PackagePin) String() string {
	if p.Version == "" {
		return p.Kind + ":" + p.ID
	}
	return p.Kind + ":" + p.ID + "@" + p.Version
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

// MatchesVersion reports whether an artifact version satisfies the pin.
// Empty, `latest` and `*` pins accept any version.
func (p PackagePin) MatchesVersion(version string) bool {
	switch p.Version {
	case "", "latest", "*":
		return true
	default:
		return p.Version == version
	}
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
	return out, nil
}

// ParsePackageContent reads and validates the pins of a package artifact.
func ParsePackageContent(m map[string]any) (PackageContent, error) {
	if m == nil {
		return PackageContent{}, errors.New("package content is nil")
	}
	out, err := Decode[PackageContent](m)
	if err != nil {
		return PackageContent{}, err
	}
	for i, pin := range out.Pins {
		if pin.Kind == "" || pin.ID == "" {
			return PackageContent{}, fmt.Errorf("pin %d: kind and id are required", i)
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
