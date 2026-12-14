package catalog

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/aes-platform/aes/internal/repository"
)

// Release errors.
var (
	ErrReleaseNotFound = errors.New("release not found")
	ErrReleaseExists   = errors.New("release already exists")
	ErrNoChanges       = errors.New("nothing changed since the previous release")
	ErrIncludeCycle    = errors.New("include cycle")
	ErrPathCollision   = errors.New("two atoms render to the same path")
)

// ReleaseAtom is one frozen member of a release.
type ReleaseAtom struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	ArtifactID string `json:"artifact_id"`
	Revision   string `json:"revision"`
	// Label is the display label of the revision (the old semver string).
	Label string `json:"label,omitempty"`
	Alias string `json:"alias,omitempty"`
	// PinRole is the delivery role of the pin (`agents-md`).
	PinRole string `json:"pin_role,omitempty"`
	// Via names the included release the atom came from, empty for own pins.
	Via string `json:"via,omitempty"`
	// OpenSpec document placement.
	ChangeID   string `json:"change_id,omitempty"`
	DocRole    string `json:"doc_role,omitempty"`
	Capability string `json:"capability,omitempty"`
}

// Ref renders the atom as `kind:name`.
func (a ReleaseAtom) Ref() string { return a.Kind + ":" + a.Name }

// ReleaseInclude records one release pulled in, directly or transitively.
type ReleaseInclude struct {
	Package string `json:"package"`
	Range   string `json:"range,omitempty"`
	Version string `json:"version"`
	// Path is the include chain from this release, e.g. `b@2.0.0 → c@1.1.0`.
	Path string `json:"path"`
}

