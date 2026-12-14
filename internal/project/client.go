package project

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to a registry over HTTP. Base is the API root, e.g.
// `http://localhost:8182/api/v1`.
type Client struct {
	Base  string
	HTTP  *http.Client
	Actor string
}

var _ Registry = (*Client)(nil)
var _ Proposer = (*Client)(nil)

// NewClient builds a client with a sane timeout.
func NewClient(base, actor string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), HTTP: &http.Client{Timeout: 30 * time.Second}, Actor: actor}
}

// apiError is an RFC 9457 problem document.
type apiError struct {
	Status int    `json:"status"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+"/registry/"+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Actor != "" {
		req.Header.Set("X-AES-Actor", c.Actor)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("registry %s: %w", c.Base, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		var p apiError
		_ = json.Unmarshal(raw, &p)
		msg := p.Detail
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
		}
		if resp.StatusCode == http.StatusNotFound {
			return fmt.Errorf("%w: %s", ErrNotFound, msg)
		}
		return fmt.Errorf("registry: %s (%d)", msg, resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// Versions implements Registry.
func (c *Client) Versions(ctx context.Context, pkg string) ([]string, error) {
	var out struct {
		Releases []struct {
			Version string `json:"version"`
		} `json:"releases"`
	}
	if err := c.do(ctx, http.MethodGet, "packages/"+url.PathEscape(pkg)+"/releases", nil, &out); err != nil {
		return nil, err
	}
	versions := make([]string, 0, len(out.Releases))
	for _, r := range out.Releases {
		versions = append(versions, r.Version)
	}
	return versions, nil
}

// Release implements Registry.
func (c *Client) Release(ctx context.Context, pkg, version string) (Release, error) {
	var out Release
	err := c.do(ctx, http.MethodGet, "packages/"+url.PathEscape(pkg)+"/releases/"+url.PathEscape(version), nil, &out)
	return out, err
}

// Atom implements Registry.
func (c *Client) Atom(ctx context.Context, ref Ref, revision string) (Atom, error) {
	p := "atoms/" + url.PathEscape(ref.Kind) + "/" + url.PathEscape(ref.Name)
	if revision != "" {
		p += "?revision=" + url.QueryEscape(revision)
	}
	var out Atom
	err := c.do(ctx, http.MethodGet, p, nil, &out)
	return out, err
}

// Providers implements Registry.
func (c *Client) Providers(ctx context.Context, capability string) ([]string, error) {
	var out struct {
		Atoms []string `json:"atoms"`
	}
	err := c.do(ctx, http.MethodGet, "providers?capability="+url.QueryEscape(capability), nil, &out)
	return out.Atoms, err
}

// Propose implements Proposer.
func (c *Client) Propose(ctx context.Context, p Proposal) (ProposalResult, error) {
	var out ProposalResult
	err := c.do(ctx, http.MethodPost, "propose", p, &out)
	return out, err
}
