package registryhttp

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/problem"
	"github.com/aes-platform/aes/internal/project"
	"github.com/aes-platform/aes/internal/repository"
)

// Prefix is where the registry API is mounted.
const Prefix = "/api/v1/registry/"

// Routes:
//
//	GET  /api/v1/registry/packages/{name}/releases
//	POST /api/v1/registry/packages/{name}/releases        {version?, bump?, notes?, actor?, dry_run?}
//	GET  /api/v1/registry/packages/{name}/releases/{ver}  (exact or range)
//	GET  /api/v1/registry/atoms/{kind}/{name}?revision=
//	GET  /api/v1/registry/atoms/{kind}/{name}/revisions
//	GET  /api/v1/registry/providers?capability=
//	POST /api/v1/registry/check                            {manifest, lock?, frozen?}
//	POST /api/v1/registry/propose                          project.Proposal
type handler struct{ reg *Local }

// Wrap mounts the registry API in front of next.
func Wrap(next http.Handler, reg *Local) http.Handler {
	h := &handler{reg: reg}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, Prefix) {
			h.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Handler serves the registry API alone.
func Handler(reg *Local) http.Handler { return &handler{reg: reg} }

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, Prefix), "/"), "/")
	switch {
	case len(parts) == 3 && parts[0] == "packages" && parts[2] == "releases":
		switch r.Method {
		case http.MethodGet:
			h.listReleases(w, r, parts[1])
		case http.MethodPost:
			h.publish(w, r, parts[1])
		default:
			problem.Write(w, r, http.StatusMethodNotAllowed, "use GET or POST")
		}
	case len(parts) == 3 && parts[0] == "packages" && parts[2] == "publish-drafts" && r.Method == http.MethodPost:
		h.publishDrafts(w, r, parts[1])
	case len(parts) == 4 && parts[0] == "packages" && parts[2] == "releases" && r.Method == http.MethodGet:
		rel, err := h.reg.Release(r.Context(), parts[1], parts[3])
		writeResult(w, r, rel, err)
	case len(parts) == 3 && parts[0] == "atoms" && r.Method == http.MethodGet:
		a, err := h.reg.Atom(r.Context(), project.Ref{Kind: parts[1], Name: parts[2]}, r.URL.Query().Get("revision"))
		writeResult(w, r, a, err)
	case len(parts) == 4 && parts[0] == "atoms" && parts[3] == "revisions" && r.Method == http.MethodGet:
		h.revisions(w, r, parts[2])
	case len(parts) == 1 && parts[0] == "providers" && r.Method == http.MethodGet:
		refs, err := h.reg.Providers(r.Context(), r.URL.Query().Get("capability"))
		if refs == nil {
			refs = []string{}
		}
		writeResult(w, r, map[string]any{"capability": catalog.NormalizeCapability(r.URL.Query().Get("capability")), "atoms": refs}, err)
	case len(parts) == 1 && parts[0] == "check" && r.Method == http.MethodPost:
		h.check(w, r)
	case len(parts) == 1 && parts[0] == "propose" && r.Method == http.MethodPost:
		var p project.Proposal
		if !decode(w, r, &p) {
			return
		}
		res, err := h.reg.Propose(r.Context(), p)
		writeResult(w, r, res, err)
	default:
		problem.Write(w, r, http.StatusNotFound, "no registry route "+r.Method+" "+r.URL.Path)
	}
}

// ReleaseSummary is a release without atom bodies.
type ReleaseSummary struct {
	Version   string                   `json:"version"`
	Digest    string                   `json:"digest"`
	Notes     string                   `json:"notes,omitempty"`
	Actor     string                   `json:"actor,omitempty"`
	CreatedAt string                   `json:"created_at"`
	Atoms     []catalog.ReleaseAtom    `json:"atoms"`
	Includes  []catalog.ReleaseInclude `json:"includes,omitempty"`
}

