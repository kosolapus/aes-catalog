package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// PinInput describes one pin to add or change.
type PinInput struct {
	Kind    string `json:"kind,omitempty" jsonschema:"rule | skill | prompt | tool | openspec_change; inferred from the artifact when omitted"`
	ID      string `json:"id" jsonschema:"artifact name (preferred) or id"`
	Version string `json:"version,omitempty" jsonschema:"pinned version; empty = current"`
	Alias   string `json:"alias,omitempty" jsonschema:"file name inside the bundle (skills/<alias>/SKILL.md, agents/<alias>.md); lowercase, digits, '-', '.'"`
	Role    string `json:"role,omitempty" jsonschema:"agents-md to render a prompt as the bundle's AGENTS.md (one per package)"`
}

// PackageEditInput adds pins.
type PackageEditInput struct {
	Package string     `json:"package" jsonschema:"package id or name"`
	Pins    []PinInput `json:"pins" jsonschema:"pins to add; existing pins with the same id are replaced"`
	Reason  string     `json:"reason,omitempty" jsonschema:"appended to the package changelog"`
	Actor   string     `json:"actor,omitempty"`
}

// PackageUpdatePinInput changes one pin in place.
type PackageUpdatePinInput struct {
	Package string  `json:"package"`
	ID      string  `json:"id" jsonschema:"pin id as stored (artifact name or id)"`
	Version *string `json:"version,omitempty"`
	Alias   *string `json:"alias,omitempty" jsonschema:"empty string clears the alias"`
	Role    *string `json:"role,omitempty" jsonschema:"agents-md or empty string to clear"`
	Reason  string  `json:"reason,omitempty"`
	Actor   string  `json:"actor,omitempty"`
}

// PackageRemoveInput drops pins.
type PackageRemoveInput struct {
	Package string   `json:"package"`
	IDs     []string `json:"ids" jsonschema:"pin ids (artifact names or ids) to remove"`
	Reason  string   `json:"reason,omitempty"`
	Actor   string   `json:"actor,omitempty"`
}

// PackageOutput is the package after an edit.
type PackageOutput struct {
	Package AtomCard `json:"package"`
	Pins    []string `json:"pins"`
	Changed bool     `json:"changed"`
	Note    string   `json:"note"`
}

// ArtifactCreateInput creates a draft atom or package.
type ArtifactCreateInput struct {
	Name        string            `json:"name" jsonschema:"lowercase slug; becomes the file name unless aliased"`
	Kind        string            `json:"kind" jsonschema:"rule | skill | prompt | tool | package"`
	Description string            `json:"description" jsonschema:"required by Cursor for rules, skills, agents and commands"`
	Body        string            `json:"body,omitempty" jsonschema:"markdown body for rule/skill/prompt (front matter allowed, it is merged)"`
	Delivery    string            `json:"delivery,omitempty" jsonschema:"prompts only: agent | command (default command)"`
	FrontMatter map[string]string `json:"front_matter,omitempty" jsonschema:"extra harness fields (model, readonly, disable-model-invocation…)"`
	AlwaysApply bool              `json:"always_apply,omitempty" jsonschema:"rules only"`
	Globs       []string          `json:"globs,omitempty" jsonschema:"rules only"`
	MCPSource   string            `json:"mcp_source,omitempty" jsonschema:"tools only: server key in mcp.json"`
	MCPTool     string            `json:"mcp_tool,omitempty" jsonschema:"tools only"`
	MCPServer   map[string]any    `json:"mcp_server,omitempty" jsonschema:"tools only: verbatim client config (url or command/args)"`
	Tags        []string          `json:"tags,omitempty" jsonschema:"ontology refs, e.g. domain.frontend, role.frontend-dev"`
	Actor       string            `json:"actor,omitempty"`
}

