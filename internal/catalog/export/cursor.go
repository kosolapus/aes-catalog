// Package export renders a resolved catalog package into the file layout of
// an agent harness. Cursor is the first implemented target; other SOTA
// targets report `compat: unsupported` instead of inventing files.
package export

import (
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// TargetCursor is the Cursor harness export target.
const TargetCursor = "cursor"

// LockFile is the bundle manifest written next to the rendered files.
const LockFile = "harness.lock"

// Bundle maps a path relative to the workspace root onto file bytes.
type Bundle map[string][]byte

// lockAtom records one resolved atom and the files it produced.
type lockAtom struct {
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	ContentHash string   `json:"content_hash"`
	Pin         string   `json:"pin"`
	ChangeID    string   `json:"change_id,omitempty"`
	Role        string   `json:"role,omitempty"`
	Files       []string `json:"files"`
}

// lock is the harness.lock document.
type lock struct {
	Package string     `json:"package"`
	Version string     `json:"version"`
	Digest  string     `json:"digest"`
	Target  string     `json:"target"`
	Atoms   []lockAtom `json:"atoms"`
}

// RenderCursor renders a package snapshot into the Cursor workspace layout:
// rules as `.cursor/rules/*.mdc`, skills as `.cursor/skills/<name>/SKILL.md`,
// MCP-backed tools as `.cursor/mcp.json`, OpenSpec documents as
// `openspec/changes/<id>/...`, plus a harness.lock manifest.
func RenderCursor(snap catalog.Snapshot) (Bundle, error) {
	bundle := Bundle{}
	atoms := make([]lockAtom, 0, len(snap.Atoms))
	// mcpServers is accumulated across tool atoms into a single config file.
	mcpServers := map[string]any{}
	mcpOwner := map[string]string{}

	for _, atom := range snap.Atoms {
		var files []string
		var err error
		switch {
		case atom.IsOpenSpecDocument():
			files, err = renderOpenSpecDocument(bundle, atom)
		case atom.Artifact.Type == repository.TypeRule:
			files, err = renderRule(bundle, atom)
		case atom.Artifact.Type == repository.TypeSkill:
			files, err = renderSkill(bundle, atom)
		case atom.Artifact.Type == repository.TypePrompt:
			files, err = renderPrompt(bundle, atom)
		case atom.Artifact.Type == repository.TypeTool:
			files, err = renderTool(mcpServers, mcpOwner, atom)
		default:
			err = fmt.Errorf("no cursor renderer for type %q", atom.Artifact.Type)
		}
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", atom.Artifact.Name, err)
		}
		atoms = append(atoms, lockAtom{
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

	if len(mcpServers) > 0 {
		raw, err := marshalJSON(map[string]any{"mcpServers": mcpServers})
		if err != nil {
			return nil, err
		}
		bundle[".cursor/mcp.json"] = raw
	}

	raw, err := marshalJSON(lock{
		Package: snap.Name,
		Version: snap.Version,
		Digest:  snap.Digest,
		Target:  TargetCursor,
		Atoms:   atoms,
	})
	if err != nil {
		return nil, err
	}
	bundle[LockFile] = raw
	return bundle, nil
}

// renderRule writes one `.cursor/rules/<name>.mdc` file.
func renderRule(bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.ParseRuleContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	if content.Body == "" {
		return nil, fmt.Errorf("rule body is empty")
	}
	front := [][2]string{
		{"description", atom.Artifact.Description},
		{"globs", strings.Join(content.Globs, ",")},
		{"alwaysApply", fmt.Sprintf("%t", content.AlwaysApply)},
	}
	p := path.Join(".cursor/rules", catalog.Slug(atom.Artifact.Name)+".mdc")
	bundle[p] = []byte(frontMatter(front) + content.Body + "\n")
	return []string{p}, nil
}

// renderSkill writes `.cursor/skills/<name>/SKILL.md` plus companion scripts.
func renderSkill(bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.ParseSkillContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	if content.Body == "" {
		return nil, fmt.Errorf("skill body is empty")
	}
	dir := path.Join(".cursor/skills", catalog.Slug(atom.Artifact.Name))

	front := [][2]string{
		{"name", atom.Artifact.Name},
		{"description", atom.Artifact.Description},
	}
	for _, k := range sortedKeys(content.FrontMatter) {
		switch k {
		case "name", "description":
			front = setFront(front, k, content.FrontMatter[k])
		default:
			front = append(front, [2]string{k, content.FrontMatter[k]})
		}
	}

	files := []string{path.Join(dir, "SKILL.md")}
	bundle[files[0]] = []byte(frontMatter(front) + content.Body + "\n")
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

// renderPrompt writes one `.cursor/prompts/<name>.md` file. Prompts have no
// first-class Cursor location, so they are delivered as plain documents.
func renderPrompt(bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.ParsePromptContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	if content.Body == "" {
		return nil, fmt.Errorf("prompt body is empty")
	}
	front := [][2]string{
		{"description", atom.Artifact.Description},
	}
	if content.Role != "" {
		front = append(front, [2]string{"role", content.Role})
	}
	if len(content.Variables) > 0 {
		front = append(front, [2]string{"variables", strings.Join(content.Variables, ",")})
	}
	p := path.Join(".cursor/prompts", catalog.Slug(atom.Artifact.Name)+".md")
	bundle[p] = []byte(frontMatter(front) + content.Body + "\n")
	return []string{p}, nil
}

// renderTool folds an MCP-backed tool into the shared mcp.json config.
// Script and DSL tools have no Cursor file and are recorded in the lock only.
func renderTool(servers map[string]any, owner map[string]string, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.ParseToolContent(atom.Artifact.Content)
	if err != nil {
		return nil, err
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
		// No transport is stored on the artifact: reference the operator
		// environment instead of guessing a URL.
		cfg = map[string]any{"url": "${" + envVar(source) + "}"}
	}
	if existing, ok := servers[source]; ok {
		if !jsonEqual(existing, cfg) {
			return nil, fmt.Errorf("mcp source %q has conflicting server config in %s and %s",
				source, owner[source], atom.Artifact.Name)
		}
		return []string{".cursor/mcp.json"}, nil
	}
	servers[source] = cfg
	owner[source] = atom.Artifact.Name
	return []string{".cursor/mcp.json"}, nil
}

// renderOpenSpecDocument writes one document of a change folder.
func renderOpenSpecDocument(bundle Bundle, atom catalog.ResolvedAtom) ([]string, error) {
	content, err := catalog.Decode[catalog.OpenSpecDocumentContent](atom.Artifact.Content)
	if err != nil {
		return nil, err
	}
	dir := path.Join("openspec/changes", catalog.Slug(atom.ChangeID))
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

// frontMatter renders an ordered YAML front matter block.
func frontMatter(pairs [][2]string) string {
	var sb strings.Builder
	sb.WriteString("---\n")
	for _, kv := range pairs {
		fmt.Fprintf(&sb, "%s: %s\n", kv[0], kv[1])
	}
	sb.WriteString("---\n\n")
	return sb.String()
}

// setFront overrides an already present front matter key in place.
func setFront(pairs [][2]string, key, value string) [][2]string {
	for i := range pairs {
		if pairs[i][0] == key {
			pairs[i][1] = value
			return pairs
		}
	}
	return append(pairs, [2]string{key, value})
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// envVar builds the environment placeholder name for an MCP source.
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
