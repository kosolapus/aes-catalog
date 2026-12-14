package project

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/importer"
)

// ErrCheckFailed is returned by Sync when unwaived errors block writing.
var ErrCheckFailed = errors.New("check failed")

// SyncOptions tune Sync.
type SyncOptions struct {
	// Frozen renders exactly the lock: no range resolution.
	Frozen bool
	// DryRun resolves, renders and checks without writing.
	DryRun bool
	// Force writes despite unwaived errors.
	Force bool
	Now   time.Time
}

// SyncResult reports what Sync did or would do.
type SyncResult struct {
	Lock     Lock            `json:"lock"`
	Packages []PackageChange `json:"packages,omitempty"`
	Changes  []AtomChange    `json:"changes,omitempty"`
	Report   Report          `json:"report"`
	Written  []string        `json:"written,omitempty"`
	Removed  []string        `json:"removed,omitempty"`
	DryRun   bool            `json:"dry_run,omitempty"`
}

// Plan resolves, renders and checks a project without touching disk.
func Plan(ctx context.Context, dir string, reg Registry, opt SyncOptions) (Manifest, Resolution, []Rendered, Report, Lock, error) {
	m, err := LoadManifest(dir)
	if err != nil {
		return Manifest{}, Resolution{}, nil, Report{}, Lock{}, err
	}
	prev, hasPrev, err := LoadLock(dir)
	if err != nil {
		return m, Resolution{}, nil, Report{}, Lock{}, err
	}
	var res Resolution
	if opt.Frozen {
		if !hasPrev {
			return m, Resolution{}, nil, Report{}, Lock{}, fmt.Errorf("--frozen needs %s", LockFile)
		}
		if ManifestChanged(dir, prev) {
			return m, Resolution{}, nil, Report{}, Lock{}, fmt.Errorf("%w: %s changed after %s was written; run aes sync and commit the lock", ErrLockStale, ManifestFile, LockFile)
		}
		res, err = ResolveFrozen(ctx, m, prev, reg)
	} else {
		res, err = Resolve(ctx, m, reg)
	}
	if err != nil {
		return m, Resolution{}, nil, Report{}, Lock{}, err
	}
	name := m.ProjectName(dir)
	rendered := Render(m, name, res)
	report := Check(ctx, m, res, rendered, CheckOptions{Now: opt.Now, Registry: reg})
	lock, err := buildLock(dir, m, res, rendered, opt.Now)
	return m, res, rendered, report, lock, err
}

// Sync resolves the manifest, renders the harness, checks it and, unless
// the check fails (or DryRun), writes the files and the lock. Files the
// previous lock owned and the new one does not are removed.
func Sync(ctx context.Context, dir string, reg Registry, opt SyncOptions) (SyncResult, error) {
	_, _, rendered, report, lock, err := Plan(ctx, dir, reg, opt)
	if err != nil {
		return SyncResult{}, err
	}
	prev, _, _ := LoadLock(dir)
	out := SyncResult{Lock: lock, Report: report, DryRun: opt.DryRun}
	out.Packages, out.Changes = Compare(prev, lock)
	if !report.OK() && !opt.Force {
		return out, fmt.Errorf("%w: %d error(s); fix them or add waivers in %s", ErrCheckFailed, report.Errors, ManifestFile)
	}
	if opt.DryRun {
		return out, nil
	}
	for _, r := range rendered {
		for _, p := range sortedKeys(r.Files) {
			if cur, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p))); err == nil && string(cur) == string(r.Files[p]) {
				continue
			}
			if err := writeFile(filepath.Join(dir, filepath.FromSlash(p)), r.Files[p]); err != nil {
				return out, err
			}
			out.Written = append(out.Written, p)
		}
	}
	for p := range prev.Files {
		if _, still := lock.Files[p]; still {
			continue
		}
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
			return out, err
		}
		removeEmptyParents(dir, filepath.Dir(full))
		out.Removed = append(out.Removed, p)
	}
	sort.Strings(out.Removed)
	if err := SaveLock(dir, lock); err != nil {
		return out, err
	}
	return out, nil
}

