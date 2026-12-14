package catalog

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/repository"
)

// Contract is what an atom needs from the project and what it offers.
// It lives in the revision body (content.contract or front matter keys of
// the same names), so changing it creates a revision.
//
// Requirement grammar: `mcp:<server>`, `env:<VAR>`, `<kind>:<name>`
// (another atom), `harness:<feature>`. Capabilities are `capability:<slug>`
// (the prefix is optional when declared).
type Contract struct {
	Requires      []string    `json:"requires,omitempty"`
	Provides      []string    `json:"provides,omitempty"`
	AppliesWhen   AppliesWhen `json:"applies_when,omitempty"`
	ConflictsWith []string    `json:"conflicts_with,omitempty"`
	// Inferred lists the entries of Requires (and Provides) that were
	// derived from the content rather than declared; an operator confirms
	// them by moving them into the declared lists.
	Inferred []string `json:"inferred,omitempty"`
}

// AppliesWhen narrows where an atom makes sense.
type AppliesWhen struct {
	// Stack keywords, matched case-insensitively against the project's
	// `stack` variable.
	Stack []string `json:"stack,omitempty"`
	Globs []string `json:"globs,omitempty"`
}

// IsZero reports an empty contract.
func (c Contract) IsZero() bool {
	return len(c.Requires) == 0 && len(c.Provides) == 0 && len(c.ConflictsWith) == 0 &&
		len(c.AppliesWhen.Stack) == 0 && len(c.AppliesWhen.Globs) == 0
}

// IsInferred reports whether entry was inferred.
func (c Contract) IsInferred(entry string) bool {
	for _, e := range c.Inferred {
		if e == entry {
			return true
		}
	}
	return false
}

// Requirement prefixes.
const (
	ReqMCP        = "mcp:"
	ReqEnv        = "env:"
	ReqHarness    = "harness:"
	CapabilityRef = "capability:"
)

// NormalizeCapability adds the `capability:` prefix when missing.
func NormalizeCapability(c string) string {
	c = strings.TrimSpace(c)
	if c == "" || strings.HasPrefix(c, CapabilityRef) || strings.HasPrefix(c, ReqMCP) {
		return c
	}
	return CapabilityRef + c
}

// ContractOf reads the declared contract of an artifact (content.contract
// merged with front matter keys) and adds what can be inferred from the
// content. Inferred entries that are already declared are not marked.
func ContractOf(a repository.Artifact) Contract {
	declared := DeclaredContract(a)
	inferredReq, inferredProv := InferContract(a)
	out := declared
	for _, r := range inferredReq {
		if !contains(out.Requires, r) {
			out.Requires = append(out.Requires, r)
			if !contains(out.Inferred, r) {
				out.Inferred = append(out.Inferred, r)
			}
		}
	}
	for _, p := range inferredProv {
		if !contains(out.Provides, p) {
			out.Provides = append(out.Provides, p)
			if !contains(out.Inferred, p) {
				out.Inferred = append(out.Inferred, p)
			}
		}
	}
	return out
}

// DeclaredContract reads only what the author declared.
func DeclaredContract(a repository.Artifact) Contract {
	var c Contract
	if raw, ok := a.Content["contract"].(map[string]any); ok {
		if dec, err := Decode[Contract](raw); err == nil {
			c = dec
		}
	}
	fields := frontFields(a.Content)
	for _, f := range fields {
		vals := splitValues(f.Value)
		switch strings.ToLower(f.Key) {
		case "requires":
			c.Requires = union(c.Requires, vals)
		case "provides":
			c.Provides = union(c.Provides, vals)
		case "conflicts_with", "conflicts-with":
			c.ConflictsWith = union(c.ConflictsWith, vals)
		case "applies_when", "applies-when", "stack":
			c.AppliesWhen.Stack = union(c.AppliesWhen.Stack, vals)
		}
	}
	for i, p := range c.Provides {
		c.Provides[i] = NormalizeCapability(p)
	}
	return c
}

// frontFields collects front matter from the stored body and the
// front_matter map of markdown kinds.
func frontFields(content map[string]any) []FrontMatterField {
	var out []FrontMatterField
	if body, ok := content["body"].(string); ok {
		if fields, _, ok := SplitFrontMatter(body); ok {
			out = append(out, fields...)
		}
	}
	if fm, ok := content["front_matter"].(map[string]any); ok {
		keys := make([]string, 0, len(fm))
		for k := range fm {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if v, ok := fm[k].(string); ok {
				out = append(out, FrontMatterField{Key: k, Value: v})
			}
		}
	}
	return out
}

