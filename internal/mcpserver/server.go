// Package mcpserver exposes the catalog to coding agents over the Model
// Context Protocol (Streamable HTTP, bearer token). An agent can search the
// catalog, assess whether a package (or a subset of its atoms) fits a task,
// compose packages (add / update / remove pins), create and edit atoms, and
// leave ratings and comments.
//
// Every write lands as a new draft version: agents propose, operators
// approve in Admin. Nothing an agent does changes what is exported until an
// operator promotes the artifact.
package mcpserver

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/registryhttp"
	"github.com/aes-platform/aes/internal/repository"
)

// Store is the catalog access the tools need.
type Store interface {
	Get(ctx context.Context, id string) (repository.Artifact, error)
	GetByName(ctx context.Context, name string) (repository.Artifact, error)
	List(ctx context.Context, f repository.ListFilter) ([]repository.Artifact, error)
	Upsert(ctx context.Context, a repository.Artifact, opts ...repository.UpsertOptions) (repository.Artifact, error)
	UpdateStatus(ctx context.Context, id string, to repository.Status, meta ...repository.TransitionMeta) error
}

// Feedback is the rating/comment access the tools need.
type Feedback interface {
	Get(ctx context.Context, artifactID, actor string) (catalog.Feedback, error)
	Rate(ctx context.Context, r catalog.Rating) (catalog.Rating, error)
	Comment(ctx context.Context, c catalog.Comment) (catalog.Comment, error)
	Summaries(ctx context.Context, artifactIDs []string) (map[string]catalog.RatingSummary, error)
	Feed(ctx context.Context, f catalog.FeedFilter) ([]catalog.FeedEvent, error)
}

// Options configure the server.
type Options struct {
	// Token is required as `Authorization: Bearer <token>`. Empty disables
	// the endpoint (every request gets 503) so a misconfigured deployment
	// never exposes the catalog unauthenticated.
	Token string
	// Version is reported to clients.
	Version string
	// Ontology talks to the ontology REST API. Nil disables entity, relation
	// and domain tools; catalog browse still lists artifacts.
	Ontology Ontology
	// Registry enables registry_resolve and project_check. Nil leaves them out.
	Registry *registryhttp.Local
}

// Server wires the tools over a store and a feedback store.
type Server struct {
	store    Store
	feedback Feedback
	ontology Ontology
	opts     Options
}

// New builds the server.
func New(store Store, feedback Feedback, opts Options) *Server {
	if opts.Version == "" {
		opts.Version = "dev"
	}
	return &Server{store: store, feedback: feedback, ontology: opts.Ontology, opts: opts}
}

// MCP returns a fresh MCP server with every tool registered. One instance
// per session is what the Streamable HTTP handler expects.
func (s *Server) MCP() *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "aes-catalog",
		Title:   "AES catalog",
		Version: s.opts.Version,
	}, &mcp.ServerOptions{
		Instructions: "AES catalog over MCP. Browse with catalog_browse (no ref = index; a role, domain or package ref = artifacts, ontology edges and pins). " +
			"catalog_search / artifact_get / package_assess read atoms. artifact_create / artifact_update / artifact_set_status edit them; " +
			"package_add_pins, package_update_pin, package_remove_pins compose packages. " +
			"After using an atom, leave artifact_rate (1..5) and artifact_comment (what worked, in which role or project, pinned to the version you used). " +
			"A babysitter polls feedback_feed with since set to the previous next_since and an optional tag such as role.testing; " +
			"it does not fork or publish by itself — a comment is a signal to draft a new version, move a pin, or change a role binding. " +
			"entity_* / relation_* / domain_* are CRUD for the ontology graph and task-domain labels. " +
			"Content writes create draft revisions; the published revision keeps being delivered until an operator publishes the draft. " +
			"artifact_set_status can only deprecate. registry_resolve and project_check read a project's .aes/project.yaml without storing anything. " +
			"Zip import is the operator bulk path; agents change the catalog through these tools.",
	})
	s.registerReadTools(srv)
	s.registerPackageTools(srv)
	s.registerArtifactTools(srv)
	s.registerFeedbackTools(srv)
	s.registerGraphTools(srv)
	s.registerProjectTools(srv)
	return srv
}

