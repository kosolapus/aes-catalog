// Command aes manages a project's harness against the AES registry.
//
// The project owns `.aes/project.yaml` (what it wants) and `.aes/lock.json`
// (what it got). AES only stores atoms and package releases.
//
//	aes init [-registry URL] [-name NAME] [-target cursor]
//	aes add <package>[@range] | <kind:name>[@revision]
//	aes remove <package | kind:name>
//	aes sync [-frozen] [-dry-run] [-force]
//	aes outdated
//	aes check [-frozen] [-json]
//	aes diff
//	aes propose [-note TEXT]
//
// AES_REGISTRY overrides the registry URL of the manifest; AES_ACTOR names
// you in proposals (default: $USER); AES_NOW=YYYY-MM-DD previews waiver
// expiry.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/project"
)

const usage = `aes — assemble a project's agent harness from the AES registry

Usage:
  aes init [-registry URL] [-name NAME] [-target cursor|cursor-plugin]
  aes add <package>[@range] | <kind:name>[@revision]
  aes remove <package | kind:name>
  aes sync [-frozen] [-dry-run] [-force]
  aes outdated
  aes check [-frozen] [-json]
  aes diff
  aes propose [-note TEXT]

Files: .aes/project.yaml (yours), .aes/lock.json (written by sync).
Env:   AES_REGISTRY overrides the manifest registry; AES_ACTOR names you;
       AES_NOW=YYYY-MM-DD checks waivers as of that date.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	ui := newUI(os.Stdout)
	cmd, args := os.Args[1], os.Args[2:]
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var err error
	switch cmd {
	case "init":
		err = runInit(ui, args)
	case "add":
		err = runAdd(ctx, ui, args)
	case "remove", "rm":
		err = runRemove(ui, args)
	case "sync":
		err = runSync(ctx, ui, args)
	case "outdated":
		err = runOutdated(ctx, ui)
	case "check":
		err = runCheck(ctx, ui, args)
	case "diff":
		err = runDiff(ui)
	case "propose":
		err = runPropose(ctx, ui, args)
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		var exit exitCode
		if errors.As(err, &exit) {
			os.Exit(int(exit))
		}
		ui.errorf("%v", err)
		os.Exit(1)
	}
}

// exitCode ends the process with a status after output was already printed.
type exitCode int

func (e exitCode) Error() string { return fmt.Sprintf("exit %d", int(e)) }

func registry(m project.Manifest) (*project.Client, error) {
	base := os.Getenv("AES_REGISTRY")
	if base == "" {
		base = m.Registry
	}
	if base == "" {
		return nil, errors.New("no registry: set `registry:` in .aes/project.yaml or AES_REGISTRY")
	}
	return project.NewClient(base, actor()), nil
}

// now is the check clock; AES_NOW=YYYY-MM-DD shifts it to preview waiver
// expiry before it happens.
func now() time.Time {
	if v := os.Getenv("AES_NOW"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			return t
		}
	}
	return time.Now()
}

func actor() string {
	if a := os.Getenv("AES_ACTOR"); a != "" {
		return a
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return "aes-cli"
}

func runInit(ui *ui, args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	reg := fs.String("registry", envOr("AES_REGISTRY", "http://localhost:8182/api/v1"), "registry API root")
	name := fs.String("name", "", "project name (default: directory name)")
	target := fs.String("target", "cursor", "harness target: cursor | cursor-plugin")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if _, err := project.LoadManifest("."); err == nil {
		return fmt.Errorf("%s already exists", project.ManifestFile)
	}
	m := project.Manifest{Name: *name, Registry: *reg, Targets: []string{*target}, Sources: []project.Source{},
		Variables: map[string]string{"stack": ""}}
	if err := project.SaveManifest(".", m); err != nil {
		return err
	}
	ui.ok("created %s (registry %s, target %s)", project.ManifestFile, *reg, *target)
	ui.hint("next: aes add <package>@<range>   then   aes sync")
	return nil
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func runAdd(ctx context.Context, ui *ui, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: aes add <package>[@range] | <kind:name>[@revision]")
	}
	m, err := project.LoadManifest(".")
	if err != nil {
		return err
	}
	reg, err := registry(m)
	if err != nil {
		return err
	}
	name, at, _ := strings.Cut(args[0], "@")
	var src project.Source
	if strings.Contains(name, ":") {
		ref, err := project.ParseRef(name)
		if err != nil {
			return err
		}
		a, err := reg.Atom(ctx, ref, at)
		if err != nil {
			return err
		}
		src = project.Source{Atom: ref.String(), Revision: at}
		ui.ok("%s → revision %s (%s)", ref, catalog.ShortHash(a.Revision), a.Status)
	} else {
		versions, err := reg.Versions(ctx, name)
		if err != nil {
			return err
		}
		rng := at
		if rng == "" {
			newest, ok := catalog.Newest(versions)
			if !ok {
				return fmt.Errorf("%s has no releases yet", name)
			}
			v, _ := catalog.ParseSemver(newest)
			rng = fmt.Sprintf("^%d.%d", v.Major, v.Minor)
		}
		r, err := catalog.ParseRange(rng)
		if err != nil {
			return err
		}
		best, ok := r.Best(versions)
		if !ok {
			return fmt.Errorf("no release of %s matches %s (have %s)", name, rng, strings.Join(versions, ", "))
		}
		src = project.Source{Package: name, Version: rng}
		ui.ok("%s %s → %s", name, rng, best)
	}
	added := m.AddSource(src)
	if err := project.SaveManifest(".", m); err != nil {
		return err
	}
	if added {
		ui.hint("added to %s; run aes sync", project.ManifestFile)
	} else {
		ui.hint("updated in %s; run aes sync", project.ManifestFile)
	}
	return nil
}

func runRemove(ui *ui, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: aes remove <package | kind:name>")
	}
	m, err := project.LoadManifest(".")
	if err != nil {
		return err
	}
	if !m.RemoveSource(args[0]) {
		return fmt.Errorf("%s is not a source in %s", args[0], project.ManifestFile)
	}
	if err := project.SaveManifest(".", m); err != nil {
		return err
	}
	ui.ok("removed %s; run aes sync", args[0])
	return nil
}

func runSync(ctx context.Context, ui *ui, args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	frozen := fs.Bool("frozen", false, "render exactly the lock")
	dry := fs.Bool("dry-run", false, "resolve and check without writing")
	force := fs.Bool("force", false, "write despite check errors")
	if err := fs.Parse(args); err != nil {
		return err
	}
	m, err := project.LoadManifest(".")
	if err != nil {
		return err
	}
	reg, err := registry(m)
	if err != nil {
		return err
	}
	res, err := project.Sync(ctx, ".", reg, project.SyncOptions{Frozen: *frozen, DryRun: *dry, Force: *force, Now: now()})
	if res.Lock.LockVersion != 0 {
		printSync(ui, res)
	}
	if errors.Is(err, project.ErrCheckFailed) {
		ui.errorf("%v", err)
		return exitCode(1)
	}
	return err
}

func printSync(ui *ui, res project.SyncResult) {
	ui.title("Resolved")
	for _, p := range sortedKeys(res.Lock.Packages) {
		ui.line("  %s@%s", ui.bold(p), res.Lock.Packages[p])
	}
	for _, pc := range res.Packages {
		switch {
		case pc.From == "":
			ui.line("  %s %s %s", ui.green("+"), pc.Package, pc.To)
		case pc.To == "":
			ui.line("  %s %s %s", ui.red("-"), pc.Package, pc.From)
		default:
			ui.line("  %s %s %s → %s", ui.yellow("↑"), pc.Package, pc.From, pc.To)
		}
	}
	if len(res.Changes) > 15 {
		ui.title("Atoms")
		printChangeSummary(ui, res.Changes)
	} else if len(res.Changes) > 0 {
		ui.title("Atoms")
		w := 40
		for _, c := range res.Changes {
			w = max(w, utf8.RuneCountInString(c.Ref))
		}
		for _, c := range res.Changes {
			switch c.Change {
			case "added":
				ui.line("  %s %-*s %s  %s", ui.green("+"), w, c.Ref, c.To, ui.dim(c.Via))
			case "removed":
				ui.line("  %s %-*s %s  %s", ui.red("-"), w, c.Ref, c.From, ui.dim(c.Via))
			default:
				ui.line("  %s %-*s %s → %s  %s", ui.yellow("~"), w, c.Ref, c.From, c.To, ui.dim(c.Via))
			}
		}
	} else {
		ui.line("  %s", ui.dim(fmt.Sprintf("%d atoms, no changes", len(res.Lock.Atoms))))
	}
	printReport(ui, res.Report, false)
	switch {
	case !res.Report.OK() && len(res.Written) == 0:
		// Refused by the check; the caller prints why.
	case res.DryRun:
		ui.hint("dry run: nothing written")
	case len(res.Written) > 0 || len(res.Removed) > 0:
		ui.ok("wrote %d files, removed %d, updated %s", len(res.Written), len(res.Removed), project.LockFile)
	default:
		ui.ok("harness is up to date: %d files match %s", len(res.Lock.Files), project.LockFile)
	}
}

// printChangeSummary groups many atom changes by change and source.
func printChangeSummary(ui *ui, changes []project.AtomChange) {
	type group struct {
		change, via string
		kinds       map[string]int
		n           int
	}
	var order []string
	groups := map[string]*group{}
	for _, c := range changes {
		key := c.Change + "|" + c.Via
		g := groups[key]
		if g == nil {
			g = &group{change: c.Change, via: c.Via, kinds: map[string]int{}}
			groups[key] = g
			order = append(order, key)
		}
		g.n++
		kind, _, _ := strings.Cut(c.Ref, ":")
		g.kinds[kind]++
	}
	for _, key := range order {
		g := groups[key]
		var parts []string
		for _, k := range []string{"rule", "skill", "prompt", "tool", "openspec_change"} {
			if g.kinds[k] > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", g.kinds[k], k))
			}
		}
		mark := ui.green("+")
		switch g.change {
		case "removed":
			mark = ui.red("-")
		case "added":
		default:
			mark = ui.yellow("~")
		}
		ui.line("  %s %3d atoms  %-34s %s", mark, g.n, g.via, ui.dim(strings.Join(parts, ", ")))
	}
}

func runCheck(ctx context.Context, ui *ui, args []string) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	frozen := fs.Bool("frozen", false, "check the locked revisions instead of resolving ranges")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	m, err := project.LoadManifest(".")
	if err != nil {
		return err
	}
	reg, err := registry(m)
	if err != nil {
		return err
	}
	_, res, _, report, _, err := project.Plan(ctx, ".", reg, project.SyncOptions{Frozen: *frozen, Now: now()})
	if err != nil {
		return err
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		ui.line("%s %d atoms from %d packages", ui.dim("checked"), len(res.Atoms), len(res.Packages))
		printReport(ui, report, true)
	}
	if !report.OK() {
		return exitCode(1)
	}
	return nil
}

func printReport(ui *ui, r project.Report, full bool) {
	if len(r.Coverage) > 0 && full {
		ui.title("Requirements")
		for _, c := range r.Coverage {
			mark := ui.green("✓")
			by := strings.Join(c.CoveredBy, ", ")
			if !c.Covered {
				mark, by = ui.red("✗"), ui.red("not covered")
			}
			ui.line("  %s %-4s %-44s %s", mark, c.Requirement, trunc(c.Text, 44), ui.dim(by))
		}
	}
	budget := fmt.Sprintf("always-on ≈%d / %d tokens", r.Budget.Tokens, r.Budget.Limit)
	if r.Budget.Tokens > r.Budget.Limit {
		budget = ui.yellow(budget)
	}
	ui.title("Check")
	ui.line("  %s", budget)
	shown := 0
	for _, f := range r.Findings {
		if f.Severity == project.SevInfo && !full {
			continue
		}
		shown++
		var tag string
		switch {
		case f.Waived:
			tag = ui.dim("waived ")
		case f.Severity == project.SevError:
			tag = ui.red("error  ")
		case f.Severity == project.SevWarning:
			tag = ui.yellow("warning")
		default:
			tag = ui.blue("info   ")
		}
		atom := ""
		if f.Atom != "" {
			atom = ui.bold(f.Atom) + " "
		}
		ui.line("  %s %-22s %s%s", tag, ui.dim(f.ID), atom, f.Message)
		if f.Waived {
			ui.line("  %s %s", strings.Repeat(" ", 30), ui.dim("↳ "+f.WaiverReason))
		} else if f.Hint != "" && full {
			ui.line("  %s %s", strings.Repeat(" ", 30), ui.dim("↳ "+f.Hint))
		}
	}
	summary := fmt.Sprintf("%d error(s), %d warning(s)", r.Errors, r.Warnings)
	if r.Errors > 0 {
		ui.line("  %s", ui.red(summary))
	} else {
		ui.line("  %s", ui.green(summary))
	}
	_ = shown
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func runOutdated(ctx context.Context, ui *ui) error {
	m, err := project.LoadManifest(".")
	if err != nil {
		return err
	}
	reg, err := registry(m)
	if err != nil {
		return err
	}
	entries, err := project.Outdated(ctx, ".", reg)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		ui.ok("everything is at the newest version its range allows")
		return nil
	}
	ui.line("%-44s %-14s %-14s %s", ui.bold("source"), ui.bold("locked"), ui.bold("wanted"), ui.bold("latest"))
	for _, e := range entries {
		wanted := e.Wanted
		if wanted != e.Locked {
			wanted = ui.green(wanted)
		}
		latest := e.Latest
		if latest != e.Wanted {
			latest = ui.yellow(latest)
		}
		locked := e.Locked
		if locked == "" {
			locked = ui.dim("—")
		}
		ui.line("%-44s %-14s %-14s %s", e.Source, locked, wanted, latest)
	}
	ui.hint("aes sync picks up “wanted”; widen the range in %s for “latest”", project.ManifestFile)
	return nil
}

func runDiff(ui *ui) error {
	changed, lock, err := project.Diff(".")
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		ui.ok("%d files match %s", len(lock.Files), project.LockFile)
		return nil
	}
	for _, f := range changed {
		mark := ui.yellow("M")
		if f.State == "missing" {
			mark = ui.red("D")
		}
		owner := ""
		if f.Atom != "" {
			owner = ui.dim(fmt.Sprintf("%s@%s", f.Atom, catalog.ShortHash(f.Revision)))
		}
		ui.line("  %s %-52s %s", mark, f.Path, owner)
	}
	ui.hint("aes propose sends edited rules, skills and prompts back as drafts; aes sync restores the lock")
	return nil
}

func runPropose(ctx context.Context, ui *ui, args []string) error {
	fs := flag.NewFlagSet("propose", flag.ContinueOnError)
	note := fs.String("note", "", "why you changed it")
	if err := fs.Parse(args); err != nil {
		return err
	}
	m, err := project.LoadManifest(".")
	if err != nil {
		return err
	}
	reg, err := registry(m)
	if err != nil {
		return err
	}
	results, err := project.Propose(ctx, ".", reg, reg, actor(), *note)
	if err != nil {
		return err
	}
	if len(results) == 0 {
		ui.ok("no locally edited atoms to propose")
		return nil
	}
	failed := false
	for _, r := range results {
		if r.Err != "" {
			failed = true
			ui.line("  %s %s: %s", ui.red("✗"), r.Atom, r.Err)
			continue
		}
		if r.Result.Unchanged {
			ui.line("  %s %s already has this content", ui.dim("="), r.Atom)
			continue
		}
		ui.line("  %s %s draft %s (parent %s)", ui.green("↑"), ui.bold(r.Atom),
			catalog.ShortHash(r.Result.Revision), catalog.ShortHash(r.Result.Parent))
		if r.Result.Stale {
			ui.line("    %s", ui.yellow("the registry moved past your parent revision; an operator will merge"))
		}
	}
	ui.hint("drafts wait for an operator to publish them in AES Admin")
	if failed {
		return exitCode(1)
	}
	return nil
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// ui prints with optional ANSI color (TTY, or AES_COLOR=1; NO_COLOR wins).
type ui struct {
	w     io.Writer
	color bool
}

func newUI(f *os.File) *ui {
	color := false
	if st, err := f.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
		color = true
	}
	if os.Getenv("AES_COLOR") == "1" {
		color = true
	}
	if os.Getenv("NO_COLOR") != "" {
		color = false
	}
	return &ui{w: f, color: color}
}

func (u *ui) paint(code, s string) string {
	if !u.color || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
func (u *ui) bold(s string) string   { return u.paint("1", s) }
func (u *ui) dim(s string) string    { return u.paint("2", s) }
func (u *ui) red(s string) string    { return u.paint("31", s) }
func (u *ui) green(s string) string  { return u.paint("32", s) }
func (u *ui) yellow(s string) string { return u.paint("33", s) }
func (u *ui) blue(s string) string   { return u.paint("34", s) }

func (u *ui) line(format string, args ...any) { fmt.Fprintf(u.w, format+"\n", args...) }
func (u *ui) title(s string)                  { fmt.Fprintf(u.w, "\n%s\n", u.bold(s)) }
func (u *ui) ok(format string, args ...any) {
	fmt.Fprintf(u.w, "%s %s\n", u.green("✓"), fmt.Sprintf(format, args...))
}
func (u *ui) hint(format string, args ...any) {
	fmt.Fprintf(u.w, "%s\n", u.dim(fmt.Sprintf(format, args...)))
}
func (u *ui) errorf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "%s %s\n", u.red("✗"), fmt.Sprintf(format, args...))
}
