// Package scrapedo implements the scrapex.Scraper, scrapex.AsyncScraper,
// and scrapex.ImageScraper interfaces for the Scrape.do service.
//
// Import convention:
//
//	import sdo "github.com/ha1tch/scrapex/provider/scrapedo"
package scrapedo

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	sx "github.com/ha1tch/scrapex"
)

// Provider capabilities declared by this backend.
var caps = sx.NewCapSet(
	sx.CapGET,
	sx.CapPOST,
	sx.CapJSRender,
	sx.CapResidentialProxy,
	sx.CapGeoTarget,
	sx.CapScreenshot,
	sx.CapCustomHeaders,
	sx.CapStickySessions,
	sx.CapBrowserInteract,
	sx.CapAsyncBatch,
	sx.CapStructuredSearch,
	sx.CapAISearch,
	sx.CapMarkdownOutput,
	sx.CapProxyMode,
	sx.CapWebhook,
)

const (
	apiBase   = "https://api.scrape.do"
	asyncBase = "https://q.scrape.do"
	proxyHost = "proxy.scrape.do"
	proxyPort = "8080"
)

// Client implements scrapex.Scraper, scrapex.AsyncScraper, and
// scrapex.ImageScraper for the Scrape.do service.
type Client struct {
	token      string
	httpClient *http.Client
}

// Compile-time interface checks.
var (
	_ sx.Scraper      = (*Client)(nil)
	_ sx.AsyncScraper = (*Client)(nil)
	_ sx.ImageScraper = (*Client)(nil)
)

// New creates a new Scrape.do client with the given API token.
func New(token string) *Client {
	return &Client{
		token: token,
		httpClient: &http.Client{
			Timeout: 130 * time.Second, // slightly above Scrape.do's 120s max
		},
	}
}

// NewWithClient creates a client with a custom http.Client.
func NewWithClient(token string, hc *http.Client) *Client {
	return &Client{token: token, httpClient: hc}
}

// Name returns the provider identifier.
func (c *Client) Name() string { return "scrapedo" }

// Capabilities returns all capabilities this provider supports.
func (c *Client) Capabilities() sx.CapSet { return caps }

// ProxyURL returns a *url.URL suitable for use as an HTTP proxy
// with the given option parameters encoded in the password field.
// Callers must set TLSClientConfig InsecureSkipVerify on their transport.
func (c *Client) ProxyURL(params string) *url.URL {
	u := &url.URL{
		Scheme: "http",
		Host:   proxyHost + ":" + proxyPort,
	}
	if params != "" {
		u.User = url.UserPassword(c.token, params)
	} else {
		u.User = url.User(c.token)
	}
	return u
}

// ProxyTransport returns an *http.Transport configured for Scrape.do
// proxy mode. SSL verification is disabled as required.
func (c *Client) ProxyTransport(params string) *http.Transport {
	return &http.Transport{
		Proxy:           http.ProxyURL(c.ProxyURL(params)),
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
}

// ProxyClient returns an *http.Client configured for Scrape.do
// proxy mode with the given timeout.
func (c *Client) ProxyClient(timeout time.Duration, params string) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: c.ProxyTransport(params),
	}
}

// ---------------------------------------------------------------------------
// Scraper interface
// ---------------------------------------------------------------------------

// Scrape fetches the target URL via the Scrape.do API.
func (c *Client) Scrape(ctx context.Context, target string, opts ...sx.Option) (*sx.Response, error) {
	raw, err := c.ScrapeRaw(ctx, target, opts...)
	if err != nil {
		return nil, err
	}
	return &raw.Response, nil
}

// ScrapeRaw fetches the target URL and returns full upstream metadata.
func (c *Client) ScrapeRaw(ctx context.Context, target string, opts ...sx.Option) (*sx.RawResponse, error) {
	if c.token == "" {
		return nil, sx.ErrNoToken
	}

	p := sx.DefaultScrapeParams()
	for _, o := range opts {
		o(&p)
	}

	q := c.buildQuery(target, p)
	apiURL := apiBase + "/?" + q.Encode()

	var body io.Reader
	if len(p.RequestBody) > 0 {
		body = bytes.NewReader(p.RequestBody)
	}

	req, err := http.NewRequestWithContext(ctx, p.Method, apiURL, body)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: read response: %w", err)
	}

	raw := &sx.RawResponse{
		Response: sx.Response{
			Body:        respBody,
			StatusCode:  resp.StatusCode,
			ContentType: resp.Header.Get("Content-Type"),
		},
		Headers: resp.Header,
	}

	if v := resp.Header.Get("Scrapedo-Credits-Used"); v != "" {
		raw.CreditsUsed, _ = strconv.Atoi(v)
	}
	if v := resp.Header.Get("Scrapedo-Remaining-Credits"); v != "" {
		raw.CreditsRemaining, _ = strconv.Atoi(v)
	}

	if resp.StatusCode >= 400 {
		return raw, &sx.StatusError{
			Code:    resp.StatusCode,
			Message: fmt.Sprintf("upstream returned %d (%d bytes)", resp.StatusCode, len(respBody)),
		}
	}

	return raw, nil
}

