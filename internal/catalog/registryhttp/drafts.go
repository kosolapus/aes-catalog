package registryhttp

import (
	"context"
	"errors"
	"net/http"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// DraftsResponse lists the atoms publish-drafts approved.
type DraftsResponse struct {
	Published []string `json:"published"`
}

// publishDrafts approves, in one step, every pinned atom of a package that
// was never published, OpenSpec documents of pinned changes included.
// It is the operator's review of an imported or agent-built set; atoms
// with a published revision keep it (their newer drafts stay drafts).
func (h *handler) publishDrafts(w http.ResponseWriter, r *http.Request, name string) {
	var body struct {
		Actor string `json:"actor"`
	}
	if !decode(w, r, &body) {
		return
	}
	actor := firstOf(body.Actor, r.Header.Get("X-AES-Actor"), "admin")
	ctx := r.Context()
	pkg, err := h.reg.Store.GetByName(ctx, name)
	if err != nil {
		writeResult(w, r, nil, notFound(err))
		return
	}
	content, err := catalog.ParsePackageContent(pkg.Content)
	if err != nil {
		writeResult(w, r, nil, err)
		return
	}
	out := DraftsResponse{Published: []string{}}
	meta := repository.TransitionMeta{Actor: actor, Reason: "approved with package " + name, Trigger: "publish-drafts"}
	approve := func(ctx context.Context, kind, id string) (repository.Artifact, error) {
		art, err := h.reg.Store.GetByName(ctx, id)
		if err != nil {
			return art, err
		}
		if art.Status == repository.StatusDraft && art.PublishedHash == "" {
			if err := h.reg.Store.UpdateStatus(ctx, art.ID, repository.StatusPublished, meta); err != nil {
				return art, err
			}
			out.Published = append(out.Published, kind+":"+art.Name)
		}
		return art, nil
	}
	for _, pin := range content.Pins {
		if pin.Revision != "" {
			continue
		}
		art, err := approve(ctx, pin.Kind, pin.ID)
		if err != nil {
			writeResult(w, r, nil, notFound(err))
			return
		}
		if pin.Kind != catalog.KindOpenSpecChange {
			continue
		}
		change, err := catalog.ParseOpenSpecChangeContent(art.Content)
		if err != nil {
			writeResult(w, r, nil, err)
			return
		}
		for _, doc := range change.Artifacts {
			if catalog.IsRevision(doc.Version) {
				continue
			}
			if _, err := approve(ctx, catalog.KindOpenSpecDocument, doc.ArtifactID); err != nil && !errors.Is(err, repository.ErrNotFound) {
				writeResult(w, r, nil, err)
				return
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func firstOf(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