var (
	// envPlaceholderRe matches `${VAR}` but not `${project.key}`.
	envPlaceholderRe = regexp.MustCompile(`\$\{([A-Z_][A-Z0-9_]*)\}`)
	builtinEnv       = map[string]bool{"CURSOR_PLUGIN_ROOT": true, "CLAUDE_PLUGIN_ROOT": true}
)

// InferContract derives requirements and capabilities from content:
// `${VAR}` placeholders and script tool env become `env:` requirements; an
// MCP tool provides `mcp:<source>`.
func InferContract(a repository.Artifact) (requires, provides []string) {
	text := ""
	if body, ok := a.Content["body"].(string); ok {
		text = body
	}
	if a.Type == repository.TypeTool {
		if tool, err := ParseToolContent(a.Content); err == nil {
			for _, e := range tool.Env {
				if e.Required || e.Default == "" {
					requires = appendUnique(requires, ReqEnv+e.Name)
				}
			}
			if tool.Backend == BackendMCP && tool.MCPSource != "" {
				provides = appendUnique(provides, ReqMCP+tool.MCPSource)
			}
			if len(tool.MCPServer) > 0 {
				if raw, err := jsonText(tool.MCPServer); err == nil {
					text += "\n" + raw
				}
			}
		}
	}
	for _, m := range envPlaceholderRe.FindAllStringSubmatch(text, -1) {
		if !builtinEnv[m[1]] {
			requires = appendUnique(requires, ReqEnv+m[1])
		}
	}
	return requires, provides
}

// projectVarRe matches `${project.key}` references.
var projectVarRe = regexp.MustCompile(`\$\{project\.([A-Za-z0-9_.-]+)\}`)

// ProjectVariables lists the `${project.*}` keys referenced in text.
func ProjectVariables(text string) []string {
	var out []string
	for _, m := range projectVarRe.FindAllStringSubmatch(text, -1) {
		out = appendUnique(out, m[1])
	}
	return out
}

// SubstituteProjectVariables replaces `${project.key}` with values; it
// returns the keys that had no value (left untouched).
func SubstituteProjectVariables(text string, values map[string]string) (string, []string) {
	var missing []string
	out := projectVarRe.ReplaceAllStringFunc(text, func(m string) string {
		key := projectVarRe.FindStringSubmatch(m)[1]
		if v, ok := values[key]; ok {
			return v
		}
		missing = appendUnique(missing, key)
		return m
	})
	return out, missing
}

func splitValues(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")
	var out []string
	for _, p := range strings.Split(raw, ",") {
		p = strings.Trim(strings.TrimSpace(p), `"'`)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func union(a, b []string) []string {
	for _, v := range b {
		a = appendUnique(a, v)
	}
	return a
}

func appendUnique(list []string, v string) []string {
	if contains(list, v) {
		return list
	}
	return append(list, v)
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func jsonText(v any) (string, error) {
	raw, err := json.Marshal(v)
	return string(raw), err
}

// ContractFromFields lifts contract keys (requires, provides,
// conflicts_with, applies_when/stack) out of front matter into a
// content.contract map; rest is the front matter without them. contract is
// nil when no key was present.
func ContractFromFields(fields []FrontMatterField) (contract map[string]any, rest []FrontMatterField) {
	add := func(key string, vals []string) {
		if len(vals) == 0 {
			return
		}
		if contract == nil {
			contract = map[string]any{}
		}
		var list []any
		if prev, ok := contract[key].([]any); ok {
			list = prev
		}
		for _, v := range vals {
			if key == "provides" {
				v = NormalizeCapability(v)
			}
			list = append(list, v)
		}
		contract[key] = list
	}
	for _, f := range fields {
		vals := splitValues(f.Value)
		switch strings.ToLower(f.Key) {
		case "requires":
			add("requires", vals)
		case "provides":
			add("provides", vals)
		case "conflicts_with", "conflicts-with":
			add("conflicts_with", vals)
		case "applies_when", "applies-when", "stack":
			if len(vals) > 0 {
				if contract == nil {
					contract = map[string]any{}
				}
				stack := make([]any, 0, len(vals))
				for _, v := range vals {
					stack = append(stack, v)
				}
				contract["applies_when"] = map[string]any{"stack": stack}
			}
		default:
			rest = append(rest, f)
		}
	}
	return contract, rest
}
