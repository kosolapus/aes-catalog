package mcpserver

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// SearchInput filters the catalog.
type SearchInput struct {
	Query  string `json:"query,omitempty" jsonschema:"substring matched against name and description"`
	Kind   string `json:"kind,omitempty" jsonschema:"rule | skill | prompt | tool | package | openspec_change"`
	Tag    string `json:"tag,omitempty" jsonschema:"ontology ref, e.g. role.ai-sdlc or domain.frontend"`
	Status string `json:"status,omitempty" jsonschema:"draft | published | deprecated; default: everything but deprecated"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max rows, default 25"`
}

// SearchOutput lists matching atoms.
type SearchOutput struct {
	Items []AtomCard `json:"items"`
}

// GetInput names one artifact.
type GetInput struct {
	Ref   string `json:"ref" jsonschema:"artifact id or name"`
	Actor string `json:"actor,omitempty" jsonschema:"your identity for the 'mine' rating; defaults to the MCP client name"`
}

// GetOutput is the full artifact plus feedback.
type GetOutput struct {
	AtomCard
	Content  map[string]any   `json:"content"`
	Feedback catalog.Feedback `json:"feedback"`
}

// AssessInput asks for an applicability card of a package or a subset.
type AssessInput struct {
	Package string   `json:"package" jsonschema:"package id or name"`
	Atoms   []string `json:"atoms,omitempty" jsonschema:"restrict to these pin ids / artifact names; empty = whole package"`
	Task    string   `json:"task,omitempty" jsonschema:"what you are about to do; echoed back so the card can be read in context"`
}

// AtomAssessment is everything an agent needs to decide whether an atom fits.
type AtomAssessment struct {
	AtomCard
	Pin        string   `json:"pin"`
	Alias      string   `json:"alias,omitempty"`
	Role       string   `json:"role,omitempty" jsonschema:"agents-md when the prompt renders as AGENTS.md"`
	ExportPath string   `json:"export_path,omitempty" jsonschema:"where the atom lands in a cursor-plugin bundle"`
	WhenToUse  string   `json:"when_to_use" jsonschema:"description plus trigger hints (globs, alwaysApply, delivery)"`
	Body       string   `json:"body_excerpt" jsonschema:"first ~600 characters of the content body"`
	Exportable bool     `json:"exportable" jsonschema:"false when status blocks export (drafts, archived)"`
	Comments   []string `json:"recent_comments" jsonschema:"newest first; each says whether it is about the revision this package delivers or an older one"`
	// Revision is what the package delivers for this atom today.
	Revision string `json:"revision,omitempty"`
	// RatingHere aggregates only ratings of the delivered revision.
	RatingHere  *Rating `json:"rating_this_revision,omitempty"`
	Unavailable string  `json:"unavailable_reason,omitempty"`
}

// AssessOutput is the applicability card.
type AssessOutput struct {
	Task       string           `json:"task,omitempty"`
	Package    AtomCard         `json:"package"`
	Changelog  string           `json:"changelog,omitempty"`
	Atoms      []AtomAssessment `json:"atoms"`
	Unresolved []string         `json:"unresolved" jsonschema:"requested atoms not pinned by the package"`
	Summary    string           `json:"summary" jsonschema:"one-paragraph digest: counts by kind, exportability, average rating"`
}

