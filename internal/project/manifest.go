// Package project is the consumer side of the AES registry: a project
// describes the harness it wants in `.aes/project.yaml`, resolves it against
// the registry into `.aes/lock.json`, renders the files its harness reads,
// and checks the result. AES stores nothing about projects; everything here
// runs in the project (the `aes` CLI) or statelessly on the server (MCP
// `project_check`).
package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
)

// Paths inside a project.
const (
	Dir          = ".aes"
	ManifestFile = ".aes/project.yaml"
	LockFile     = ".aes/lock.json"
)

// DefaultBudget is the always-on token threshold when the manifest sets none.
const DefaultBudget = 8000

// Manifest is `.aes/project.yaml`.
type Manifest struct {
	// Name identifies the project in rendered plugin manifests.
	Name     string `yaml:"name,omitempty" json:"name,omitempty"`
	Registry string `yaml:"registry" json:"registry"`
	// Targets are harness layouts to render: cursor (workspace .cursor/)
	// and cursor-plugin.
	Targets      []string          `yaml:"targets,omitempty" json:"targets,omitempty"`
	Sources      []Source          `yaml:"sources" json:"sources"`
	Exclude      []string          `yaml:"exclude,omitempty" json:"exclude,omitempty"`
	Alias        map[string]string `yaml:"alias,omitempty" json:"alias,omitempty"`
	Variables    map[string]string `yaml:"variables,omitempty" json:"variables,omitempty"`
	Environment  Environment       `yaml:"environment,omitempty" json:"environment,omitempty"`
	Requirements []Requirement     `yaml:"requirements,omitempty" json:"requirements,omitempty"`
	Waivers      []Waiver          `yaml:"waivers,omitempty" json:"waivers,omitempty"`
	Budget       Budget            `yaml:"budget,omitempty" json:"budget,omitempty"`
}

// Source is one thing the project pulls: a package release range or a
// single atom (latest published, or a frozen revision).
type Source struct {
	Package  string `yaml:"package,omitempty" json:"package,omitempty"`
	Version  string `yaml:"version,omitempty" json:"version,omitempty"`
	Atom     string `yaml:"atom,omitempty" json:"atom,omitempty"`
	Revision string `yaml:"revision,omitempty" json:"revision,omitempty"`
}

// Label renders the source for messages.
func (s Source) Label() string {
	if s.Package != "" {
		v := s.Version
		if v == "" {
			v = "latest"
		}
		return s.Package + "@" + v
	}
	if s.Revision != "" {
		return s.Atom + "@" + s.Revision
	}
	return s.Atom
}

// Environment is what the project offers to atoms.
type Environment struct {
	MCP []string `yaml:"mcp,omitempty" json:"mcp,omitempty"`
	Env []string `yaml:"env,omitempty" json:"env,omitempty"`
}

// Requirement is something the project needs its harness to cover.
type Requirement struct {
	ID    string   `yaml:"id" json:"id"`
	Text  string   `yaml:"text" json:"text"`
	Needs []string `yaml:"needs,omitempty" json:"needs,omitempty"`
}

// Waiver accepts a finding with a reason, optionally until a date
// (YYYY-MM-DD). Finding is a finding id, optionally `id@kind:name`.
type Waiver struct {
	Finding string `yaml:"finding" json:"finding"`
	Reason  string `yaml:"reason" json:"reason"`
	Until   string `yaml:"until,omitempty" json:"until,omitempty"`
}

// Budget overrides check thresholds.
type Budget struct {
	AlwaysOn int `yaml:"always_on,omitempty" json:"always_on,omitempty"`
}

// AlwaysOnLimit returns the effective always-on token threshold.
func (m Manifest) AlwaysOnLimit() int {
	if m.Budget.AlwaysOn > 0 {
		return m.Budget.AlwaysOn
	}
	return DefaultBudget
}

// EffectiveTargets returns the targets, defaulting to the workspace layout.
func (m Manifest) EffectiveTargets() []string {
	if len(m.Targets) == 0 {
		return []string{export.TargetCursor}
	}
	out := make([]string, 0, len(m.Targets))
	for _, t := range m.Targets {
		out = append(out, export.NormalizeTarget(t))
	}
	return out
}

// ProjectName returns the name used for rendered manifests.
func (m Manifest) ProjectName(dir string) string {
	if m.Name != "" {
		return m.Name
	}
	if dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			return catalog.PluginName(filepath.Base(abs))
		}
	}
	return "project"
}