func buildLock(dir string, m Manifest, res Resolution, rendered []Rendered, now time.Time) (Lock, error) {
	if now.IsZero() {
		now = time.Now()
	}
	raw, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		return Lock{}, err
	}
	sum := sha256.Sum256(raw)
	lock := Lock{
		LockVersion:    LockVersion,
		Registry:       m.Registry,
		ManifestDigest: "sha256:" + hex.EncodeToString(sum[:]),
		GeneratedAt:    now.UTC().Truncate(time.Second),
		Packages:       res.Packages,
		Targets:        m.EffectiveTargets(),
		Files:          map[string]string{},
	}
	for _, r := range rendered {
		for p, raw := range r.Files {
			lock.Files[p] = FileDigest(raw)
		}
	}
	for _, a := range res.Atoms {
		lock.Atoms = append(lock.Atoms, LockAtom{ReleaseAtom: a.ReleaseAtom, Source: a.Source, Files: FilesOf(rendered, a.Ref())})
	}
	return lock, nil
}

// ErrLockStale means a frozen run found the manifest edited after the lock.
var ErrLockStale = errors.New("lock is stale")

// ManifestChanged reports whether project.yaml changed since the lock.
func ManifestChanged(dir string, lock Lock) bool {
	raw, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		return true
	}
	sum := sha256.Sum256(raw)
	return "sha256:"+hex.EncodeToString(sum[:]) != lock.ManifestDigest
}