// ArtifactUpdateInput edits an existing atom; every field is optional.
type ArtifactUpdateInput struct {
	Ref         string            `json:"ref" jsonschema:"artifact id or name"`
	Description *string           `json:"description,omitempty"`
	Body        *string           `json:"body,omitempty" jsonschema:"replaces the markdown body"`
	FrontMatter map[string]string `json:"front_matter,omitempty" jsonschema:"merged into existing front matter; empty value deletes the key"`
	Delivery    *string           `json:"delivery,omitempty" jsonschema:"prompts: agent | command"`
	Tags        []string          `json:"tags,omitempty" jsonschema:"replaces ontology refs when given"`
	Bump        string            `json:"bump,omitempty" jsonschema:"patch | minor | major (default minor)"`
	IfMatch     string            `json:"if_match,omitempty" jsonschema:"content_hash you read; refuses to overwrite a newer version"`
	Actor       string            `json:"actor,omitempty"`
}

// ArtifactOutput is the saved artifact.
type ArtifactOutput struct {
	AtomCard
	ContentHash string `json:"content_hash"`
	Note        string `json:"note"`
}

const draftNote = "Saved as a draft version. An operator approves it in Admin before it exports."

func (s *Server) registerPackageTools(srv *mcp.Server) {
	f := false
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "package_add_pins",
		Description: "Add atoms to a package (or replace pins with the same id). Supports alias (bundle file name) and role agents-md. " + draftNote,
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f, IdempotentHint: true},
	}, s.addPins)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "package_update_pin",
		Description: "Change one pin's version, alias or role. " + draftNote,
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f, IdempotentHint: true},
	}, s.updatePin)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "package_remove_pins",
		Description: "Remove atoms from a package. The atoms themselves are kept in the catalog. " + draftNote,
		Annotations: &mcp.ToolAnnotations{IdempotentHint: true},
	}, s.removePins)
}

func (s *Server) registerArtifactTools(srv *mcp.Server) {
	f := false
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "artifact_create",
		Description: "Create a new draft rule, skill, prompt (agent/command), MCP tool or empty package. " + draftNote,
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f},
	}, s.create)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "artifact_update",
		Description: "Edit an atom's body, description, front matter, delivery or tags. Bumps the version and returns it to draft. " + draftNote,
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f},
	}, s.update)
}

// --- package tools ---

func (s *Server) addPins(ctx context.Context, req *mcp.CallToolRequest, in PackageEditInput) (*mcp.CallToolResult, PackageOutput, error) {
	if len(in.Pins) == 0 {
		return nil, PackageOutput{}, errors.New("pins is required")
	}
	pkg, content, err := s.resolvePackage(ctx, in.Package)
	if err != nil {
		return nil, PackageOutput{}, err
	}
	for _, p := range in.Pins {
		pin, err := s.buildPin(ctx, p)
		if err != nil {
			return nil, PackageOutput{}, err
		}
		content.Pins = upsertPin(content.Pins, pin)
	}
	return s.savePackage(ctx, req, pkg, content, in.Reason, in.Actor, fmt.Sprintf("added %d pin(s)", len(in.Pins)))
}

func (s *Server) updatePin(ctx context.Context, req *mcp.CallToolRequest, in PackageUpdatePinInput) (*mcp.CallToolResult, PackageOutput, error) {
	pkg, content, err := s.resolvePackage(ctx, in.Package)
	if err != nil {
		return nil, PackageOutput{}, err
	}
	idx, err := s.findPin(ctx, content.Pins, in.ID)
	if err != nil {
		return nil, PackageOutput{}, err
	}
	pin := content.Pins[idx]
	if in.Version != nil {
		pin.Version = strings.TrimSpace(*in.Version)
	}
	if in.Alias != nil {
		pin.Alias = strings.TrimSpace(*in.Alias)
	}
	if in.Role != nil {
		pin.Role = strings.TrimSpace(*in.Role)
	}
	content.Pins[idx] = pin
	return s.savePackage(ctx, req, pkg, content, in.Reason, in.Actor, "updated pin "+pin.ID)
}