// ParseManifest reads and validates YAML.
func ParseManifest(raw []byte) (Manifest, error) {
	var m Manifest
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("parse %s: %w", ManifestFile, err)
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// Validate checks the manifest is coherent.
func (m Manifest) Validate() error {
	var problems []string
	for i, s := range m.Sources {
		switch {
		case s.Package != "" && s.Atom != "":
			problems = append(problems, fmt.Sprintf("sources[%d]: set package or atom, not both", i))
		case s.Package == "" && s.Atom == "":
			problems = append(problems, fmt.Sprintf("sources[%d]: package or atom is required", i))
		case s.Package != "":
			if _, err := catalog.ParseRange(s.Version); err != nil {
				problems = append(problems, fmt.Sprintf("sources[%d]: %v", i, err))
			}
			if s.Revision != "" {
				problems = append(problems, fmt.Sprintf("sources[%d]: revision applies to atoms only", i))
			}
		default:
			if _, err := ParseRef(s.Atom); err != nil {
				problems = append(problems, fmt.Sprintf("sources[%d]: %v", i, err))
			}
			if s.Revision != "" && !catalog.IsRevision(s.Revision) {
				problems = append(problems, fmt.Sprintf("sources[%d]: revision %q must be a hex hash prefix", i, s.Revision))
			}
		}
	}
	for _, t := range m.Targets {
		if c := export.Compat(t); !c.Supported {
			problems = append(problems, fmt.Sprintf("target %q: %s", t, c.Reason))
		}
	}
	for i, w := range m.Waivers {
		if strings.TrimSpace(w.Finding) == "" {
			problems = append(problems, fmt.Sprintf("waivers[%d]: finding is required", i))
		}
		if strings.TrimSpace(w.Reason) == "" {
			problems = append(problems, fmt.Sprintf("waivers[%d] (%s): a reason is required", i, w.Finding))
		}
	}
	seen := map[string]bool{}
	for i, r := range m.Requirements {
		if r.ID == "" {
			problems = append(problems, fmt.Sprintf("requirements[%d]: id is required", i))
		} else if seen[r.ID] {
			problems = append(problems, fmt.Sprintf("requirements: %s listed twice", r.ID))
		}
		seen[r.ID] = true
	}
	if len(problems) > 0 {
		return fmt.Errorf("invalid %s: %s", ManifestFile, strings.Join(problems, "; "))
	}
	return nil
}

// Marshal renders the manifest as YAML.
func (m Manifest) Marshal() ([]byte, error) {
	return yaml.Marshal(m)
}

// LoadManifest reads `.aes/project.yaml` under dir.
func LoadManifest(dir string) (Manifest, error) {
	raw, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if errors.Is(err, os.ErrNotExist) {
		return Manifest{}, fmt.Errorf("%s not found in %s: run `aes init`", ManifestFile, dir)
	}
	if err != nil {
		return Manifest{}, err
	}
	return ParseManifest(raw)
}

// SaveManifest writes `.aes/project.yaml` under dir.
func SaveManifest(dir string, m Manifest) error {
	raw, err := m.Marshal()
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(dir, ManifestFile), raw)
}

// AddSource appends a source unless the same package or atom is already
// listed, in which case its version or revision is updated.
func (m *Manifest) AddSource(s Source) bool {
	for i, have := range m.Sources {
		if (s.Package != "" && have.Package == s.Package) || (s.Atom != "" && have.Atom == s.Atom) {
			m.Sources[i] = s
			return false
		}
	}
	m.Sources = append(m.Sources, s)
	return true
}

// RemoveSource drops a package or atom source by name. It returns false
// when nothing matched.
func (m *Manifest) RemoveSource(name string) bool {
	for i, s := range m.Sources {
		if s.Package == name || s.Atom == name {
			m.Sources = append(m.Sources[:i], m.Sources[i+1:]...)
			return true
		}
	}
	return false
}

// Ref is `kind:name`.
type Ref struct{ Kind, Name string }

func (r Ref) String() string { return r.Kind + ":" + r.Name }

var atomKinds = map[string]bool{
	catalog.KindRule: true, catalog.KindSkill: true, catalog.KindPrompt: true,
	catalog.KindTool: true, catalog.KindOpenSpecChange: true,
}

// ParseRef reads `kind:name`.
func ParseRef(raw string) (Ref, error) {
	kind, name, ok := strings.Cut(strings.TrimSpace(raw), ":")
	if !ok || name == "" {
		return Ref{}, fmt.Errorf("atom %q: want kind:name", raw)
	}
	if !atomKinds[kind] {
		kinds := make([]string, 0, len(atomKinds))
		for k := range atomKinds {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		return Ref{}, fmt.Errorf("atom %q: kind must be one of %s", raw, strings.Join(kinds, ", "))
	}
	return Ref{Kind: kind, Name: name}, nil
}

func writeFile(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}