// Handler serves MCP over Streamable HTTP behind bearer authentication.
func (s *Server) Handler() http.Handler {
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s.MCP() }, nil)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.opts.Token == "" {
			http.Error(w, "MCP endpoint disabled: set AES_REPOSITORY_MCP_TOKEN", http.StatusServiceUnavailable)
			return
		}
		if !bearerOK(r.Header.Get("Authorization"), s.opts.Token) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="aes-catalog"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// Wrap serves MCP at path in front of next.
func Wrap(next http.Handler, path string, s *Server) http.Handler {
	h := s.Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == path {
			h.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func bearerOK(header, token string) bool {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return false
	}
	got := strings.TrimSpace(header[len(prefix):])
	return subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
}

// actor derives the audit actor from the MCP client identity.
func actor(req *mcp.CallToolRequest, override string) string {
	if o := strings.TrimSpace(override); o != "" {
		return o
	}
	if req != nil && req.Session != nil {
		if p := req.Session.InitializeParams(); p != nil && p.ClientInfo != nil && p.ClientInfo.Name != "" {
			return "mcp:" + p.ClientInfo.Name
		}
	}
	return "mcp:agent"
}

// resolve accepts an artifact id or name.
func (s *Server) resolve(ctx context.Context, ref string) (repository.Artifact, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return repository.Artifact{}, errors.New("artifact reference is required (id or name)")
	}
	art, err := s.store.GetByName(ctx, ref)
	if err == nil {
		return art, nil
	}
	if byID, ierr := s.store.Get(ctx, ref); ierr == nil {
		return byID, nil
	}
	if errors.Is(err, repository.ErrNotFound) {
		return repository.Artifact{}, fmt.Errorf("artifact %q not found", ref)
	}
	return repository.Artifact{}, err
}

func (s *Server) resolvePackage(ctx context.Context, ref string) (repository.Artifact, catalog.PackageContent, error) {
	art, err := s.resolve(ctx, ref)
	if err != nil {
		return repository.Artifact{}, catalog.PackageContent{}, err
	}
	if art.Type != repository.TypePackage {
		return repository.Artifact{}, catalog.PackageContent{}, fmt.Errorf("%s is a %s, not a package", art.Name, art.Type)
	}
	content, err := catalog.ParsePackageContent(art.Content)
	if err != nil {
		return repository.Artifact{}, catalog.PackageContent{}, err
	}
	return art, content, nil
}

// --- shared output shapes ---

// AtomCard is the compact view of an artifact returned by most tools.
type AtomCard struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Delivery    string   `json:"delivery,omitempty" jsonschema:"for prompts: agent | command"`
	Version     string   `json:"version"`
	Status      string   `json:"status"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Rating      *Rating  `json:"rating,omitempty"`
}

// Rating is the aggregate score of an atom.
type Rating struct {
	Average float64 `json:"average"`
	Count   int     `json:"count"`
}

func card(a repository.Artifact) AtomCard {
	c := AtomCard{
		ID:          a.ID,
		Name:        a.Name,
		Kind:        kindOf(a),
		Version:     a.Version,
		Status:      string(a.Status),
		Description: a.Description,
		Tags:        append([]string{}, a.OntologyRefs...),
	}
	if c.Tags == nil {
		c.Tags = []string{}
	}
	if a.Type == repository.TypePrompt {
		if p, err := catalog.ParsePromptContent(a.Content); err == nil {
			c.Delivery = p.Delivery
			if c.Delivery == "" {
				c.Delivery = catalog.DeliveryCommand
			}
		}
	}
	return c
}

func kindOf(a repository.Artifact) string {
	if k, ok := a.Content["catalog_kind"].(string); ok && k != "" {
		return k
	}
	return string(a.Type)
}

func (s *Server) attachRatings(ctx context.Context, cards []AtomCard) {
	ids := make([]string, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	sums, err := s.feedback.Summaries(ctx, ids)
	if err != nil {
		return
	}
	for i := range cards {
		if sum, ok := sums[cards[i].ID]; ok && sum.Count > 0 {
			cards[i].Rating = &Rating{Average: round1(sum.Average), Count: sum.Count}
		}
	}
}

func round1(f float64) float64 {
	return float64(int(f*10+0.5)) / 10
}

func jsonUnmarshal(raw []byte, v any) error { return json.Unmarshal(raw, v) }