func (s *Server) removePins(ctx context.Context, req *mcp.CallToolRequest, in PackageRemoveInput) (*mcp.CallToolResult, PackageOutput, error) {
	if len(in.IDs) == 0 {
		return nil, PackageOutput{}, errors.New("ids is required")
	}
	pkg, content, err := s.resolvePackage(ctx, in.Package)
	if err != nil {
		return nil, PackageOutput{}, err
	}
	removed := 0
	for _, id := range in.IDs {
		idx, err := s.findPin(ctx, content.Pins, id)
		if err != nil {
			continue // already absent: idempotent
		}
		content.Pins = append(content.Pins[:idx], content.Pins[idx+1:]...)
		removed++
	}
	if removed == 0 {
		return nil, PackageOutput{Package: card(pkg), Pins: pinStrings(content.Pins), Note: "none of the ids were pinned; nothing changed"}, nil
	}
	return s.savePackage(ctx, req, pkg, content, in.Reason, in.Actor, fmt.Sprintf("removed %d pin(s)", removed))
}

// buildPin validates a pin against the catalog and fills the kind.
func (s *Server) buildPin(ctx context.Context, p PinInput) (catalog.PackagePin, error) {
	art, err := s.resolve(ctx, p.ID)
	if err != nil {
		return catalog.PackagePin{}, err
	}
	if art.Type == repository.TypePackage {
		return catalog.PackagePin{}, fmt.Errorf("%s is a package; nested packages are not supported", art.Name)
	}
	kind := strings.TrimSpace(p.Kind)
	if kind == "" {
		kind = kindOf(art)
	}
	if k := kindOf(art); k != kind {
		return catalog.PackagePin{}, fmt.Errorf("%s is a %s, not a %s", art.Name, k, kind)
	}
	return catalog.PackagePin{
		Kind:    kind,
		ID:      art.Name,
		Version: strings.TrimSpace(p.Version),
		Alias:   strings.TrimSpace(p.Alias),
		Role:    strings.TrimSpace(p.Role),
	}, nil
}

// findPin matches a pin by stored id, or by the artifact's other identifier.
func (s *Server) findPin(ctx context.Context, pins []catalog.PackagePin, ref string) (int, error) {
	ref = strings.TrimSpace(ref)
	for i, p := range pins {
		if p.ID == ref {
			return i, nil
		}
	}
	if art, err := s.resolve(ctx, ref); err == nil {
		for i, p := range pins {
			if p.ID == art.Name || p.ID == art.ID {
				return i, nil
			}
		}
	}
	return -1, fmt.Errorf("pin %q is not in the package", ref)
}

func upsertPin(pins []catalog.PackagePin, pin catalog.PackagePin) []catalog.PackagePin {
	for i, p := range pins {
		if p.ID == pin.ID {
			pins[i] = pin
			return pins
		}
	}
	return append(pins, pin)
}

func pinStrings(pins []catalog.PackagePin) []string {
	out := make([]string, 0, len(pins))
	for _, p := range pins {
		out = append(out, p.String())
	}
	return out
}

func (s *Server) savePackage(ctx context.Context, req *mcp.CallToolRequest, pkg repository.Artifact, content catalog.PackageContent, reason, actorOverride, summary string) (*mcp.CallToolResult, PackageOutput, error) {
	// Re-validate (alias grammar, single agents-md, role/kind pairing).
	encoded, err := catalog.Encode(content)
	if err != nil {
		return nil, PackageOutput{}, err
	}
	if _, err := catalog.ParsePackageContent(encoded); err != nil {
		return nil, PackageOutput{}, err
	}
	who := actor(req, actorOverride)
	line := summary
	if reason = strings.TrimSpace(reason); reason != "" {
		line += ": " + reason
	}
	content.Changelog = appendChangelog(content.Changelog, who+" "+line)
	encoded, err = catalog.Encode(content)
	if err != nil {
		return nil, PackageOutput{}, err
	}
	pkg.Content = encoded
	pkg.Status = repository.StatusDraft
	pkg.Provenance.CreatedBy = firstNonEmpty(pkg.Provenance.CreatedBy, who)
	saved, err := s.store.Upsert(ctx, pkg, repository.UpsertOptions{RefreshMetadata: true})
	if err != nil {
		return nil, PackageOutput{}, err
	}
	return nil, PackageOutput{Package: card(saved), Pins: pinStrings(content.Pins), Changed: true, Note: draftNote}, nil
}