// Release is an immutable, flattened, revision-pinned package version.
type Release struct {
	ID        string           `json:"id"`
	Package   string           `json:"package"`
	PackageID string           `json:"package_id"`
	Version   string           `json:"version"`
	Digest    string           `json:"digest"`
	Notes     string           `json:"notes,omitempty"`
	Actor     string           `json:"actor,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
	Atoms     []ReleaseAtom    `json:"atoms"`
	Includes  []ReleaseInclude `json:"includes,omitempty"`
}

// Label renders `package@version`.
func (r Release) Label() string { return r.Package + "@" + r.Version }

// includesPackage returns the include chain that reaches name, if any.
func (r Release) includesPackage(name string) string {
	if r.Package == name {
		return r.Label()
	}
	for _, inc := range r.Includes {
		if inc.Package == name {
			return r.Label() + " → " + inc.Path
		}
	}
	return ""
}

// ReleaseReader finds published releases.
type ReleaseReader interface {
	// Match returns the newest release of pkg satisfying the range.
	Match(ctx context.Context, pkg, rng string) (Release, error)
}

func rangeLabel(r string) string {
	if strings.TrimSpace(r) == "" {
		return "latest"
	}
	return r
}

// LoadRelease turns a release back into resolved atoms by reading each
// frozen revision.
func LoadRelease(ctx context.Context, store Store, rel Release) ([]ResolvedAtom, error) {
	out := make([]ResolvedAtom, 0, len(rel.Atoms))
	for _, ra := range rel.Atoms {
		art, err := store.Get(ctx, ra.ArtifactID)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ra.Ref(), err)
		}
		rev, err := revisionOf(ctx, store, art, ra.Revision)
		if err != nil {
			return nil, err
		}
		via := ra.Via
		if via == "" {
			via = rel.Label()
		}
		out = append(out, ResolvedAtom{
			Pin:        PackagePin{Kind: ra.Kind, ID: ra.Name, Revision: ra.Revision, Alias: ra.Alias, Role: ra.PinRole},
			Artifact:   rev,
			ChangeID:   ra.ChangeID,
			Role:       ra.DocRole,
			Capability: ra.Capability,
			Via:        via,
		})
	}
	return out, nil
}

// FreezeAtoms converts resolved atoms into release atoms and rejects two
// distinct artifacts that would render to the same bundle path.
func FreezeAtoms(atoms []ResolvedAtom) ([]ReleaseAtom, error) {
	out := make([]ReleaseAtom, 0, len(atoms))
	owner := map[string]string{}
	for _, a := range atoms {
		kind := a.Pin.Kind
		if a.IsOpenSpecDocument() {
			kind = KindOpenSpecDocument
		}
		ra := ReleaseAtom{
			Kind:       kind,
			Name:       a.Artifact.Name,
			ArtifactID: a.Artifact.ID,
			Revision:   a.Artifact.ContentHash,
			Label:      a.Artifact.Version,
			Alias:      a.Pin.Alias,
			PinRole:    a.Pin.Role,
			Via:        a.Via,
			ChangeID:   a.ChangeID,
			DocRole:    a.Role,
			Capability: a.Capability,
		}
		key := ExportKey(ra)
		if prev, ok := owner[key]; ok && prev != ra.Ref() {
			return nil, fmt.Errorf("%w: %s and %s both render as %s", ErrPathCollision, prev, ra.Ref(), key)
		}
		owner[key] = ra.Ref()
		out = append(out, ra)
	}
	return out, nil
}

// ExportKey is the target-independent bundle slot of an atom.
func ExportKey(a ReleaseAtom) string {
	if a.ChangeID != "" && a.DocRole != "" {
		return path.Join("openspec", a.ChangeID, a.DocRole, a.Capability)
	}
	if a.PinRole == PinRoleAgentsMD {
		return AgentsMDFile
	}
	name := a.Alias
	if name == "" {
		name = Slug(a.Name)
	}
	return a.Kind + "/" + name
}

// ReleaseDigest hashes the frozen atoms of a release, independent of order.
func ReleaseDigest(pkg, version string, atoms []ReleaseAtom) string {
	lines := make([]string, 0, len(atoms))
	for _, a := range atoms {
		lines = append(lines, strings.Join([]string{a.Ref(), a.Revision, a.Alias, a.PinRole, a.ChangeID, a.DocRole, a.Capability}, "|"))
	}
	sort.Strings(lines)
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "release:%s@%s\n", pkg, version)
	for _, l := range lines {
		h.Write([]byte(l + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// SuggestBump compares two atom sets: a removed atom or a changed export
// slot is major, an added atom is minor, only changed revisions is patch.
// It returns "" when nothing changed.
func SuggestBump(prev, next []ReleaseAtom) string {
	key := func(a ReleaseAtom) string { return a.ArtifactID + "|" + a.DocRole }
	before := map[string]ReleaseAtom{}
	for _, a := range prev {
		before[key(a)] = a
	}
	added, changed := false, false
	seen := map[string]bool{}
	for _, a := range next {
		k := key(a)
		seen[k] = true
		old, ok := before[k]
		switch {
		case !ok:
			added = true
		case ExportKey(old) != ExportKey(a):
			return "major"
		case old.Revision != a.Revision:
			changed = true
		}
	}
	for k := range before {
		if !seen[k] {
			return "major"
		}
	}
	switch {
	case added:
		return "minor"
	case changed:
		return "patch"
	}
	return ""
}

// ReleaseStore persists releases in Postgres.
type ReleaseStore struct{ db *sql.DB }

// NewReleaseStore wraps a database handle.
func NewReleaseStore(db *sql.DB) *ReleaseStore { return &ReleaseStore{db: db} }

const releaseColumns = `r.id, a.name, r.package_id, r.version, r.digest, r.notes, r.actor, r.created_at, r.atoms, r.includes`

func scanRelease(row interface{ Scan(...any) error }) (Release, error) {
	var r Release
	var atoms, includes []byte
	if err := row.Scan(&r.ID, &r.Package, &r.PackageID, &r.Version, &r.Digest, &r.Notes, &r.Actor, &r.CreatedAt, &atoms, &includes); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Release{}, ErrReleaseNotFound
		}
		return Release{}, fmt.Errorf("scan release: %w", err)
	}
	if err := json.Unmarshal(atoms, &r.Atoms); err != nil {
		return Release{}, fmt.Errorf("release atoms: %w", err)
	}
	if err := json.Unmarshal(includes, &r.Includes); err != nil {
		return Release{}, fmt.Errorf("release includes: %w", err)
	}
	return r, nil
}

// List returns every release of a package, newest version first.
func (s *ReleaseStore) List(ctx context.Context, pkg string) ([]Release, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+releaseColumns+`
		FROM package_releases r JOIN artifacts a ON a.id = r.package_id
		WHERE a.name = $1`, pkg)
	if err != nil {
		return nil, fmt.Errorf("list releases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Release
	for rows.Next() {
		r, err := scanRelease(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	SortReleases(out)
	return out, nil
}

// SortReleases orders releases newest version first.
func SortReleases(rels []Release) {
	sort.SliceStable(rels, func(i, j int) bool {
		vi, ei := ParseSemver(rels[i].Version)
		vj, ej := ParseSemver(rels[j].Version)
		if ei != nil || ej != nil {
			return rels[i].CreatedAt.After(rels[j].CreatedAt)
		}
		return vj.Less(vi)
	})
}

// Get returns one release.
func (s *ReleaseStore) Get(ctx context.Context, pkg, version string) (Release, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+releaseColumns+`
		FROM package_releases r JOIN artifacts a ON a.id = r.package_id
		WHERE a.name = $1 AND r.version = $2`, pkg, version)
	r, err := scanRelease(row)
	if errors.Is(err, ErrReleaseNotFound) {
		return Release{}, fmt.Errorf("%w: %s@%s", ErrReleaseNotFound, pkg, version)
	}
	return r, err
}

// Match returns the newest release satisfying the range.
func (s *ReleaseStore) Match(ctx context.Context, pkg, rng string) (Release, error) {
	rels, err := s.List(ctx, pkg)
	if err != nil {
		return Release{}, err
	}
	return MatchRelease(rels, pkg, rng)
}

// MatchRelease picks the newest release satisfying rng from rels.
func MatchRelease(rels []Release, pkg, rng string) (Release, error) {
	r, err := ParseRange(rng)
	if err != nil {
		return Release{}, err
	}
	versions := make([]string, 0, len(rels))
	for _, rel := range rels {
		versions = append(versions, rel.Version)
	}
	best, ok := r.Best(versions)
	if !ok {
		return Release{}, fmt.Errorf("%w: no release of %s matches %s", ErrReleaseNotFound, pkg, r)
	}
	for _, rel := range rels {
		if rel.Version == best {
			return rel, nil
		}
	}
	return Release{}, fmt.Errorf("%w: %s@%s", ErrReleaseNotFound, pkg, best)
}

// PublishRequest asks for a new release of a package.
type PublishRequest struct {
	// Version is explicit; empty applies Bump (or the suggested bump).
	Version string
	// Bump is major|minor|patch; empty uses the suggestion.
	Bump  string
	Notes string
	Actor string
}

// PublishPlan is what a publish would write; Preview returns it without
// writing.
type PublishPlan struct {
	Release   Release `json:"release"`
	Previous  string  `json:"previous,omitempty"`
	Suggested string  `json:"suggested_bump,omitempty"`
}

// Plan resolves a package draft into the release it would publish.
func (s *ReleaseStore) Plan(ctx context.Context, store Store, pkg repository.Artifact, req PublishRequest) (PublishPlan, error) {
	if pkg.Type != repository.TypePackage {
		return PublishPlan{}, fmt.Errorf("%w: %s is %q", ErrNotPackage, pkg.Name, pkg.Type)
	}
	content, err := ParsePackageContent(pkg.Content)
	if err != nil {
		return PublishPlan{}, fmt.Errorf("package %s: %w", pkg.Name, err)
	}
	resolved, err := ResolvePackage(ctx, store, pkg, ResolveOptions{Releases: s})
	if err != nil {
		return PublishPlan{}, err
	}
	atoms, err := FreezeAtoms(resolved)
	if err != nil {
		return PublishPlan{}, err
	}

	var includes []ReleaseInclude
	for _, inc := range content.Includes {
		rel, err := s.Match(ctx, inc.Package, inc.Version)
		if err != nil {
			return PublishPlan{}, err
		}
		includes = append(includes, ReleaseInclude{Package: rel.Package, Range: rangeLabel(inc.Version), Version: rel.Version, Path: rel.Label()})
		for _, nested := range rel.Includes {
			includes = append(includes, ReleaseInclude{Package: nested.Package, Range: nested.Range, Version: nested.Version, Path: rel.Label() + " → " + nested.Path})
		}
	}

	prevs, err := s.List(ctx, pkg.Name)
	if err != nil {
		return PublishPlan{}, err
	}
	plan := PublishPlan{}
	version := strings.TrimSpace(req.Version)
	if len(prevs) > 0 {
		prev := prevs[0]
		plan.Previous = prev.Version
		plan.Suggested = SuggestBump(prev.Atoms, atoms)
		if version == "" {
			if plan.Suggested == "" && req.Bump == "" {
				return plan, fmt.Errorf("%w (%s)", ErrNoChanges, prev.Label())
			}
			bump := req.Bump
			if bump == "" {
				bump = plan.Suggested
			}
			pv, err := ParseSemver(prev.Version)
			if err != nil {
				return plan, err
			}
			version = pv.Bump(bump).String()
		}
	} else if version == "" {
		version = "1.0.0"
	}
	if _, err := ParseSemver(version); err != nil {
		return plan, err
	}
	for _, p := range prevs {
		if p.Version == version {
			return plan, fmt.Errorf("%w: %s@%s", ErrReleaseExists, pkg.Name, version)
		}
	}
	plan.Release = Release{
		Package:   pkg.Name,
		PackageID: pkg.ID,
		Version:   version,
		Digest:    ReleaseDigest(pkg.Name, version, atoms),
		Notes:     req.Notes,
		Actor:     req.Actor,
		Atoms:     atoms,
		Includes:  includes,
	}
	return plan, nil
}

// Publish plans and stores a release.
func (s *ReleaseStore) Publish(ctx context.Context, store Store, pkg repository.Artifact, req PublishRequest) (PublishPlan, error) {
	plan, err := s.Plan(ctx, store, pkg, req)
	if err != nil {
		return plan, err
	}
	rel := plan.Release
	atoms, err := json.Marshal(rel.Atoms)
	if err != nil {
		return plan, err
	}
	if rel.Includes == nil {
		rel.Includes = []ReleaseInclude{}
	}
	includes, err := json.Marshal(rel.Includes)
	if err != nil {
		return plan, err
	}
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO package_releases (package_id, version, digest, atoms, includes, notes, actor)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (package_id, version) DO NOTHING
		RETURNING id, created_at`,
		rel.PackageID, rel.Version, rel.Digest, atoms, includes, rel.Notes, rel.Actor)
	if err := row.Scan(&rel.ID, &rel.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return plan, fmt.Errorf("%w: %s", ErrReleaseExists, rel.Label())
		}
		return plan, fmt.Errorf("insert release: %w", err)
	}
	plan.Release = rel
	return plan, nil
}