func removeEmptyParents(root, dir string) {
	root = filepath.Clean(root)
	for dir != root && strings.HasPrefix(dir, root) {
		if err := os.Remove(dir); err != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// FileState is one entry of Diff.
type FileState struct {
	Path  string `json:"path"`
	State string `json:"state"` // modified | missing
	Atom  string `json:"atom,omitempty"`
	// Revision is the locked revision of the owning atom.
	Revision string `json:"revision,omitempty"`
}

// Diff compares rendered files on disk with the lock, offline.
func Diff(dir string) ([]FileState, Lock, error) {
	lock, ok, err := LoadLock(dir)
	if err != nil {
		return nil, Lock{}, err
	}
	if !ok {
		return nil, Lock{}, fmt.Errorf("no %s: run `aes sync` first", LockFile)
	}
	var out []FileState
	for _, p := range sortedKeys(lock.Files) {
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		state := ""
		switch {
		case errors.Is(err, os.ErrNotExist):
			state = "missing"
		case err != nil:
			return nil, lock, err
		case FileDigest(raw) != lock.Files[p]:
			state = "modified"
		default:
			continue
		}
		fs := FileState{Path: p, State: state}
		if owner, ok := lock.Owner(p); ok {
			fs.Atom, fs.Revision = owner.Ref(), owner.Revision
		}
		out = append(out, fs)
	}
	return out, lock, nil
}

// OutdatedEntry is one source that could move.
type OutdatedEntry struct {
	Source  string `json:"source"`
	Locked  string `json:"locked"`
	Wanted  string `json:"wanted"`
	Latest  string `json:"latest"`
	Pinned  bool   `json:"pinned,omitempty"`
	Missing bool   `json:"missing,omitempty"`
}

// Outdated compares locked versions with what the registry offers.
func Outdated(ctx context.Context, dir string, reg Registry) ([]OutdatedEntry, error) {
	m, err := LoadManifest(dir)
	if err != nil {
		return nil, err
	}
	lock, _, err := LoadLock(dir)
	if err != nil {
		return nil, err
	}
	var out []OutdatedEntry
	for _, src := range m.Sources {
		if src.Package != "" {
			versions, err := reg.Versions(ctx, src.Package)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", src.Label(), err)
			}
			rng, _ := catalog.ParseRange(src.Version)
			wanted, _ := rng.Best(versions)
			latest, _ := catalog.Newest(versions)
			e := OutdatedEntry{Source: src.Package + " (" + rangeOr(src.Version) + ")", Locked: lock.Packages[src.Package], Wanted: wanted, Latest: latest}
			if e.Locked != e.Wanted || e.Locked != e.Latest {
				out = append(out, e)
			}
			continue
		}
		ref, err := ParseRef(src.Atom)
		if err != nil {
			return nil, err
		}
		a, err := reg.Atom(ctx, ref, "")
		if err != nil {
			return nil, fmt.Errorf("%s: %w", src.Label(), err)
		}
		locked := ""
		if la, ok := lock.Atom(ref.String()); ok {
			locked = la.Revision
		}
		e := OutdatedEntry{Source: src.Label(), Locked: catalog.ShortHash(locked), Wanted: catalog.ShortHash(a.Revision), Latest: catalog.ShortHash(a.Revision), Pinned: src.Revision != ""}
		if src.Revision != "" {
			e.Wanted = catalog.ShortHash(src.Revision)
		}
		if locked != a.Revision {
			out = append(out, e)
		}
	}
	return out, nil
}

// ProposeResult is one proposal sent by Propose.
type ProposeResult struct {
	Atom   string         `json:"atom"`
	Files  []string       `json:"files"`
	Result ProposalResult `json:"result"`
	Err    string         `json:"error,omitempty"`
}

// Propose turns locally edited files back into atom content and sends each
// atom to the registry as a draft revision whose parent is the locked one.
// Values of project variables are turned back into `${project.key}`.
func Propose(ctx context.Context, dir string, reg Registry, p Proposer, actor, note string) ([]ProposeResult, error) {
	changed, lock, err := Diff(dir)
	if err != nil {
		return nil, err
	}
	m, err := LoadManifest(dir)
	if err != nil {
		return nil, err
	}
	byAtom := map[string][]FileState{}
	for _, f := range changed {
		if f.State != "modified" || f.Atom == "" {
			continue
		}
		byAtom[f.Atom] = append(byAtom[f.Atom], f)
	}
	var out []ProposeResult
	for _, ref := range sortedKeys(byAtom) {
		la, _ := lock.Atom(ref)
		res := ProposeResult{Atom: ref}
		for _, f := range byAtom[ref] {
			res.Files = append(res.Files, f.Path)
		}
		content, err := atomContentFromDisk(ctx, dir, m, lock, la, reg)
		if err != nil {
			res.Err = err.Error()
			out = append(out, res)
			continue
		}
		pr, err := p.Propose(ctx, Proposal{Ref: ref, Parent: la.Revision, Content: content, Actor: actor, Note: note})
		if err != nil {
			res.Err = err.Error()
		}
		res.Result = pr
		out = append(out, res)
	}
	return out, nil
}

// atomContentFromDisk reads the files an atom rendered and parses them
// back into catalog content with the importer.
func atomContentFromDisk(ctx context.Context, dir string, m Manifest, lock Lock, la LockAtom, reg Registry) (map[string]any, error) {
	switch la.Kind {
	case catalog.KindRule, catalog.KindSkill, catalog.KindPrompt:
	default:
		return nil, fmt.Errorf("%s: only rules, skills and prompts can be proposed from files", la.Ref())
	}
	if len(la.Files) == 0 {
		return nil, fmt.Errorf("%s: no files recorded in the lock", la.Ref())
	}
	// Use the first target that rendered this atom.
	root := ""
	for _, t := range lock.Targets {
		r := TargetRoot(t, m.ProjectName(dir))
		if r == "" || strings.HasPrefix(la.Files[0], r+"/") {
			root = r
			break
		}
	}
	files := map[string][]byte{}
	for _, f := range la.Files {
		if root != "" && !strings.HasPrefix(f, root+"/") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			return nil, err
		}
		files[trimRoot(root, f)] = raw
	}
	if root != "" {
		// A plugin dir without manifest parses with the plugin layout.
		files[path.Join(".cursor-plugin", "plugin.json")] = []byte(`{"name":"propose"}`)
	}
	plan, err := importer.Parse(files, importer.Options{})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", la.Ref(), err)
	}
	for _, plug := range plan.Plugins {
		for _, it := range plug.Items {
			if it.Kind != la.Kind {
				continue
			}
			content := it.Artifact.Content
			original, err := reg.Atom(ctx, Ref{Kind: la.Kind, Name: la.Name}, la.Revision)
			if err == nil {
				restoreVariables(content, original.Artifact.Content, m.Variables)
				// Keep fields the files do not carry (contract, delivery).
				for k, v := range original.Artifact.Content {
					if _, ok := content[k]; !ok {
						content[k] = v
					}
				}
			}
			return content, nil
		}
	}
	return nil, fmt.Errorf("%s: files did not parse as a %s", la.Ref(), la.Kind)
}

// restoreVariables puts `${project.key}` back where the original content
// referenced it and the edited content carries the substituted value.
func restoreVariables(content, original map[string]any, values map[string]string) {
	body, ok := content["body"].(string)
	if !ok {
		return
	}
	origBody, _ := original["body"].(string)
	for _, key := range catalog.ProjectVariables(origBody) {
		if v := values[key]; v != "" {
			body = strings.ReplaceAll(body, v, "${project."+key+"}")
		}
	}
	content["body"] = body
}