func appendChangelog(existing, line string) string {
	existing = strings.TrimRight(existing, "\n")
	if existing == "" {
		return line
	}
	return existing + "\n" + line
}

// --- artifact tools ---

func (s *Server) create(ctx context.Context, req *mcp.CallToolRequest, in ArtifactCreateInput) (*mcp.CallToolResult, ArtifactOutput, error) {
	name := catalog.PluginName(in.Name)
	if strings.TrimSpace(in.Name) == "" || name != strings.TrimSpace(in.Name) {
		return nil, ArtifactOutput{}, fmt.Errorf("name must be a lowercase slug (suggested: %q)", name)
	}
	if _, err := s.store.GetByName(ctx, name); err == nil {
		return nil, ArtifactOutput{}, fmt.Errorf("artifact %q already exists; use artifact_update", name)
	}
	kind := strings.TrimSpace(in.Kind)
	if strings.TrimSpace(in.Description) == "" && kind != catalog.KindPackage {
		return nil, ArtifactOutput{}, errors.New("description is required")
	}
	content, typ, err := newContent(kind, in)
	if err != nil {
		return nil, ArtifactOutput{}, err
	}
	who := actor(req, in.Actor)
	refs := append([]string{"kind." + kind}, in.Tags...)
	art := repository.Artifact{
		Name:         name,
		Type:         typ,
		Status:       repository.StatusDraft,
		RiskLevel:    repository.RiskLow,
		Version:      "0.1.0",
		Description:  strings.TrimSpace(in.Description),
		OntologyRefs: uniq(refs),
		Content:      content,
	}
	art.Provenance.CreatedBy = who
	saved, err := s.store.Upsert(ctx, art)
	if err != nil {
		return nil, ArtifactOutput{}, err
	}
	return nil, ArtifactOutput{AtomCard: card(saved), ContentHash: saved.ContentHash, Note: draftNote}, nil
}

func newContent(kind string, in ArtifactCreateInput) (map[string]any, repository.Type, error) {
	body := strings.TrimSpace(in.Body)
	switch kind {
	case catalog.KindRule:
		if body == "" {
			return nil, "", errors.New("body is required for a rule")
		}
		c := catalog.RuleContent{Body: body + "\n", AlwaysApply: in.AlwaysApply, Globs: in.Globs, CatalogKind: kind}
		m, err := catalog.Encode(c)
		return m, repository.TypeRule, err
	case catalog.KindSkill:
		if body == "" {
			return nil, "", errors.New("body is required for a skill")
		}
		c := catalog.SkillContent{Body: body + "\n", FrontMatter: in.FrontMatter, CatalogKind: kind}
		m, err := catalog.Encode(c)
		return m, repository.TypeSkill, err
	case catalog.KindPrompt:
		if body == "" {
			return nil, "", errors.New("body is required for a prompt")
		}
		delivery := strings.TrimSpace(in.Delivery)
		if delivery == "" {
			delivery = catalog.DeliveryCommand
		}
		if delivery != catalog.DeliveryAgent && delivery != catalog.DeliveryCommand {
			return nil, "", fmt.Errorf("delivery must be agent or command, got %q", delivery)
		}
		c := catalog.PromptContent{Body: body + "\n", Delivery: delivery, FrontMatter: in.FrontMatter, CatalogKind: kind}
		if delivery == catalog.DeliveryAgent {
			c.Role = catalog.PluginName(in.Name)
		}
		m, err := catalog.Encode(c)
		return m, repository.TypePrompt, err
	case catalog.KindTool:
		if strings.TrimSpace(in.MCPSource) == "" {
			return nil, "", errors.New("mcp_source is required for a tool")
		}
		c := catalog.ToolContent{Backend: catalog.BackendMCP, MCPSource: in.MCPSource, MCPTool: in.MCPTool, MCPServer: in.MCPServer, CatalogKind: kind}
		m, err := catalog.Encode(c)
		return m, repository.TypeTool, err
	case catalog.KindPackage:
		c := catalog.PackageContent{Pins: []catalog.PackagePin{}, CatalogKind: kind}
		m, err := catalog.Encode(c)
		return m, repository.TypePackage, err
	}
	return nil, "", fmt.Errorf("unsupported kind %q (rule | skill | prompt | tool | package)", kind)
}

