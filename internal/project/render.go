package project

import (
	"encoding/json"
	"path"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
)

// Rendered is the output of one target.
type Rendered struct {
	Target string
	// Root is the project-relative directory the target writes into.
	Root string
	// Files maps project-relative paths onto bytes.
	Files map[string][]byte
	// Owners maps a project-relative path onto the atom refs that produced it.
	Owners map[string][]string
	// Problems are bundle format problems (export.Problems), with the
	// project-relative path in front.
	Problems []string
	// Err is set when the target could not be rendered at all.
	Err error
	// MissingVars maps `${project.key}` keys without a value onto the
	// atoms referencing them.
	MissingVars map[string][]string
}

// TargetRoot is where a target writes inside the project: the workspace
// layout at the root, a plugin under `.aes/plugins/<name>`.
func TargetRoot(target, name string) string {
	if export.NormalizeTarget(target) == export.TargetCursorPlugin {
		return path.Join(Dir, "plugins", catalog.PluginName(name))
	}
	return ""
}

// Render renders the resolution for every target of the manifest and
// substitutes project variables.
func Render(m Manifest, name string, res Resolution) []Rendered {
	snap := res.Snapshot(name, "Harness rendered by aes for "+name)
	var out []Rendered
	for _, target := range m.EffectiveTargets() {
		out = append(out, renderTarget(m, name, target, snap))
	}
	return out
}

func renderTarget(m Manifest, name, target string, snap catalog.Snapshot) Rendered {
	// ${project.name} defaults to the project name.
	vars := map[string]string{"name": name}
	for k, v := range m.Variables {
		vars[k] = v
	}
	r := Rendered{Target: target, Root: TargetRoot(target, name), Files: map[string][]byte{}, Owners: map[string][]string{}, MissingVars: map[string][]string{}}
	bundle, err := export.RenderUnchecked(target, snap)
	if err != nil {
		r.Err = err
		return r
	}
	owners := map[string][]string{}
	if raw, ok := bundle[export.LockFile]; ok {
		var lock struct {
			Atoms []struct {
				Kind     string   `json:"kind"`
				Name     string   `json:"name"`
				Role     string   `json:"role"`
				ChangeID string   `json:"change_id"`
				Files    []string `json:"files"`
			} `json:"atoms"`
		}
		if json.Unmarshal(raw, &lock) == nil {
			for _, a := range lock.Atoms {
				ref := refOf(snap, a.Name)
				for _, f := range a.Files {
					owners[f] = appendUnique(owners[f], ref)
				}
			}
		}
		delete(bundle, export.LockFile)
	}

	for p, raw := range bundle {
		text, missing := catalog.SubstituteProjectVariables(string(raw), vars)
		for _, key := range missing {
			for _, ref := range owners[p] {
				r.MissingVars[key] = appendUnique(r.MissingVars[key], ref)
			}
			if len(owners[p]) == 0 {
				r.MissingVars[key] = appendUnique(r.MissingVars[key], p)
			}
		}
		bundle[p] = []byte(text)
	}

	for _, prob := range export.Problems(target, bundle) {
		r.Problems = append(r.Problems, path.Join(r.Root, prob))
	}
	for p, raw := range bundle {
		full := path.Join(r.Root, p)
		r.Files[full] = raw
		if o := owners[p]; len(o) > 0 {
			r.Owners[full] = o
		}
	}
	return r
}

// refOf finds the `kind:name` of a snapshot atom by artifact name.
func refOf(snap catalog.Snapshot, name string) string {
	for _, a := range snap.Atoms {
		if a.Artifact.Name == name {
			kind := a.Pin.Kind
			if a.IsOpenSpecDocument() {
				kind = catalog.KindOpenSpecDocument
			}
			return kind + ":" + name
		}
	}
	return name
}

// Paths returns the sorted file paths of all targets.
func Paths(rendered []Rendered) []string {
	var out []string
	for _, r := range rendered {
		for p := range r.Files {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// FilesOf lists the project-relative files an atom rendered across targets.
func FilesOf(rendered []Rendered, ref string) []string {
	var out []string
	for _, r := range rendered {
		for p, owners := range r.Owners {
			for _, o := range owners {
				if o == ref {
					out = append(out, p)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func trimRoot(root, p string) string {
	if root == "" {
		return p
	}
	return strings.TrimPrefix(strings.TrimPrefix(p, root), "/")
}
