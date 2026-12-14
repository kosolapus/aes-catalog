package mcpserver

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// RateInput scores an atom 1..5.
type RateInput struct {
	Ref      string `json:"ref" jsonschema:"artifact id or name"`
	Score    int    `json:"score" jsonschema:"1 (useless) … 5 (essential)"`
	Note     string `json:"note,omitempty" jsonschema:"short justification shown with the score"`
	Revision string `json:"revision,omitempty" jsonschema:"what you actually used: the atom revision from .aes/lock.json (a prefix is fine) or a package release version; default: what projects get today (published revision / newest release)"`
	Actor    string `json:"actor,omitempty" jsonschema:"defaults to the MCP client name; one score per actor"`
}

// RateOutput is the aggregate after your vote.
type RateOutput struct {
	Artifact AtomCard              `json:"artifact"`
	Rating   catalog.RatingSummary `json:"rating"`
	Revision string                `json:"revision" jsonschema:"the revision (or release) the score is recorded against"`
}

// CommentInput leaves a comment.
type CommentInput struct {
	Ref      string `json:"ref" jsonschema:"artifact id or name"`
	Body     string `json:"body" jsonschema:"what worked, what did not, in which project/context"`
	Revision string `json:"revision,omitempty" jsonschema:"the atom revision from .aes/lock.json (prefix ok) or a package release version; default: published revision / newest release"`
	Actor    string `json:"actor,omitempty"`
}

// CommentOutput echoes the stored comment.
type CommentOutput struct {
	Artifact AtomCard        `json:"artifact"`
	Comment  catalog.Comment `json:"comment"`
}

func (s *Server) registerFeedbackTools(srv *mcp.Server) {
	f := false
	mcp.AddTool(srv, &mcp.Tool{
		Name: "artifact_rate",
		Description: "Rate an atom or a package 1..5 after using it. Pass the revision you used (from .aes/lock.json) or the package release; " +
			"re-rating replaces your previous score and moves it to the new revision.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f, IdempotentHint: true},
	}, s.rate)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "artifact_comment",
		Description: "Leave a comment on an atom or a package, pinned to the revision (or release) you used: observed behaviour, gaps, project context.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f},
	}, s.comment)
	mcp.AddTool(srv, &mcp.Tool{
		Name: "feedback_feed",
		Description: "Recent comments and rating changes across the catalog, newest first. " +
			"Pass since = the previous response's next_since to see only what arrived after that. " +
			"tag limits the feed to artifacts carrying that ontology ref (a role, domain or package). " +
			"A babysitter reads this and decides whether to draft a new version, move a pin or change a role binding; the feed itself does not publish.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, s.feed)
}

func (s *Server) rate(ctx context.Context, req *mcp.CallToolRequest, in RateInput) (*mcp.CallToolResult, RateOutput, error) {
	art, err := s.resolve(ctx, in.Ref)
	if err != nil {
		return nil, RateOutput{}, err
	}
	target, err := s.feedbackTarget(ctx, art, in.Revision)
	if err != nil {
		return nil, RateOutput{}, err
	}
	who := actor(req, in.Actor)
	if _, err := s.feedback.Rate(ctx, catalog.Rating{ArtifactID: art.ID, Actor: who, Score: in.Score, Note: strings.TrimSpace(in.Note), Revision: target.Revision}); err != nil {
		return nil, RateOutput{}, err
	}
	fb, err := s.feedback.Get(ctx, art.ID, who)
	if err != nil {
		return nil, RateOutput{}, err
	}
	return nil, RateOutput{Artifact: card(art), Rating: fb.Rating, Revision: target.Revision}, nil
}

func (s *Server) comment(ctx context.Context, req *mcp.CallToolRequest, in CommentInput) (*mcp.CallToolResult, CommentOutput, error) {
	if strings.TrimSpace(in.Body) == "" {
		return nil, CommentOutput{}, errors.New("body is required")
	}
	art, err := s.resolve(ctx, in.Ref)
	if err != nil {
		return nil, CommentOutput{}, err
	}
	target, err := s.feedbackTarget(ctx, art, in.Revision)
	if err != nil {
		return nil, CommentOutput{}, err
	}
	c, err := s.feedback.Comment(ctx, catalog.Comment{
		ArtifactID: art.ID, Version: target.Label, Revision: target.Revision, Actor: actor(req, in.Actor), Body: strings.TrimSpace(in.Body),
	})
	if err != nil {
		return nil, CommentOutput{}, err
	}
	return nil, CommentOutput{Artifact: card(art), Comment: c}, nil
}

// FeedInput polls the feedback loop.
type FeedInput struct {
	Since string `json:"since,omitempty" jsonschema:"RFC3339 timestamp, exclusive; empty = latest page"`
	Tag   string `json:"tag,omitempty" jsonschema:"ontology ref, for example role.testing"`
	Limit int    `json:"limit,omitempty" jsonschema:"max events, default 50"`
}

// FeedOutput is the page a babysitter consumes.
type FeedOutput struct {
	Events    []catalog.FeedEvent `json:"events"`
	NextSince string              `json:"next_since,omitempty" jsonschema:"pass back as since on the next poll"`
}

func (s *Server) feed(ctx context.Context, _ *mcp.CallToolRequest, in FeedInput) (*mcp.CallToolResult, FeedOutput, error) {
	var since time.Time
	if raw := strings.TrimSpace(in.Since); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return nil, FeedOutput{}, errors.New("since must be RFC3339")
		}
		since = parsed
	}
	events, err := s.feedback.Feed(ctx, catalog.FeedFilter{
		Since: since, Tag: strings.TrimSpace(in.Tag), Limit: in.Limit,
	})
	if err != nil {
		return nil, FeedOutput{}, err
	}
	if events == nil {
		events = []catalog.FeedEvent{}
	}
	out := FeedOutput{Events: events}
	if len(events) > 0 {
		out.NextSince = events[0].At.UTC().Format(time.RFC3339Nano)
	}
	return nil, out, nil
}

// feedbackTarget resolves what a rating or comment refers to. Without a
// revision store (tests, minimal deployments) it records the current row.
func (s *Server) feedbackTarget(ctx context.Context, art repository.Artifact, requested string) (catalog.FeedbackTarget, error) {
	revs, ok := s.store.(catalog.RevisionStore)
	if !ok {
		return catalog.FeedbackTarget{Revision: art.ContentHash, Label: art.Version}, nil
	}
	if s.opts.Registry != nil && s.opts.Registry.Releases != nil {
		return catalog.ResolveFeedbackTarget(ctx, revs, s.opts.Registry.Releases, art, requested)
	}
	return catalog.ResolveFeedbackTarget(ctx, revs, nil, art, requested)
}