func (s *Server) registerReadTools(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "catalog_search",
		Description: "Search catalog atoms and packages by text, kind, tag or status. Returns compact cards with ratings.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, s.search)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "artifact_get",
		Description: "Read one artifact in full: metadata, content (body, front matter, pins…) and its feedback (rating, comments).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, s.get)
	mcp.AddTool(srv, &mcp.Tool{
		Name: "package_assess",
		Description: "Applicability card for a package or a subset of its atoms: what each atom does, when it triggers, " +
			"where it lands in the plugin, whether it is exportable, its rating and recent comments. Use before installing or extending a package.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, s.assess)
}

func (s *Server) search(ctx context.Context, _ *mcp.CallToolRequest, in SearchInput) (*mcp.CallToolResult, SearchOutput, error) {
	f := repository.ListFilter{Query: in.Query, OntologyRef: strings.TrimSpace(in.Tag), Limit: in.Limit}
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 25
	}
	if k := strings.TrimSpace(in.Kind); k != "" {
		f.CatalogKind = k
	}
	if st := strings.TrimSpace(in.Status); st != "" {
		if parsed, ok := repository.ParseStatus(st); ok {
			f.Status = parsed
		}
	}
	arts, err := s.store.List(ctx, f)
	if err != nil {
		return nil, SearchOutput{}, err
	}
	out := SearchOutput{Items: []AtomCard{}}
	for _, a := range arts {
		if in.Status == "" && a.Status == repository.StatusDeprecated {
			continue
		}
		out.Items = append(out.Items, card(a))
	}
	s.attachRatings(ctx, out.Items)
	return nil, out, nil
}

func (s *Server) get(ctx context.Context, req *mcp.CallToolRequest, in GetInput) (*mcp.CallToolResult, GetOutput, error) {
	art, err := s.resolve(ctx, in.Ref)
	if err != nil {
		return nil, GetOutput{}, err
	}
	fb, err := s.feedback.Get(ctx, art.ID, actor(req, in.Actor))
	if err != nil {
		return nil, GetOutput{}, err
	}
	out := GetOutput{AtomCard: card(art), Content: art.Content, Feedback: fb}
	if fb.Rating.Count > 0 {
		out.Rating = &Rating{Average: round1(fb.Rating.Average), Count: fb.Rating.Count}
	}
	return nil, out, nil
}

func (s *Server) assess(ctx context.Context, _ *mcp.CallToolRequest, in AssessInput) (*mcp.CallToolResult, AssessOutput, error) {
	pkg, content, err := s.resolvePackage(ctx, in.Package)
	if err != nil {
		return nil, AssessOutput{}, err
	}
	want := map[string]bool{}
	for _, a := range in.Atoms {
		if a = strings.TrimSpace(a); a != "" {
			want[a] = true
		}
	}
	out := AssessOutput{Task: in.Task, Package: card(pkg), Changelog: content.Changelog, Atoms: []AtomAssessment{}, Unresolved: []string{}}
	matched := map[string]bool{}
	var exportable, total int
	var ratingSum float64
	var rated int
	byKind := map[string]int{}

	for _, pin := range content.Pins {
		art, rerr := s.resolve(ctx, pin.ID)
		if len(want) > 0 {
			hit := want[pin.ID] || (rerr == nil && (want[art.ID] || want[art.Name]))
			if !hit {
				continue
			}
			for _, k := range []string{pin.ID, art.ID, art.Name} {
				if k != "" {
					matched[k] = true
				}
			}
		}
		total++
		a := AtomAssessment{Pin: pin.String(), Alias: pin.Alias, Role: pin.Role, Comments: []string{}}
		if rerr != nil {
			a.AtomCard = AtomCard{Name: pin.ID, Kind: pin.Kind, Tags: []string{}}
			a.Unavailable = rerr.Error()
			out.Atoms = append(out.Atoms, a)
			continue
		}
		a.AtomCard = card(art)
		a.ExportPath = exportPath(pin, art)
		a.WhenToUse, a.Body = whenToUse(art)
		a.Exportable = exportableStatus(art)
		if a.Exportable {
			exportable++
		}
		byKind[a.Kind]++
		a.Revision = pin.Revision
		if a.Revision == "" {
			a.Revision = art.PublishedHash
		}
		if fb, ferr := s.feedback.Get(ctx, art.ID, ""); ferr == nil {
			if fb.Rating.Count > 0 {
				a.Rating = &Rating{Average: round1(fb.Rating.Average), Count: fb.Rating.Count}
				ratingSum += fb.Rating.Average
				rated++
			}
			var sum, n int
			for _, r := range fb.Ratings {
				if sameRevision(r.Revision, a.Revision) {
					sum += r.Score
					n++
				}
			}
			if n > 0 {
				a.RatingHere = &Rating{Average: round1(float64(sum) / float64(n)), Count: n}
			}
			for i := len(fb.Comments) - 1; i >= 0 && len(a.Comments) < 3; i-- {
				c := fb.Comments[i]
				a.Comments = append(a.Comments, c.Actor+" "+revisionNote(c.Revision, a.Revision)+": "+c.Body)
			}
		}
		out.Atoms = append(out.Atoms, a)
	}
	for w := range want {
		if !matched[w] {
			out.Unresolved = append(out.Unresolved, w)
		}
	}
	out.Summary = summarize(pkg, total, exportable, byKind, ratingSum, rated)
	return nil, out, nil
}

func exportableStatus(a repository.Artifact) bool {
	return a.Status != repository.StatusDeprecated && (a.Status == repository.StatusPublished || a.PublishedHash != "")
}

// exportPath mirrors the cursor-plugin layout without rendering.
func exportPath(pin catalog.PackagePin, a repository.Artifact) string {
	name := pin.ExportName(a.Name)
	if pin.Role == catalog.PinRoleAgentsMD {
		return catalog.AgentsMDFile
	}
	switch a.Type {
	case repository.TypeRule:
		return path.Join("rules", name+".mdc")
	case repository.TypeSkill:
		return path.Join("skills", name, "SKILL.md")
	case repository.TypePrompt:
		if p, err := catalog.ParsePromptContent(a.Content); err == nil && p.IsAgent() {
			return path.Join("agents", name+".md")
		}
		return path.Join("commands", name+".md")
	case repository.TypeTool:
		return "mcp.json"
	}
	return ""
}

// whenToUse combines description with the kind's trigger semantics.
func whenToUse(a repository.Artifact) (hint, excerpt string) {
	var parts []string
	if a.Description != "" {
		parts = append(parts, a.Description)
	}
	var body string
	switch a.Type {
	case repository.TypeRule:
		if r, err := catalog.ParseRuleContent(a.Content); err == nil {
			body = r.Body
			switch {
			case r.AlwaysApply:
				parts = append(parts, "Always applied to every conversation.")
			case len(r.Globs) > 0:
				parts = append(parts, "Applies to files matching "+strings.Join(r.Globs, ", ")+".")
			default:
				parts = append(parts, "Applied when the agent decides it is relevant.")
			}
		}
	case repository.TypeSkill:
		if sk, err := catalog.ParseSkillContent(a.Content); err == nil {
			body = sk.Body
			if v, ok := sk.FrontMatter["disable-model-invocation"]; ok && v == "true" {
				parts = append(parts, "Manual invocation only (model cannot trigger it).")
			} else {
				parts = append(parts, "Loaded by the model when the task matches the description.")
			}
		}
	case repository.TypePrompt:
		if p, err := catalog.ParsePromptContent(a.Content); err == nil {
			body = p.Body
			if p.IsAgent() {
				parts = append(parts, "Task-callable subagent.")
			} else {
				parts = append(parts, "Slash command invoked by the user.")
			}
		}
	case repository.TypeTool:
		if t, err := catalog.ParseToolContent(a.Content); err == nil {
			parts = append(parts, fmt.Sprintf("MCP tool %s from server %s.", t.MCPTool, t.MCPSource))
		}
	}
	_, body, _ = catalog.SplitFrontMatter(body)
	body = strings.TrimSpace(body)
	if len(body) > 600 {
		body = body[:600] + "…"
	}
	return strings.Join(parts, " "), body
}

func summarize(pkg repository.Artifact, total, exportable int, byKind map[string]int, ratingSum float64, rated int) string {
	kinds := make([]string, 0, len(byKind))
	for _, k := range []string{"rule", "skill", "prompt", "tool", "openspec_change"} {
		if n := byKind[k]; n > 0 {
			kinds = append(kinds, fmt.Sprintf("%d %s", n, k))
		}
	}
	sb := fmt.Sprintf("%s@%s (%s): %d atoms", pkg.Name, pkg.Version, pkg.Status, total)
	if len(kinds) > 0 {
		sb += " — " + strings.Join(kinds, ", ")
	}
	sb += fmt.Sprintf("; %d exportable", exportable)
	if rated > 0 {
		sb += fmt.Sprintf("; average rating %.1f across %d rated atoms", ratingSum/float64(rated), rated)
	} else {
		sb += "; no ratings yet"
	}
	if total > 0 && exportable < total {
		sb += ". Some atoms are not approved: the package will not export until they are."
	}
	return sb + "."
}

func sameRevision(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}

// revisionNote tells an agent whether feedback is about what it would get.
func revisionNote(commented, delivered string) string {
	switch {
	case commented == "":
		return "[revision unknown]"
	case sameRevision(commented, delivered):
		return "[@" + catalog.ShortHash(commented) + ", this revision]"
	default:
		return "[@" + catalog.ShortHash(commented) + ", older revision]"
	}
}
