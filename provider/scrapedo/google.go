package scrapedo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	sx "github.com/ha1tch/scrapex"
)

// Compile-time interface check.
var _ sx.SearchEngine = (*Client)(nil)

// Search performs a Google search and returns structured SERP results.
func (c *Client) Search(ctx context.Context, query string, opts ...sx.SearchOption) (*sx.SearchResult, error) {
	p := sx.DefaultSearchParams()
	for _, o := range opts {
		o(&p)
	}

	q := c.buildSearchQuery(query, p)
	apiURL := apiBase + "/plugin/google/search?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: build search request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: search request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: read search response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, parseSearchError(resp.StatusCode, body)
	}

	var result sx.SearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("scrapedo: decode search result: %w", err)
	}
	return &result, nil
}

// SearchAI performs a Google AI Mode search and returns a structured
// AI-generated response with references and optional shopping results.
func (c *Client) SearchAI(ctx context.Context, query string, opts ...sx.SearchOption) (*sx.AISearchResult, error) {
	p := sx.DefaultSearchParams()
	for _, o := range opts {
		o(&p)
	}

	q := c.buildAISearchQuery(query, p)
	apiURL := apiBase + "/plugin/google/search/ai-mode?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: build ai search request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: ai search request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: read ai search response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, parseSearchError(resp.StatusCode, body)
	}

	var result sx.AISearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("scrapedo: decode ai search result: %w", err)
	}
	return &result, nil
}

func (c *Client) buildSearchQuery(query string, p sx.SearchParams) url.Values {
	q := url.Values{}
	q.Set("token", c.token)
	q.Set("q", query)

	if p.Device != "" && p.Device != "desktop" {
		q.Set("device", p.Device)
	}
	if p.Start > 0 {
		q.Set("start", strconv.Itoa(p.Start))
	}
	if p.IncludeHTML {
		q.Set("include_html", "true")
	}
	if p.HL != "" && p.HL != "en" {
		q.Set("hl", p.HL)
	}
	if p.GL != "" && p.GL != "us" {
		q.Set("gl", p.GL)
	}
	if p.GoogleDomain != "" && p.GoogleDomain != "google.com" {
		q.Set("google_domain", p.GoogleDomain)
	}
	if p.Location != "" {
		q.Set("location", p.Location)
	}
	if p.UULE != "" {
		q.Set("uule", p.UULE)
	}
	if p.LR != "" {
		q.Set("lr", p.LR)
	}
	if p.CR != "" {
		q.Set("cr", p.CR)
	}
	if p.Safe != "" {
		q.Set("safe", p.Safe)
	}
	if p.NFPR {
		q.Set("nfpr", "true")
	}
	if p.Filter != "" {
		q.Set("filter", p.Filter)
	}
	if p.TimePeriod != "" {
		q.Set("time_period", p.TimePeriod)
	}
	return q
}

func (c *Client) buildAISearchQuery(query string, p sx.SearchParams) url.Values {
	q := url.Values{}
	q.Set("token", c.token)
	q.Set("q", query)

	if p.Device != "" && p.Device != "desktop" {
		q.Set("device", p.Device)
	}
	if p.IncludeHTML {
		q.Set("include_html", "true")
	}
	if p.HL != "" && p.HL != "en" {
		q.Set("hl", p.HL)
	}
	if p.GL != "" && p.GL != "us" {
		q.Set("gl", p.GL)
	}
	if p.GoogleDomain != "" && p.GoogleDomain != "google.com" {
		q.Set("google_domain", p.GoogleDomain)
	}
	if p.Location != "" {
		q.Set("location", p.Location)
	}
	if p.UULE != "" {
		q.Set("uule", p.UULE)
	}
	if p.Safe != "" {
		q.Set("safe", p.Safe)
	}
	return q
}

type searchError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func parseSearchError(statusCode int, body []byte) error {
	var se searchError
	if json.Unmarshal(body, &se) == nil && se.Message != "" {
		return &sx.StatusError{Code: statusCode, Message: se.Message}
	}
	return &sx.StatusError{Code: statusCode, Message: string(body)}
}
