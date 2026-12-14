// Package feedbackhttp serves ratings and comments on catalog atoms:
//
//	GET  /api/v1/artifacts/{id}/feedback?actor=   -> Feedback (aggregate, own rating, comments)
//	PUT  /api/v1/artifacts/{id}/rating            {actor, score, note}  -> RatingSummary
//	POST /api/v1/artifacts/{id}/comments          {actor, version, body} -> Comment
//
// Errors are RFC 9457 application/problem+json.
package feedbackhttp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/problem"
	"github.com/aes-platform/aes/internal/repository"
)

const (
	artifactsPrefix = "/api/v1/artifacts/"
	maxBody         = 64 << 10
)

// Store is the persistence the handler needs; *catalog.FeedbackStore
// satisfies it, tests use a fake.
type Store interface {
	Get(ctx context.Context, artifactID, actor string) (catalog.Feedback, error)
	Rate(ctx context.Context, r catalog.Rating) (catalog.Rating, error)
	Summary(ctx context.Context, artifactID, actor string) (catalog.RatingSummary, error)
	Comment(ctx context.Context, c catalog.Comment) (catalog.Comment, error)
}

// Artifacts resolves the artifact an id (or name) refers to.
type Artifacts interface {
	Get(ctx context.Context, id string) (repository.Artifact, error)
	GetByName(ctx context.Context, name string) (repository.Artifact, error)
}

// Handler routes the three feedback endpoints.
type Handler struct {
	store     Store
	artifacts Artifacts
}

// New builds the handler.
func New(store Store, artifacts Artifacts) *Handler {
	return &Handler{store: store, artifacts: artifacts}
}

// Wrap serves feedback routes in front of next.
func Wrap(next http.Handler, store Store, artifacts Artifacts) http.Handler {
	h := New(store, artifacts)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, action, ok := h.route(r.URL.Path); ok {
			h.serve(w, r, id, action)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// route splits /api/v1/artifacts/{id}/{feedback|rating|comments}.
func (h *Handler) route(p string) (id, action string, ok bool) {
	if !strings.HasPrefix(p, artifactsPrefix) {
		return "", "", false
	}
	rest := strings.Trim(strings.TrimPrefix(p, artifactsPrefix), "/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[0] == "" {
		return "", "", false
	}
	switch parts[1] {
	case "feedback", "rating", "comments":
		return parts[0], parts[1], true
	}
	return "", "", false
}

func (h *Handler) serve(w http.ResponseWriter, r *http.Request, ref, action string) {
	art, err := h.resolve(r.Context(), ref)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			problem.Write(w, r, http.StatusNotFound, "artifact "+ref+" not found")
			return
		}
		problem.Write(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	switch {
	case action == "feedback" && r.Method == http.MethodGet:
		fb, err := h.store.Get(r.Context(), art.ID, strings.TrimSpace(r.URL.Query().Get("actor")))
		if err != nil {
			problem.Write(w, r, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, fb)
	case action == "rating" && (r.Method == http.MethodPut || r.Method == http.MethodPost):
		var in struct {
			Actor    string `json:"actor"`
			Score    int    `json:"score"`
			Note     string `json:"note"`
			Revision string `json:"revision"`
		}
		if !decode(w, r, &in) {
			return
		}
		target, err := h.target(r, art, in.Revision)
		if err != nil {
			problem.Write(w, r, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if _, err := h.store.Rate(r.Context(), catalog.Rating{ArtifactID: art.ID, Actor: in.Actor, Score: in.Score, Note: in.Note, Revision: target.Revision}); err != nil {
			problem.Write(w, r, statusFor(err), err.Error())
			return
		}
		sum, err := h.store.Summary(r.Context(), art.ID, in.Actor)
		if err != nil {
			problem.Write(w, r, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, sum)
	case action == "comments" && r.Method == http.MethodPost:
		var in struct {
			Actor    string `json:"actor"`
			Version  string `json:"version"`
			Revision string `json:"revision"`
			Body     string `json:"body"`
		}
		if !decode(w, r, &in) {
			return
		}
		target, err := h.target(r, art, in.Revision)
		if err != nil {
			problem.Write(w, r, http.StatusUnprocessableEntity, err.Error())
			return
		}
		version := in.Version
		if version == "" || in.Revision == "" {
			version = target.Label
		}
		c, err := h.store.Comment(r.Context(), catalog.Comment{ArtifactID: art.ID, Version: version, Revision: target.Revision, Actor: in.Actor, Body: in.Body})
		if err != nil {
			problem.Write(w, r, statusFor(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, c)
	case action == "comments" && r.Method == http.MethodGet:
		fb, err := h.store.Get(r.Context(), art.ID, "")
		if err != nil {
			problem.Write(w, r, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"comments": fb.Comments})
	default:
		w.Header().Set("Allow", allowFor(action))
		problem.Write(w, r, http.StatusMethodNotAllowed, r.Method+" is not supported on "+action)
	}
}

// resolve accepts an artifact id or a name.
func (h *Handler) resolve(ctx context.Context, ref string) (repository.Artifact, error) {
	art, err := h.artifacts.Get(ctx, ref)
	if err == nil {
		return art, nil
	}
	if byName, nerr := h.artifacts.GetByName(ctx, ref); nerr == nil {
		return byName, nil
	}
	return repository.Artifact{}, err
}

func allowFor(action string) string {
	switch action {
	case "feedback":
		return http.MethodGet
	case "rating":
		return "PUT, POST"
	default:
		return "GET, POST"
	}
}

func statusFor(err error) int {
	if errors.Is(err, catalog.ErrInvalidScore) || strings.Contains(err.Error(), "is required") {
		return http.StatusUnprocessableEntity
	}
	return http.StatusInternalServerError
}

func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		problem.Write(w, r, http.StatusBadRequest, "request body: "+err.Error())
		return false
	}
	if len(raw) == 0 {
		problem.Write(w, r, http.StatusBadRequest, "request body is empty")
		return false
	}
	if err := json.Unmarshal(raw, into); err != nil {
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

// target resolves the revision feedback is about; artifacts without
// revision access record the current row.
func (h *Handler) target(r *http.Request, art repository.Artifact, requested string) (catalog.FeedbackTarget, error) {
	revs, ok := h.artifacts.(catalog.RevisionStore)
	if !ok {
		return catalog.FeedbackTarget{Revision: art.ContentHash, Label: art.Version}, nil
	}
	return catalog.ResolveFeedbackTarget(r.Context(), revs, nil, art, requested)
}