func summarize(r catalog.Release) ReleaseSummary {
	return ReleaseSummary{Version: r.Version, Digest: r.Digest, Notes: r.Notes, Actor: r.Actor,
		CreatedAt: r.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"), Atoms: r.Atoms, Includes: r.Includes}
}

func (h *handler) listReleases(w http.ResponseWriter, r *http.Request, pkg string) {
	if _, err := h.reg.Versions(r.Context(), pkg); err != nil {
		writeResult(w, r, nil, err)
		return
	}
	rels, err := h.reg.Releases.List(r.Context(), pkg)
	if err != nil {
		writeResult(w, r, nil, err)
		return
	}
	out := make([]ReleaseSummary, 0, len(rels))
	for _, rel := range rels {
		out = append(out, summarize(rel))
	}
	writeResult(w, r, map[string]any{"package": pkg, "releases": out}, nil)
}

// PublishBody is the POST body for a release.
type PublishBody struct {
	Version string `json:"version,omitempty"`
	Bump    string `json:"bump,omitempty"`
	Notes   string `json:"notes,omitempty"`
	Actor   string `json:"actor,omitempty"`
	DryRun  bool   `json:"dry_run,omitempty"`
}

// PublishResponse reports a published (or planned) release.
type PublishResponse struct {
	Release   ReleaseSummary `json:"release"`
	Previous  string         `json:"previous,omitempty"`
	Suggested string         `json:"suggested_bump,omitempty"`
	DryRun    bool           `json:"dry_run,omitempty"`
}

func (h *handler) publish(w http.ResponseWriter, r *http.Request, name string) {
	var body PublishBody
	if !decode(w, r, &body) {
		return
	}
	ctx := r.Context()
	pkg, err := h.reg.Store.GetByName(ctx, name)
	if err != nil {
		writeResult(w, r, nil, notFound(err))
		return
	}
	actor := body.Actor
	if actor == "" {
		actor = r.Header.Get("X-AES-Actor")
	}
	req := catalog.PublishRequest{Version: body.Version, Bump: body.Bump, Notes: body.Notes, Actor: actor}
	var plan catalog.PublishPlan
	if body.DryRun {
		plan, err = h.reg.Releases.Plan(ctx, h.reg.Store, pkg, req)
	} else {
		plan, err = h.reg.Releases.Publish(ctx, h.reg.Store, pkg, req)
	}
	resp := PublishResponse{Release: summarize(plan.Release), Previous: plan.Previous, Suggested: plan.Suggested, DryRun: body.DryRun}
	if err != nil {
		writeResult(w, r, resp, err)
		return
	}
	if !body.DryRun && pkg.Status != repository.StatusPublished {
		// The package draft is what got released.
		_ = h.reg.Store.UpdateStatus(ctx, pkg.ID, repository.StatusPublished, repository.TransitionMeta{
			Actor: actor, Reason: "released " + plan.Release.Version, Trigger: "release",
		})
	}
	status := http.StatusCreated
	if body.DryRun {
		status = http.StatusOK
	}
	writeJSON(w, status, resp)
}

// Revision is one entry of an atom's history.
type Revision struct {
	Revision  string `json:"revision"`
	Parent    string `json:"parent,omitempty"`
	Label     string `json:"label,omitempty"`
	Author    string `json:"author,omitempty"`
	Published bool   `json:"published,omitempty"`
	Current   bool   `json:"current,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

func (h *handler) revisions(w http.ResponseWriter, r *http.Request, name string) {
	art, err := h.reg.Store.GetByName(r.Context(), name)
	if err != nil {
		writeResult(w, r, nil, notFound(err))
		return
	}
	hist, err := h.reg.Store.VersionHistory(r.Context(), art.ID)
	if err != nil {
		writeResult(w, r, nil, err)
		return
	}
	out := make([]Revision, 0, len(hist))
	for i := len(hist) - 1; i >= 0; i-- {
		v := hist[i]
		rev := Revision{Revision: v.ContentHash, Parent: v.ParentHash, Label: v.Version, Author: v.Author,
			Published: v.Published, Current: v.ContentHash == art.ContentHash}
		if v.CreatedAt.Valid {
			rev.CreatedAt = v.CreatedAt.Time.UTC().Format("2006-01-02T15:04:05Z")
		}
		out = append(out, rev)
	}
	ct := catalog.ContractOf(art)
	writeResult(w, r, map[string]any{
		"name": art.Name, "status": art.Status, "current": art.ContentHash, "published": art.PublishedHash,
		"revisions": out, "contract": ct,
	}, nil)
}

// CheckBody asks for a stateless project check.
type CheckBody struct {
	Manifest string        `json:"manifest"`
	Lock     *project.Lock `json:"lock,omitempty"`
	Frozen   bool          `json:"frozen,omitempty"`
}

// CheckResponse is the check outcome.
type CheckResponse struct {
	Report   project.Report    `json:"report"`
	Packages map[string]string `json:"packages"`
	Atoms    []CheckAtom       `json:"atoms"`
	Files    []string          `json:"files"`
}

// CheckAtom is one resolved atom in a check response.
type CheckAtom struct {
	Ref      string `json:"ref"`
	Revision string `json:"revision"`
	Source   string `json:"source"`
	Alias    string `json:"alias,omitempty"`
	Status   string `json:"status"`
}

// RunCheck resolves, renders and checks a manifest without storing anything.
func RunCheck(r *http.Request, reg *Local, body CheckBody) (CheckResponse, error) {
	ctx := r.Context()
	m, err := project.ParseManifest([]byte(body.Manifest))
	if err != nil {
		return CheckResponse{}, err
	}
	var res project.Resolution
	if body.Frozen && body.Lock != nil {
		res, err = project.ResolveFrozen(ctx, m, *body.Lock, reg)
	} else {
		res, err = project.Resolve(ctx, m, reg)
	}
	if err != nil {
		return CheckResponse{}, err
	}
	name := m.ProjectName("")
	rendered := project.Render(m, name, res)
	report := project.Check(ctx, m, res, rendered, project.CheckOptions{Registry: reg})
	out := CheckResponse{Report: report, Packages: res.Packages, Files: project.Paths(rendered)}
	for _, a := range res.Atoms {
		out.Atoms = append(out.Atoms, CheckAtom{Ref: a.Ref(), Revision: a.Revision, Source: a.Source, Alias: a.Alias, Status: a.Status})
	}
	return out, nil
}

func (h *handler) check(w http.ResponseWriter, r *http.Request) {
	var body CheckBody
	if !decode(w, r, &body) {
		return
	}
	out, err := RunCheck(r, h.reg, body)
	writeResult(w, r, out, err)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		problem.Write(w, r, http.StatusBadRequest, err.Error())
		return false
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return true
	}
	if err := json.Unmarshal(raw, v); err != nil {
		problem.Write(w, r, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeResult maps domain errors onto problem documents.
func writeResult(w http.ResponseWriter, r *http.Request, v any, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, v)
	case errors.Is(err, project.ErrNotFound), errors.Is(err, repository.ErrNotFound), errors.Is(err, catalog.ErrReleaseNotFound):
		problem.Write(w, r, http.StatusNotFound, err.Error())
	case errors.Is(err, catalog.ErrReleaseExists), errors.Is(err, catalog.ErrNoChanges):
		problem.Write(w, r, http.StatusConflict, err.Error())
	default:
		problem.Write(w, r, http.StatusUnprocessableEntity, err.Error())
	}
}
