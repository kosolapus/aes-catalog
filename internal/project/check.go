package project

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/repository"
)

// Severity of a finding.
type Severity string

const (
	SevError   Severity = "error"
	SevWarning Severity = "warning"
	SevInfo    Severity = "info"
)

// Finding is one result of the check.
type Finding struct {
	ID       string   `json:"id"`
	Severity Severity `json:"severity"`
	// Atom is the `kind:name` the finding is about, when there is one.
	Atom string `json:"atom,omitempty"`
	// Subject names what the finding is about when it is not one atom (an
	// environment variable); waivers may scope to it: `deps.env@JIRA_TOKEN`.
	Subject string `json:"subject,omitempty"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
	// Waived is set when a manifest waiver accepted the finding.
	Waived       bool   `json:"waived,omitempty"`
	WaiverReason string `json:"waiver_reason,omitempty"`
}

// Contributor is one always-on source in the budget.
type Contributor struct {
	Atom   string `json:"atom"`
	Tokens int    `json:"tokens"`
}

// Coverage maps a requirement onto what covers it.
type Coverage struct {
	Requirement string   `json:"requirement"`
	Text        string   `json:"text"`
	Needs       []string `json:"needs,omitempty"`
	CoveredBy   []string `json:"covered_by,omitempty"`
	Covered     bool     `json:"covered"`
}

// Report is the check result.
type Report struct {
	Findings []Finding `json:"findings"`
	// Errors and Warnings count unwaived findings.
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Budget   struct {
		Tokens       int           `json:"tokens"`
		Limit        int           `json:"limit"`
		Contributors []Contributor `json:"contributors,omitempty"`
	} `json:"budget"`
	Coverage []Coverage `json:"coverage,omitempty"`
	Atoms    int        `json:"atoms"`
}

// OK reports whether there is no unwaived error.
func (r Report) OK() bool { return r.Errors == 0 }

// harnessFeatures are the components each target can deliver.
var harnessFeatures = map[string][]string{
	export.TargetCursor:       {"rules", "skills", "agents", "commands", "mcp", "tools", "agents-md", "openspec"},
	export.TargetCursorPlugin: {"rules", "skills", "agents", "commands", "mcp", "tools", "agents-md", "openspec", "plugin-variables"},
}

// CheckOptions tune the check.
type CheckOptions struct {
	// Now is used for waiver expiry; zero means time.Now.
	Now time.Time
	// Registry, when set, adds hints (who provides a capability) and
	// package freshness. Nil keeps the check offline.
	Registry Registry
}

// Check runs every layer over a resolution and its rendered targets.
func Check(ctx context.Context, m Manifest, res Resolution, rendered []Rendered, opt CheckOptions) Report {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	c := &checker{m: m, res: res, rendered: rendered, opt: opt, ctx: ctx}
	c.findings = append(c.findings, res.Findings...)
	c.format()
	c.checkContracts()
	c.collisions()
	c.dropDuplicateRenderErrors()
	c.coverage()
	c.budget()
	c.freshness()
	return c.finish()
}

type checker struct {
	ctx      context.Context
	m        Manifest
	res      Resolution
	rendered []Rendered
	opt      CheckOptions
	findings []Finding
	report   Report
	// contracts per atom ref.
	contracts map[string]catalog.Contract
}

func (c *checker) add(f Finding) { c.findings = append(c.findings, f) }

func (c *checker) contractOf(a Resolved) catalog.Contract {
	if c.contracts == nil {
		c.contracts = map[string]catalog.Contract{}
	}
	ref := a.Ref()
	if ct, ok := c.contracts[ref]; ok {
		return ct
	}
	ct := catalog.ContractOf(a.Repository())
	c.contracts[ref] = ct
	return ct
}

// format: render errors and bundle format problems.
func (c *checker) format() {
	for _, r := range c.rendered {
		if r.Err != nil {
			c.add(Finding{ID: "format.render", Severity: SevError, Message: fmt.Sprintf("%s: %v", r.Target, r.Err),
				Hint: "Fix the atom content in AES, or exclude the atom."})
			continue
		}
		for _, p := range r.Problems {
			file, _, _ := strings.Cut(p, ":")
			atom := ""
			if owners := r.Owners[file]; len(owners) > 0 {
				atom = owners[0]
			}
			c.add(Finding{ID: "format.bundle", Severity: SevError, Atom: atom, Message: p})
		}
		keys := make([]string, 0, len(r.MissingVars))
		for k := range r.MissingVars {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			for _, ref := range r.MissingVars[k] {
				c.add(Finding{ID: "deps.variable", Severity: SevError, Atom: ref,
					Message: fmt.Sprintf("${project.%s} has no value", k),
					Hint:    fmt.Sprintf("Add `%s:` under variables in %s.", k, ManifestFile)})
			}
		}
	}
}

// contracts: dependencies, declared conflicts, applicability.
func (c *checker) checkContracts() {
	present := map[string]bool{}
	provided := map[string][]string{}
	for _, a := range c.res.Atoms {
		present[a.Ref()] = true
		if a.ChangeID != "" {
			present[catalog.KindOpenSpecChange+":"+a.ChangeID] = true
		}
		for _, p := range c.contractOf(a).Provides {
			provided[p] = append(provided[p], a.Ref())
		}
	}
	envMCP := map[string]bool{}
	for _, s := range c.m.Environment.MCP {
		envMCP[s] = true
	}
	envVars := map[string]bool{}
	for _, v := range c.m.Environment.Env {
		envVars[v] = true
	}
	features := map[string]bool{}
	for _, t := range c.m.EffectiveTargets() {
		for _, f := range harnessFeatures[t] {
			features[f] = true
		}
	}
	stack := strings.ToLower(c.m.Variables["stack"])
	// Environment variables are reported once per variable, not per atom.
	type envNeed struct {
		atoms    []string
		declared bool
	}
	envNeeds := map[string]*envNeed{}
	defer func() {
		names := make([]string, 0, len(envNeeds))
		for n := range envNeeds {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			need := envNeeds[n]
			sev, note := SevWarning, " (inferred from content)"
			if need.declared {
				sev, note = SevError, ""
			}
			atom, msg := "", fmt.Sprintf("%s is required by %d atoms%s", n, len(need.atoms), note)
			if len(need.atoms) == 1 {
				atom, msg = need.atoms[0], fmt.Sprintf("needs %s%s", n, note)
			} else if len(need.atoms) <= 3 {
				msg = fmt.Sprintf("%s is required by %s%s", n, strings.Join(need.atoms, ", "), note)
			}
			c.add(Finding{ID: "deps.env", Severity: sev, Atom: atom, Subject: n,
				Message: msg,
				Hint:    fmt.Sprintf("Add `%s` under environment.env once the project provides it.", n)})
		}
	}()

	for _, a := range c.res.Atoms {
		ct := c.contractOf(a)
		ref := a.Ref()
		sev := func(entry string) Severity {
			if ct.IsInferred(entry) {
				return SevWarning
			}
			return SevError
		}
		inferredNote := func(entry string) string {
			if ct.IsInferred(entry) {
				return " (inferred from content)"
			}
			return ""
		}
		for _, req := range ct.Requires {
			switch {
			case strings.HasPrefix(req, catalog.ReqMCP):
				server := strings.TrimPrefix(req, catalog.ReqMCP)
				if envMCP[server] || len(provided[req]) > 0 {
					continue
				}
				c.add(Finding{ID: "deps.mcp", Severity: sev(req), Atom: ref,
					Message: fmt.Sprintf("needs MCP server %q%s", server, inferredNote(req)),
					Hint:    fmt.Sprintf("Add `%s` under environment.mcp, or add a tool atom that provides mcp:%s.", server, server)})
			case strings.HasPrefix(req, catalog.ReqEnv):
				name := strings.TrimPrefix(req, catalog.ReqEnv)
				if envVars[name] {
					continue
				}
				need := envNeeds[name]
				if need == nil {
					need = &envNeed{}
					envNeeds[name] = need
				}
				need.atoms = append(need.atoms, ref)
				need.declared = need.declared || !ct.IsInferred(req)
			case strings.HasPrefix(req, catalog.ReqHarness):
				feature := strings.TrimPrefix(req, catalog.ReqHarness)
				if features[feature] {
					continue
				}
				c.add(Finding{ID: "deps.harness", Severity: SevError, Atom: ref,
					Message: fmt.Sprintf("needs harness feature %q that targets %v do not offer", feature, c.m.EffectiveTargets())})
			case strings.HasPrefix(req, catalog.CapabilityRef):
				if len(provided[req]) > 0 {
					continue
				}
				c.add(Finding{ID: "deps.capability", Severity: sev(req), Atom: ref,
					Message: fmt.Sprintf("needs %s that no atom in the set provides", req),
					Hint:    c.providersHint(req)})
			default:
				if present[req] {
					continue
				}
				c.add(Finding{ID: "deps.atom", Severity: SevError, Atom: ref,
					Message: fmt.Sprintf("needs atom %s that is not in the set", req),
					Hint:    fmt.Sprintf("Add `- atom: %s` to sources.", req)})
			}
		}
		for _, other := range ct.ConflictsWith {
			norm := other
			if !strings.Contains(other, ":") {
				norm = catalog.NormalizeCapability(other)
			}
			hits := []string{}
			if present[norm] {
				hits = append(hits, norm)
			}
			for _, p := range provided[catalog.NormalizeCapability(norm)] {
				if p != ref {
					hits = append(hits, p)
				}
			}
			for _, h := range hits {
				c.add(Finding{ID: "conflict.declared", Severity: SevError, Atom: ref,
					Message: fmt.Sprintf("declares a conflict with %s, which is in the set", h),
					Hint:    "Exclude one of them."})
			}
		}
		if len(ct.AppliesWhen.Stack) > 0 {
			matched := false
			for _, kw := range ct.AppliesWhen.Stack {
				if stack != "" && strings.Contains(stack, strings.ToLower(kw)) {
					matched = true
				}
			}
			if !matched {
				msg := fmt.Sprintf("applies to stack %v; project stack is %q", ct.AppliesWhen.Stack, c.m.Variables["stack"])
				if stack == "" {
					msg = fmt.Sprintf("applies to stack %v; the project declares no `stack` variable", ct.AppliesWhen.Stack)
				}
				c.add(Finding{ID: "applies.stack", Severity: SevWarning, Atom: ref, Message: msg,
					Hint: "Exclude the atom if it does not fit, or waive the finding."})
			}
		}
	}

	// conflict.scope: always-on rules that provide the same capability.
	alwaysBy := map[string][]string{}
	for _, a := range c.res.Atoms {
		if !alwaysOn(a) {
			continue
		}
		for _, p := range c.contractOf(a).Provides {
			alwaysBy[p] = append(alwaysBy[p], a.Ref())
		}
	}
	caps := make([]string, 0, len(alwaysBy))
	for k := range alwaysBy {
		caps = append(caps, k)
	}
	sort.Strings(caps)
	for _, cp := range caps {
		if refs := alwaysBy[cp]; len(refs) > 1 {
			c.add(Finding{ID: "conflict.scope", Severity: SevWarning, Atom: refs[1],
				Message: fmt.Sprintf("always-on rules %s all cover %s", strings.Join(refs, ", "), cp),
				Hint:    "Two always-on rules on one topic compete for the agent's attention; keep one."})
		}
	}
}

// dropDuplicateRenderErrors removes render failures that only restate a
// name collision the collisions layer already explained.
func (c *checker) dropDuplicateRenderErrors() {
	collided := false
	for _, f := range c.findings {
		if f.ID == "conflict.name" {
			collided = true
		}
	}
	if !collided {
		return
	}
	kept := c.findings[:0]
	for _, f := range c.findings {
		if f.ID == "format.render" && strings.Contains(f.Message, "render to") {
			continue
		}
		kept = append(kept, f)
	}
	c.findings = kept
}

// collisions: two atoms writing the same file.
func (c *checker) collisions() {
	owner := map[string]string{}
	for _, a := range c.res.Atoms {
		key := catalog.ExportKey(a.ReleaseAtom)
		if prev, ok := owner[key]; ok && prev != a.Ref() {
			c.add(Finding{ID: "conflict.name", Severity: SevError, Atom: a.Ref(),
				Message: fmt.Sprintf("renders as %s, like %s", key, prev),
				Hint:    collisionHint(key)})
			continue
		}
		owner[key] = a.Ref()
	}
}

func (c *checker) providersHint(capability string) string {
	if c.opt.Registry == nil {
		return ""
	}
	refs, err := c.opt.Registry.Providers(c.ctx, capability)
	if err != nil || len(refs) == 0 {
		return "No published atom in the registry provides it yet."
	}
	return "Provided in the registry by " + strings.Join(refs, ", ") + "."
}

// coverage: requirements against what the set provides.
func (c *checker) coverage() {
	provided := map[string][]string{}
	present := map[string]bool{}
	for _, a := range c.res.Atoms {
		present[a.Ref()] = true
		for _, p := range c.contractOf(a).Provides {
			provided[p] = append(provided[p], a.Ref())
		}
	}
	for _, s := range c.m.Environment.MCP {
		provided[catalog.ReqMCP+s] = append(provided[catalog.ReqMCP+s], "environment")
	}
	for _, req := range c.m.Requirements {
		row := Coverage{Requirement: req.ID, Text: req.Text, Needs: req.Needs, Covered: true}
		for _, need := range req.Needs {
			norm := need
			if !strings.Contains(need, ":") {
				norm = catalog.NormalizeCapability(need)
			}
			var by []string
			if present[norm] {
				by = append(by, norm)
			}
			by = append(by, provided[norm]...)
			if len(by) == 0 {
				row.Covered = false
				c.add(Finding{ID: "coverage.requirement", Severity: SevWarning,
					Message: fmt.Sprintf("%s (%s): nothing in the set provides %s", req.ID, req.Text, norm),
					Hint:    c.providersHint(norm)})
				continue
			}
			for _, b := range by {
				row.CoveredBy = appendUnique(row.CoveredBy, b)
			}
		}
		c.report.Coverage = append(c.report.Coverage, row)
	}
}

// alwaysOn reports whether an atom is loaded into every conversation.
func alwaysOn(a Resolved) bool {
	if a.PinRole == catalog.PinRoleAgentsMD {
		return true
	}
	if a.Artifact.Type != string(repository.TypeRule) {
		return false
	}
	rule, err := catalog.ParseRuleContent(a.Artifact.Content)
	return err == nil && rule.AlwaysApply
}

// EstimateTokens approximates the token count of text (bytes / 4).
func EstimateTokens(text string) int { return (len(text) + 3) / 4 }

func (c *checker) budget() {
	limit := c.m.AlwaysOnLimit()
	var contributors []Contributor
	total := 0
	for _, a := range c.res.Atoms {
		if !alwaysOn(a) {
			continue
		}
		body, _ := a.Artifact.Content["body"].(string)
		tokens := EstimateTokens(body)
		total += tokens
		contributors = append(contributors, Contributor{Atom: a.Ref(), Tokens: tokens})
	}
	sort.Slice(contributors, func(i, j int) bool { return contributors[i].Tokens > contributors[j].Tokens })
	c.report.Budget.Tokens, c.report.Budget.Limit, c.report.Budget.Contributors = total, limit, contributors
	if total > limit {
		top := contributors
		if len(top) > 3 {
			top = top[:3]
		}
		parts := make([]string, 0, len(top))
		for _, t := range top {
			parts = append(parts, fmt.Sprintf("%s ≈%d", t.Atom, t.Tokens))
		}
		c.add(Finding{ID: "budget.always-on", Severity: SevWarning,
			Message: fmt.Sprintf("always-on context ≈%d tokens, over the %d budget; largest: %s", total, limit, strings.Join(parts, ", ")),
			Hint:    "Turn a large always-apply rule into a skill or a glob-scoped rule, or raise budget.always_on."})
	}
}

func (c *checker) freshness() {
	for _, a := range c.res.Atoms {
		switch {
		case a.Status == string(repository.StatusDeprecated):
			c.add(Finding{ID: "fresh.deprecated", Severity: SevWarning, Atom: a.Ref(),
				Message: fmt.Sprintf("%s is deprecated in the registry (delivered from %s)", a.Ref(), a.Source),
				Hint:    "Replace or exclude it; frozen releases keep delivering it until then."})
		case a.Published != "" && a.Published != a.Revision:
			c.add(Finding{ID: "fresh.outdated", Severity: SevInfo, Atom: a.Ref(),
				Message: fmt.Sprintf("%s has a newer published revision %s (locked %s via %s)",
					a.Ref(), catalog.ShortHash(a.Published), catalog.ShortHash(a.Revision), a.Source)})
		}
	}
	if c.opt.Registry == nil {
		return
	}
	for _, src := range c.m.Sources {
		if src.Package == "" {
			continue
		}
		have := c.res.Packages[src.Package]
		versions, err := c.opt.Registry.Versions(c.ctx, src.Package)
		if err != nil || have == "" {
			continue
		}
		if newest, ok := catalog.Newest(versions); ok && newest != have {
			c.add(Finding{ID: "fresh.outdated", Severity: SevInfo,
				Message: fmt.Sprintf("%s@%s is locked; %s is the newest release (range %s)", src.Package, have, newest, rangeOr(src.Version)),
				Hint:    "Widen the range in sources to pick it up."})
		}
	}
}

func rangeOr(r string) string {
	if r == "" {
		return "latest"
	}
	return r
}

// finish applies waivers, counts, and orders findings.
func (c *checker) finish() Report {
	r := c.report
	r.Atoms = len(c.res.Atoms)
	for i := range c.findings {
		f := &c.findings[i]
		if w, ok := c.waiverFor(*f); ok {
			f.Waived, f.WaiverReason = true, w.Reason
			continue
		}
		switch f.Severity {
		case SevError:
			r.Errors++
		case SevWarning:
			r.Warnings++
		}
	}
	for _, w := range c.m.Waivers {
		if expired(w, c.opt.Now) {
			c.findings = append(c.findings, Finding{ID: "waiver.expired", Severity: SevInfo,
				Message: fmt.Sprintf("waiver for %s expired on %s (%s)", w.Finding, w.Until, w.Reason)})
		}
	}
	rank := map[Severity]int{SevError: 0, SevWarning: 1, SevInfo: 2}
	sort.SliceStable(c.findings, func(i, j int) bool {
		a, b := c.findings[i], c.findings[j]
		if a.Waived != b.Waived {
			return !a.Waived
		}
		if rank[a.Severity] != rank[b.Severity] {
			return rank[a.Severity] < rank[b.Severity]
		}
		return a.ID < b.ID
	})
	r.Findings = c.findings
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	return r
}

func (c *checker) waiverFor(f Finding) (Waiver, bool) {
	for _, w := range c.m.Waivers {
		id, atom, scoped := strings.Cut(w.Finding, "@")
		if id != f.ID || (scoped && atom != f.Atom && atom != f.Subject) {
			continue
		}
		if expired(w, c.opt.Now) {
			continue
		}
		return w, true
	}
	return Waiver{}, false
}

func expired(w Waiver, now time.Time) bool {
	if w.Until == "" {
		return false
	}
	until, err := time.Parse("2006-01-02", w.Until)
	if err != nil {
		return false
	}
	// A waiver is valid through its `until` day.
	return !now.Before(until.AddDate(0, 0, 1))
}

func collisionHint(key string) string {
	if strings.HasSuffix(key, catalog.AgentsMDFile) {
		return fmt.Sprintf("A project has one %s: list the other one under exclude: in %s.", catalog.AgentsMDFile, ManifestFile)
	}
	return fmt.Sprintf("Set an alias for one of them under alias: in %s.", ManifestFile)
}
