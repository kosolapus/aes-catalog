package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/repository"
)

// Snapshot is a resolved package ready to be rendered for an export target.
// Digest is content-addressed over the resolved atoms, so the same package
// version always yields the same bundle identity.
type Snapshot struct {
	Name      string
	Version   string
	Digest    string
	Changelog string
	Atoms     []ResolvedAtom
}

// NewSnapshot pairs a package artifact with its resolved atoms.
func NewSnapshot(pkg repository.Artifact, atoms []ResolvedAtom) Snapshot {
	snap := Snapshot{Name: pkg.Name, Version: pkg.Version, Atoms: atoms}
	if content, err := Decode[PackageContent](pkg.Content); err == nil {
		snap.Changelog = content.Changelog
	}
	snap.Digest = Digest(pkg, atoms)
	return snap
}

// Digest hashes the package identity together with the content hash of every
// resolved atom, independent of pin order.
func Digest(pkg repository.Artifact, atoms []ResolvedAtom) string {
	lines := make([]string, 0, len(atoms))
	for _, a := range atoms {
		lines = append(lines, fmt.Sprintf("%s:%s@%s:%s:%s",
			a.Artifact.Type, a.Artifact.Name, a.Artifact.Version, a.Role, a.Artifact.ContentHash))
	}
	sort.Strings(lines)
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "package:%s@%s\n", pkg.Name, pkg.Version)
	for _, l := range lines {
		h.Write([]byte(l + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ByType returns the atoms of one artifact type, excluding OpenSpec
// documents, which are addressed by change and role instead.
func (s Snapshot) ByType(t repository.Type) []ResolvedAtom {
	var out []ResolvedAtom
	for _, a := range s.Atoms {
		if a.Artifact.Type == t && !a.IsOpenSpecDocument() {
			out = append(out, a)
		}
	}
	return out
}

// OpenSpecDocuments returns the atoms expanded out of openspec_change pins.
func (s Snapshot) OpenSpecDocuments() []ResolvedAtom {
	var out []ResolvedAtom
	for _, a := range s.Atoms {
		if a.IsOpenSpecDocument() {
			out = append(out, a)
		}
	}
	return out
}

// slugUnsafe keeps underscores so federated tool names such as
// `source__tool` survive as a single path segment.
var slugUnsafe = regexp.MustCompile(`[^a-z0-9._-]+`)

// Slug normalizes an artifact name into a single safe path segment.
func Slug(name string) string {
	s := slugUnsafe.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-")
	s = strings.Trim(s, "-.")
	if s == "" {
		return "unnamed"
	}
	return s
}