func (s *Server) update(ctx context.Context, _ *mcp.CallToolRequest, in ArtifactUpdateInput) (*mcp.CallToolResult, ArtifactOutput, error) {
	art, err := s.resolve(ctx, in.Ref)
	if err != nil {
		return nil, ArtifactOutput{}, err
	}
	if art.Type == repository.TypePackage {
		return nil, ArtifactOutput{}, errors.New("use package_* tools to change a package's pins")
	}
	content := cloneMap(art.Content)
	if in.Body != nil {
		if strings.TrimSpace(*in.Body) == "" {
			return nil, ArtifactOutput{}, errors.New("body cannot be empty")
		}
		content["body"] = strings.TrimSpace(*in.Body) + "\n"
	}
	if len(in.FrontMatter) > 0 {
		fm := map[string]any{}
		if existing, ok := content["front_matter"].(map[string]any); ok {
			for k, v := range existing {
				fm[k] = v
			}
		}
		for k, v := range in.FrontMatter {
			if v == "" {
				delete(fm, k)
			} else {
				fm[k] = v
			}
		}
		content["front_matter"] = fm
	}
	if in.Delivery != nil {
		if art.Type != repository.TypePrompt {
			return nil, ArtifactOutput{}, errors.New("delivery applies to prompts only")
		}
		d := strings.TrimSpace(*in.Delivery)
		if d != catalog.DeliveryAgent && d != catalog.DeliveryCommand {
			return nil, ArtifactOutput{}, fmt.Errorf("delivery must be agent or command, got %q", d)
		}
		content["delivery"] = d
	}
	if in.Description != nil {
		art.Description = strings.TrimSpace(*in.Description)
	}
	if in.Tags != nil {
		art.OntologyRefs = uniq(append([]string{"kind." + kindOf(art)}, in.Tags...))
	}
	art.Content = content
	art.Status = repository.StatusDraft
	opts := repository.UpsertOptions{RefreshMetadata: true, ExpectedContentHash: strings.TrimSpace(in.IfMatch)}
	if b, ok := repository.ParseBump(in.Bump); ok {
		opts.Bump = &b
	} else {
		return nil, ArtifactOutput{}, fmt.Errorf("bump must be patch, minor or major, got %q", in.Bump)
	}
	saved, err := s.store.Upsert(ctx, art, opts)
	if err != nil {
		if errors.Is(err, repository.ErrPreconditionFailed) {
			return nil, ArtifactOutput{}, fmt.Errorf("artifact changed since you read it (if_match mismatch); re-read with artifact_get: %w", err)
		}
		return nil, ArtifactOutput{}, err
	}
	return nil, ArtifactOutput{AtomCard: card(saved), ContentHash: saved.ContentHash, Note: draftNote}, nil
}

func cloneMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m)+2)
	for k, v := range m {
		out[k] = v
	}
	return out
}

func uniq(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
