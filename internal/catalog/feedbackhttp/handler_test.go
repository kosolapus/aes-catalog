package feedbackhttp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/feedbackhttp"
	"github.com/aes-platform/aes/internal/repository"
)

type fakeStore struct {
	ratings  map[string]catalog.Rating // actor -> rating
	comments []catalog.Comment
}

func (f *fakeStore) Rate(_ context.Context, r catalog.Rating) (catalog.Rating, error) {
	if r.Score < 1 || r.Score > 5 {
		return catalog.Rating{}, catalog.ErrInvalidScore
	}
	if r.Actor == "" {
		return catalog.Rating{}, errAct
	}
	f.ratings[r.Actor] = r
	return r, nil
}

var errAct = &reqErr{"actor is required"}

type reqErr struct{ s string }

func (e *reqErr) Error() string { return e.s }

func (f *fakeStore) Summary(_ context.Context, _ string, actor string) (catalog.RatingSummary, error) {
	var sum catalog.RatingSummary
	for _, r := range f.ratings {
		sum.Average += float64(r.Score)
		sum.Count++
	}
	if sum.Count > 0 {
		sum.Average /= float64(sum.Count)
	}
	if r, ok := f.ratings[actor]; ok {
		sum.Mine = &r
	}
	return sum, nil
}

func (f *fakeStore) Comment(_ context.Context, c catalog.Comment) (catalog.Comment, error) {
	if c.Body == "" {
		return catalog.Comment{}, &reqErr{"body is required"}
	}
	c.ID = "c1"
	f.comments = append(f.comments, c)
	return c, nil
}

func (f *fakeStore) Get(ctx context.Context, id, actor string) (catalog.Feedback, error) {
	sum, _ := f.Summary(ctx, id, actor)
	return catalog.Feedback{ArtifactID: id, Rating: sum, Comments: append([]catalog.Comment{}, f.comments...)}, nil
}

type fakeArtifacts struct{ art repository.Artifact }

func (f fakeArtifacts) Get(_ context.Context, id string) (repository.Artifact, error) {
	if id == f.art.ID {
		return f.art, nil
	}
	return repository.Artifact{}, repository.ErrNotFound
}

func (f fakeArtifacts) GetByName(_ context.Context, name string) (repository.Artifact, error) {
	if name == f.art.Name {
		return f.art, nil
	}
	return repository.Artifact{}, repository.ErrNotFound
}

func newServer() (*httptest.Server, *fakeStore) {
	store := &fakeStore{ratings: map[string]catalog.Rating{}}
	arts := fakeArtifacts{art: repository.Artifact{ID: "a1", Name: "review", Version: "0.2.0"}}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	return httptest.NewServer(feedbackhttp.Wrap(next, store, arts)), store
}

func TestRateThenReadByName(t *testing.T) {
	srv, _ := newServer()
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/v1/artifacts/review/rating",
		strings.NewReader(`{"actor":"ann","score":4,"note":"solid"}`))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("rating status = %d", res.StatusCode)
	}
	var sum catalog.RatingSummary
	_ = json.NewDecoder(res.Body).Decode(&sum)
	if sum.Count != 1 || sum.Average != 4 || sum.Mine == nil || sum.Mine.Note != "solid" {
		t.Fatalf("summary = %+v", sum)
	}

	res, _ = http.Post(srv.URL+"/api/v1/artifacts/a1/comments", "application/json",
		strings.NewReader(`{"actor":"ann","body":"Works well on Vue projects"}`))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("comment status = %d", res.StatusCode)
	}

	res, _ = http.Get(srv.URL + "/api/v1/artifacts/a1/feedback?actor=ann")
	var fb catalog.Feedback
	_ = json.NewDecoder(res.Body).Decode(&fb)
	if fb.Rating.Count != 1 || len(fb.Comments) != 1 || fb.Comments[0].Version != "0.2.0" {
		t.Fatalf("feedback = %+v", fb)
	}
}

func TestErrorsAreProblemJSON(t *testing.T) {
	srv, _ := newServer()
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/v1/artifacts/a1/rating", strings.NewReader(`{"actor":"ann","score":9}`))
	res, _ := http.DefaultClient.Do(req)
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/problem+json") {
		t.Fatalf("score 9: status=%d ct=%s", res.StatusCode, res.Header.Get("Content-Type"))
	}

	res, _ = http.Get(srv.URL + "/api/v1/artifacts/nope/feedback")
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown artifact status = %d", res.StatusCode)
	}

	// Unrelated artifact routes fall through to the wrapped handler.
	res, _ = http.Get(srv.URL + "/api/v1/artifacts/a1/versions")
	if res.StatusCode != http.StatusTeapot {
		t.Fatalf("fallthrough status = %d", res.StatusCode)
	}
}
