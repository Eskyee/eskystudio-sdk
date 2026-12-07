// Package eskystudio is the official Go client for the Esky Studio public API
// (eskystudio.space). Dependency-free: uses the standard library only.
//
//	client := eskystudio.NewClient()
//	health, _ := client.Health(ctx)
//	overview, _ := client.Overview(ctx, eskystudio.OverviewParams{Fields: []string{"studio"}})
//
// Docs: https://eskystudio.space/developers
// Spec: https://eskystudio.space/openapi.json
package eskystudio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultBaseURL is the production API base. The API is versioned in the path
// (/api/v1 == /api).
const DefaultBaseURL = "https://eskystudio.space/api/v1"

// Version is the client version.
const Version = "1.0.0"

// Client is a minimal synchronous client for the public read-only API.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// Error is returned for non-2xx responses (RFC 9457 problem details).
type Error struct {
	Status  int
	Title   string `json:"title"`
	Detail  string `json:"detail"`
	Hint    string `json:"hint"`
	Type    string `json:"type"`
	Problem json.RawMessage
}

func (e *Error) Error() string {
	msg := e.Detail
	if msg == "" {
		msg = e.Title
	}
	if msg == "" {
		msg = fmt.Sprintf("HTTP %d", e.Status)
	}
	return fmt.Sprintf("%s (status %d)", msg, e.Status)
}

// NewClient returns a client with the default base URL and a 30s timeout.
func NewClient() *Client {
	return &Client{
		BaseURL: DefaultBaseURL,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

// NewClientWithBase returns a client pointing at a custom base URL.
func NewClientWithBase(baseURL string) *Client {
	c := NewClient()
	c.BaseURL = strings.TrimRight(baseURL, "/")
	return c
}

func (c *Client) get(ctx context.Context, path string, params map[string]string) (json.RawMessage, error) {
	u := c.BaseURL + path
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			if v != "" {
				q.Set(k, v)
			}
		}
		if encoded := q.Encode(); encoded != "" {
			u += "?" + encoded
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &Error{Status: resp.StatusCode, Problem: body}
		_ = json.Unmarshal(body, apiErr)
		return nil, apiErr
	}
	return body, nil
}

func decode[T any](raw json.RawMessage, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OverviewParams controls the /studio/overview request.
type OverviewParams struct {
	Fields []string // optional top-level keys to return
}

// Overview returns high-level studio information.
func (c *Client) Overview(ctx context.Context, p OverviewParams) (*StudioOverview, error) {
	params := map[string]string{}
	if len(p.Fields) > 0 {
		params["fields"] = strings.Join(p.Fields, ",")
	}
	return decode[StudioOverview](c.get(ctx, "/studio/overview", params))
}

// Page returns the markdown and HTML URLs for a page path.
func (c *Client) Page(ctx context.Context, path string) (*PageReference, error) {
	return decode[PageReference](c.get(ctx, "/pages", map[string]string{"path": path}))
}

// SearchBlog searches blog posts by keyword.
func (c *Client) SearchBlog(ctx context.Context, query string, limit int) (*BlogSearchResults, error) {
	params := map[string]string{"query": query}
	if limit > 0 {
		params["limit"] = fmt.Sprintf("%d", limit)
	}
	return decode[BlogSearchResults](c.get(ctx, "/blog/search", params))
}

// CaseStudiesParams controls the /work/case-studies request.
type CaseStudiesParams struct {
	Cursor string
	Limit  int
}

// CaseStudies lists case studies (cursor-paginated).
func (c *Client) CaseStudies(ctx context.Context, p CaseStudiesParams) (*CaseStudiesList, error) {
	params := map[string]string{"cursor": p.Cursor}
	if p.Limit > 0 {
		params["limit"] = fmt.Sprintf("%d", p.Limit)
	}
	return decode[CaseStudiesList](c.get(ctx, "/work/case-studies", params))
}

// Company returns structured company information for verification.
func (c *Client) Company(ctx context.Context) (*CompanyInfo, error) {
	return decode[CompanyInfo](c.get(ctx, "/company", nil))
}

// Health returns the system health status.
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	return decode[HealthResponse](c.get(ctx, "/health", nil))
}