func (c *Client) buildQuery(target string, p sx.ScrapeParams) url.Values {
	q := url.Values{}
	q.Set("token", c.token)
	q.Set("url", target)

	if p.Super {
		q.Set("super", "true")
	}
	if p.GeoCode != "" {
		q.Set("geoCode", p.GeoCode)
	}
	if p.RegionalGeoCode != "" {
		q.Set("regionalGeoCode", p.RegionalGeoCode)
	}
	if p.Render {
		q.Set("render", "true")
	}
	if p.Device != "" && p.Device != "desktop" {
		q.Set("device", p.Device)
	}
	if p.Timeout != 60*time.Second && p.Timeout > 0 {
		q.Set("timeout", strconv.Itoa(int(p.Timeout.Milliseconds())))
	}
	if p.RetryTimeout > 0 {
		q.Set("retryTimeout", strconv.Itoa(int(p.RetryTimeout.Milliseconds())))
	}
	if p.DisableRetry {
		q.Set("disableRetry", "true")
	}
	if p.Output != "" && p.Output != "raw" {
		q.Set("output", p.Output)
	}
	if p.CustomWait > 0 {
		q.Set("customWait", strconv.Itoa(p.CustomWait))
	}
	if p.WaitUntil != "" {
		q.Set("waitUntil", p.WaitUntil)
	}
	if p.WaitSelector != "" {
		q.Set("waitSelector", p.WaitSelector)
	}
	if p.BlockResources != nil {
		if *p.BlockResources {
			q.Set("blockResources", "true")
		} else {
			q.Set("blockResources", "false")
		}
	}
	if p.SessionID > 0 {
		q.Set("sessionId", strconv.Itoa(p.SessionID))
	}
	if p.CustomHeaders {
		q.Set("customHeaders", "true")
	}
	if p.ExtraHeaders {
		q.Set("extraHeaders", "true")
	}
	if p.ForwardHeaders {
		q.Set("forwardHeaders", "true")
	}
	if p.SetCookies != "" {
		q.Set("setCookies", p.SetCookies)
	}
	if p.DisableRedirection {
		q.Set("disableRedirection", "true")
	}
	if p.TransparentResp {
		q.Set("transparentResponse", "true")
	}
	if p.Callback != "" {
		q.Set("callback", p.Callback)
	}
	if p.ReturnJSON {
		q.Set("returnJSON", "true")
	}
	if p.Width > 0 {
		q.Set("width", strconv.Itoa(p.Width))
	}
	if p.Height > 0 {
		q.Set("height", strconv.Itoa(p.Height))
	}

	switch p.Screenshot {
	case sx.ScreenshotViewport:
		q.Set("screenShot", "true")
	case sx.ScreenshotFull:
		q.Set("fullScreenShot", "true")
	case sx.ScreenshotElement:
		q.Set("particularScreenShot", p.ScreenshotSelector)
	}

	if len(p.BrowserActions) > 0 {
		data, _ := json.Marshal(p.BrowserActions)
		q.Set("playWithBrowser", string(data))
	}

	return q
}

// ---------------------------------------------------------------------------
// ImageScraper interface
// ---------------------------------------------------------------------------

func (c *Client) ScrapeAndDownloadAllImages(ctx context.Context, target string, imgCfg sx.ImageDownloadConfig, opts ...sx.Option) ([]sx.DownloadedImage, error) {
	resp, err := c.Scrape(ctx, target, opts...)
	if err != nil {
		return nil, err
	}

	refs, err := sx.ParseImages(resp.Body, target)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: parse images: %w", err)
	}
	if len(refs) == 0 {
		return nil, nil
	}

	return sx.DownloadImages(ctx, refs, imgCfg), nil
}

func (c *Client) ScrapeAndDownloadSelectedImages(ctx context.Context, target string, sel sx.ImageSelector, imgCfg sx.ImageDownloadConfig, opts ...sx.Option) ([]sx.DownloadedImage, error) {
	resp, err := c.Scrape(ctx, target, opts...)
	if err != nil {
		return nil, err
	}

	allRefs, err := sx.ParseImages(resp.Body, target)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: parse images: %w", err)
	}

	selected := sx.FilterBySelector(allRefs, sel)
	if len(selected) == 0 {
		return nil, nil
	}

	return sx.DownloadImages(ctx, selected, imgCfg), nil
}

