package project

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/aes-platform/aes/internal/catalog"
)

// LockVersion is the lock format written by this package.
const LockVersion = 2

// Lock is `.aes/lock.json`: exactly what the project got.
type Lock struct {
	LockVersion int    `json:"lock_version"`
	Registry    string `json:"registry"`
	// ManifestDigest is the sha256 of project.yaml when the lock was
	// written, so a stale lock is detected without resolving.
	ManifestDigest string            `json:"manifest_digest"`
	GeneratedAt    time.Time         `json:"generated_at"`
	Packages       map[string]string `json:"packages"`
	Atoms          []LockAtom        `json:"atoms"`
	Targets        []string          `json:"targets"`
	// Files maps every rendered file (project-relative) onto its sha256.
	Files map[string]string `json:"files"`
}

// LockAtom is a frozen atom and the files it rendered.
type LockAtom struct {
	catalog.ReleaseAtom
	// Source is the manifest source that brought the atom in.
	Source string   `json:"source"`
	Files  []string `json:"files"`
}

// FileDigest hashes file bytes the way the lock records them.
func FileDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// LoadLock reads `.aes/lock.json`; ok is false when there is none.
func LoadLock(dir string) (Lock, bool, error) {
	raw, err := os.ReadFile(filepath.Join(dir, LockFile))
	if errors.Is(err, os.ErrNotExist) {
		return Lock{}, false, nil
	}
	if err != nil {
		return Lock{}, false, err
	}
	var l Lock
	if err := json.Unmarshal(raw, &l); err != nil {
		return Lock{}, false, fmt.Errorf("parse %s: %w", LockFile, err)
	}
	if l.LockVersion != LockVersion {
		return Lock{}, false, fmt.Errorf("%s: lock_version %d, want %d", LockFile, l.LockVersion, LockVersion)
	}
	return l, true, nil
}

// MarshalLock renders the lock as stable, indented JSON.
func MarshalLock(l Lock) ([]byte, error) {
	sort.SliceStable(l.Atoms, func(i, j int) bool { return l.Atoms[i].Ref() < l.Atoms[j].Ref() })
	raw, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// SaveLock writes `.aes/lock.json`.
func SaveLock(dir string, l Lock) error {
	raw, err := MarshalLock(l)
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(dir, LockFile), raw)
}

// Atom returns the lock entry for a ref.
func (l Lock) Atom(ref string) (LockAtom, bool) {
	for _, a := range l.Atoms {
		if a.Ref() == ref {
			return a, true
		}
	}
	return LockAtom{}, false
}

// Owner returns the atom that rendered a file.
func (l Lock) Owner(file string) (LockAtom, bool) {
	for _, a := range l.Atoms {
		for _, f := range a.Files {
			if f == file {
				return a, true
			}
		}
	}
	return LockAtom{}, false
}

// AtomChange describes how an atom moved between two locks.
type AtomChange struct {
	Ref    string `json:"ref"`
	Change string `json:"change"` // added | removed | updated
	From   string `json:"from,omitempty"`
	To     string `json:"to,omitempty"`
	Via    string `json:"via,omitempty"`
}

// PackageChange describes a package version move.
type PackageChange struct {
	Package string `json:"package"`
	From    string `json:"from,omitempty"`
	To      string `json:"to,omitempty"`
}

// Compare lists atom and package changes from prev to next.
func Compare(prev, next Lock) ([]PackageChange, []AtomChange) {
	var pkgs []PackageChange
	names := map[string]bool{}
	for n := range prev.Packages {
		names[n] = true
	}
	for n := range next.Packages {
		names[n] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	for _, n := range sorted {
		if prev.Packages[n] != next.Packages[n] {
			pkgs = append(pkgs, PackageChange{Package: n, From: prev.Packages[n], To: next.Packages[n]})
		}
	}

	key := func(a LockAtom) string { return a.Ref() + "|" + a.DocRole + "|" + a.Capability }
	before := map[string]LockAtom{}
	for _, a := range prev.Atoms {
		before[key(a)] = a
	}
	var atoms []AtomChange
	seen := map[string]bool{}
	for _, a := range next.Atoms {
		k := key(a)
		seen[k] = true
		old, ok := before[k]
		switch {
		case !ok:
			atoms = append(atoms, AtomChange{Ref: a.Ref(), Change: "added", To: catalog.ShortHash(a.Revision), Via: a.Source})
		case old.Revision != a.Revision:
			atoms = append(atoms, AtomChange{Ref: a.Ref(), Change: "updated", From: catalog.ShortHash(old.Revision), To: catalog.ShortHash(a.Revision), Via: a.Source})
		}
	}
	for _, a := range prev.Atoms {
		if !seen[key(a)] {
			atoms = append(atoms, AtomChange{Ref: a.Ref(), Change: "removed", From: catalog.ShortHash(a.Revision), Via: a.Source})
		}
	}
	sort.SliceStable(atoms, func(i, j int) bool { return atoms[i].Ref < atoms[j].Ref })
	return pkgs, atoms
}
