package export

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
)

// ErrInvalidBundle wraps every validation failure.
var ErrInvalidBundle = errors.New("invalid bundle")

// Validate applies the checks Cursor's plugin-template enforces on a
// plugin directory: safe relative paths, a well-formed manifest name,
// required front matter per component, and every `${VAR}` in mcp.json
// declared under `variables`. The workspace target gets the same component
// checks without the manifest.
func Validate(target string, bundle Bundle) error {
	if _, ok := layouts[target]; !ok {
		return fmt.Errorf("%w: unknown target %q", ErrInvalidBundle, target)
	}
	problems := Problems(target, bundle)
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrInvalidBundle, strings.Join(problems, "; "))
}

// Problems lists every format problem of a bundle, sorted. An unknown
// target yields one problem.
func Problems(target string, bundle Bundle) []string {
	l, ok := layouts[target]
	if !ok {
		return []string{fmt.Sprintf("unknown target %q", target)}
	}
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	for _, p := range SortedPaths(bundle) {
		if !safeRelPath(p) {
			add("%s: path must be relative without `..`", p)
		}
	}

	if l.manifest != "" {
		raw, ok := bundle[l.manifest]
		if !ok {
			add("%s: manifest missing", l.manifest)
		} else {
			var m struct {
				Name      string `json:"name"`
				Variables *struct {
					Type       string         `json:"type"`
					Properties map[string]any `json:"properties"`
				} `json:"variables"`
			}
			if err := json.Unmarshal(raw, &m); err != nil {
				add("%s: %v", l.manifest, err)
			} else {
				if !catalog.ValidPluginName(m.Name) {
					add("%s: name %q must be lowercase kebab-case (alphanumerics, hyphens, periods)", l.manifest, m.Name)
				}
				declared := map[string]bool{}
				if m.Variables != nil {
					if m.Variables.Type != "object" {
						add("%s: variables.type must be \"object\"", l.manifest)
					}
					for k := range m.Variables.Properties {
						declared[k] = true
					}
				}
				if mcp, ok := bundle[l.mcp]; ok {
					for _, v := range placeholders(mcp) {
						if !declared[v] {
							add("%s: ${%s} is not declared in %s variables", l.mcp, v, l.manifest)
						}
					}
				}
			}
		}
	}

	for _, p := range SortedPaths(bundle) {
		switch {
		case strings.HasPrefix(p, l.skills+"/") && path.Base(p) == "SKILL.md":
			requireFront(add, p, bundle[p], "name", "description")
		case strings.HasPrefix(p, l.agents+"/") && isMarkdown(p):
			requireFront(add, p, bundle[p], "name", "description")
		case strings.HasPrefix(p, l.commands+"/") && (isMarkdown(p) || strings.HasSuffix(p, ".txt")):
			requireFront(add, p, bundle[p], "name", "description")
		case strings.HasPrefix(p, l.rules+"/") && isMarkdown(p):
			requireFront(add, p, bundle[p], "description")
		}
	}

	sort.Strings(problems)
	return problems
}

func requireFront(add func(string, ...any), p string, raw []byte, keys ...string) {
	fields, _, ok := catalog.SplitFrontMatter(string(raw))
	if !ok {
		add("%s: front matter block is required", p)
		return
	}
	for _, k := range keys {
		if v, _ := catalog.GetField(fields, k); strings.TrimSpace(v) == "" {
			add("%s: front matter `%s` is required", p, k)
		}
	}
	if name, ok := catalog.GetField(fields, "name"); ok && name != "" && !catalog.ValidPluginName(name) {
		add("%s: front matter `name` %q must be lowercase kebab-case", p, name)
	}
}

func isMarkdown(p string) bool {
	switch path.Ext(p) {
	case ".md", ".mdc", ".markdown":
		return true
	}
	return false
}

// safeRelPath rejects absolute paths and parent traversal.
func safeRelPath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return false
	}
	clean := path.Clean(p)
	if clean != p || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return false
	}
	for _, seg := range strings.Split(clean, "/") {
		if seg == ".." {
			return false
		}
	}
	return true
}