func (c *Client) ScrapeAndDownloadByOrdinal(ctx context.Context, target string, ordinals []int, imgCfg sx.ImageDownloadConfig, opts ...sx.Option) ([]sx.DownloadedImage, error) {
	resp, err := c.Scrape(ctx, target, opts...)
	if err != nil {
		return nil, err
	}

	allRefs, err := sx.ParseImages(resp.Body, target)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: parse images: %w", err)
	}

	selected := sx.FilterByOrdinals(allRefs, ordinals)
	if len(selected) == 0 {
		return nil, nil
	}

	return sx.DownloadImages(ctx, selected, imgCfg), nil
}

// ---------------------------------------------------------------------------
// AsyncScraper interface
// ---------------------------------------------------------------------------

func (c *Client) asyncReq(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, asyncBase+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Token", c.token)
	req.Header.Set("Content-Type", "application/json")
	return c.httpClient.Do(req)
}

func (c *Client) CreateJob(ctx context.Context, jobReq *sx.AsyncJobRequest) (*sx.AsyncJobCreated, error) {
	payload, err := json.Marshal(jobReq)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: marshal job: %w", err)
	}

	resp, err := c.asyncReq(ctx, http.MethodPost, "/api/v1/jobs", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("scrapedo: create job: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, &sx.StatusError{Code: resp.StatusCode, Message: string(body)}
	}

	var result sx.AsyncJobCreated
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("scrapedo: decode job response: %w", err)
	}
	return &result, nil
}

func (c *Client) JobStatus(ctx context.Context, jobID string) (*sx.AsyncJobStatus, error) {
	resp, err := c.asyncReq(ctx, http.MethodGet, "/api/v1/jobs/"+jobID, nil)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: job status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, sx.ErrJobNotFound
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, &sx.StatusError{Code: resp.StatusCode, Message: string(body)}
	}

	var result sx.AsyncJobStatus
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("scrapedo: decode job status: %w", err)
	}
	return &result, nil
}

func (c *Client) TaskResult(ctx context.Context, jobID, taskID string) (*sx.AsyncTaskResult, error) {
	path := fmt.Sprintf("/api/v1/jobs/%s/%s", jobID, taskID)
	resp, err := c.asyncReq(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: task result: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, sx.ErrJobNotFound
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, &sx.StatusError{Code: resp.StatusCode, Message: string(body)}
	}

	var result sx.AsyncTaskResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("scrapedo: decode task result: %w", err)
	}
	return &result, nil
}

func (c *Client) CancelJob(ctx context.Context, jobID string) error {
	resp, err := c.asyncReq(ctx, http.MethodDelete, "/api/v1/jobs/"+jobID, nil)
	if err != nil {
		return fmt.Errorf("scrapedo: cancel job: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case 200:
		return nil
	case 404:
		return sx.ErrJobNotFound
	case 406:
		return sx.ErrJobFinished
	default:
		body, _ := io.ReadAll(resp.Body)
		return &sx.StatusError{Code: resp.StatusCode, Message: string(body)}
	}
}

func (c *Client) ListJobs(ctx context.Context, page, pageSize int) (*sx.AsyncJobList, error) {
	path := fmt.Sprintf("/api/v1/jobs?page=%d&page_size=%d", page, pageSize)
	resp, err := c.asyncReq(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: list jobs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, &sx.StatusError{Code: resp.StatusCode, Message: string(body)}
	}

	var result sx.AsyncJobList
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("scrapedo: decode job list: %w", err)
	}
	return &result, nil
}

// ---------------------------------------------------------------------------
// Usage statistics
// ---------------------------------------------------------------------------

// UsageStats contains account usage information.
type UsageStats struct {
	IsActive          bool `json:"IsActive"`
	ConcurrentReq     int  `json:"ConcurrentRequest"`
	MaxMonthlyReq     int  `json:"MaxMonthlyRequest"`
	RemainingConc     int  `json:"RemainingConcurrentRequest"`
	RemainingMonthly  int  `json:"RemainingMonthlyRequest"`
}

// Usage retrieves current account usage statistics.
func (c *Client) Usage(ctx context.Context) (*UsageStats, error) {
	apiURL := fmt.Sprintf("%s/info?token=%s", apiBase, c.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scrapedo: usage request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, &sx.StatusError{Code: resp.StatusCode, Message: "usage stats request failed"}
	}

	var stats UsageStats
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, fmt.Errorf("scrapedo: decode usage: %w", err)
	}
	return &stats, nil
}
