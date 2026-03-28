# Scrape.do API Reference for Go Development

Version: 1.0 — March 2026
Source: https://scrape.do/documentation/

---

## 1. Overview

Scrape.do is a web scraping proxy/API service that provides unblocked access to public web data. It acts as an intelligent proxy layer between your application and target websites, handling anti-bot evasion, CAPTCHA solving, IP rotation, and optional JavaScript rendering.

Key capabilities:

- Bypasses anti-bot systems (Cloudflare, PerimeterX, DataDome, Akamai) via TLS fingerprint manipulation and browser-like HTTP headers.
- Rotates 110M+ datacenter, residential, and mobile proxies across 150 countries.
- Renders JavaScript-heavy pages (React, Angular, Vue) via managed headless Chromium.
- Auto-solves CAPTCHAs (reCAPTCHA, hCaptcha) transparently.
- Retries failed requests automatically with different IPs.
- Credits are consumed only on successful responses (2xx, 400, 404, 410 status codes).

There are two access modes: **API Mode** (HTTP GET/POST to `api.scrape.do`) and **Proxy Mode** (configure `proxy.scrape.do:8080` as an HTTP proxy).

---

## 2. Authentication

All requests are authorised with an account token, automatically generated on signup.

- **API Mode**: Pass the token as the `token` query parameter.
- **Proxy Mode**: Use the token as the HTTP proxy username.
- **Async API**: Pass the token as the `X-Token` header.

---

## 3. API Mode — Synchronous Requests

### 3.1 Base URL

```
https://api.scrape.do/
```

### 3.2 Basic GET Request

The target URL **must be URL-encoded** when using API mode.

```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	token := "YOUR_TOKEN"
	targetURL := url.QueryEscape("https://httpbin.co/anything")
	apiURL := fmt.Sprintf("https://api.scrape.do/?token=%s&url=%s", token, targetURL)

	resp, err := http.Get(apiURL)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("read failed:", err)
		return
	}
	fmt.Println(string(body))
}
```

### 3.3 POST / PUT Requests

To send POST or PUT requests to the target website, simply change the HTTP method on your request to the Scrape.do API endpoint. The request body you send to Scrape.do is forwarded to the target.

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	token := "YOUR_TOKEN"
	targetURL := url.QueryEscape("https://httpbin.co/anything")
	apiURL := fmt.Sprintf("https://api.scrape.do/?token=%s&url=%s", token, targetURL)

	payload := bytes.NewBufferString(`{"key":"value"}`)
	req, err := http.NewRequest(http.MethodPost, apiURL, payload)
	if err != nil {
		fmt.Println(err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}
```

---

## 4. Complete API Parameter Reference

All parameters are passed as query string key-value pairs appended to the API URL.

### 4.1 Required Parameters

| Parameter | Type   | Description                              |
|-----------|--------|------------------------------------------|
| `token`   | string | Your API authentication token.           |
| `url`     | string | Target URL to scrape (must be URL-encoded in API mode). |

### 4.2 Proxy Parameters

| Parameter         | Type   | Default | Description |
|-------------------|--------|---------|-------------|
| `super`           | bool   | `false` | Use residential & mobile proxies instead of datacenter. Each successful request costs **10 credits** (25 with headless browser). Requires Business plan or above. |
| `geoCode`         | string | (none; `us` if `super=true`) | ISO 3166-1 alpha-2 country code for geo-targeting (e.g., `us`, `gb`, `de`, `uy`, `ar`, `br`). Datacenter geo-targeting requires Pro plan. |
| `regionalGeoCode` | string | (none)  | Target a continent instead of a specific country. |
| `sessionId`       | int    | (none)  | Sticky session — reuse the same IP address across multiple requests. Pass a numeric ID. |

### 4.3 Header and Cookie Parameters

| Parameter        | Type   | Default | Description |
|------------------|--------|---------|-------------|
| `customHeaders`  | bool   | `false` | When `true`, Scrape.do forwards **all** headers from your request to the target, replacing its defaults. You control User-Agent, Accept, etc. |
| `extraHeaders`   | bool   | `false` | When `true`, your headers are **merged** with Scrape.do's defaults (yours take precedence on conflicts). |
| `forwardHeaders` | bool   | `false` | Forward your own headers to the target website directly. |
| `setCookies`     | string | (none)  | Cookie string to send with the request, e.g., `"cookie1=value1; cookie2=value2"`. |

**Go example — custom headers:**

```go
token := "YOUR_TOKEN"
targetURL := url.QueryEscape("https://httpbin.co/headers")
apiURL := fmt.Sprintf("https://api.scrape.do/?token=%s&url=%s&customHeaders=true", token, targetURL)

req, _ := http.NewRequest(http.MethodGet, apiURL, nil)
req.Header.Set("User-Agent", "MyBot/1.0")
req.Header.Set("Accept-Language", "en-US")
// All headers on this request are forwarded to the target as-is.
```

### 4.4 Response Control Parameters

| Parameter            | Type   | Default | Description |
|----------------------|--------|---------|-------------|
| `timeout`            | int    | `60000` | Request timeout in milliseconds. Range: 5000–120000. |
| `retryTimeout`       | int    | `15000` | Timeout per retry attempt in milliseconds. |
| `disableRetry`       | bool   | `false` | Disable the automatic retry mechanism. |
| `disableRedirection` | bool   | `false` | Prevent Scrape.do from following HTTP redirects. |
| `device`             | string | `desktop` | Device emulation: `desktop`, `mobile`, or `tablet`. |
| `output`             | string | `raw`   | Response format: `raw` (original HTML) or `markdown` (cleaned, suitable for LLM consumption). |
| `transparentResponse`| bool   | `false` | Return the target's raw response without Scrape.do processing. When enabled, status codes come directly from the target. |
| `pureCookies`        | bool   | `false` | Return the original `Set-Cookie` headers from the target website. |
| `callback`           | string | (none)  | Webhook URL — results are POSTed to this URL instead of being returned synchronously. |

### 4.5 Headless Browser Parameters

Enable with `render=true`. Each render request costs **5 credits** (datacenter) or **25 credits** (residential/mobile). Each render request consumes 5 concurrency slots.

| Parameter           | Type   | Default            | Description |
|---------------------|--------|--------------------|-------------|
| `render`            | bool   | `false`            | Enable headless Chromium rendering for JavaScript-heavy pages. |
| `waitUntil`         | string | `domcontentloaded` | Page load event to wait for. Options: `domcontentloaded`, `networkidle0`, `networkidle2`. |
| `customWait`        | int    | `0`                | Additional wait time in ms after page load event (0–35000). |
| `waitSelector`      | string | (none)             | CSS selector — browser waits until this element appears in the DOM. |
| `blockResources`    | bool   | `true`             | Block CSS, images, and fonts (faster, cheaper). Set to `false` if visual fidelity matters or if the site needs these resources. Cannot be used with `playWithBrowser` or screenshots. |
| `width`             | int    | `1920`             | Browser viewport width in pixels. |
| `height`            | int    | `1080`             | Browser viewport height in pixels. |
| `screenShot`        | bool   | `false`            | Return a screenshot of the visible viewport. |
| `fullScreenShot`    | bool   | `false`            | Return a full-page screenshot. |
| `particularScreenShot` | string | (none)          | CSS selector — screenshot only that element. |
| `returnJSON`        | bool   | `false`            | Return network requests captured during rendering as a JSON property string. |
| `showFrames`        | bool   | `false`            | Include iframe content in the response. Requires `render=true` and `returnJSON=true`. |
| `showWebsocketRequests` | bool | `false`          | Include WebSocket requests. Requires `render=true` and `returnJSON=true`. |
| `playWithBrowser`   | string | (none)             | URL-encoded JSON array of browser interaction instructions (see section 5). |

---

## 5. Browser Interactions (`playWithBrowser`)

When `render=true`, you can pass a JSON array of sequential actions to simulate user interaction. The value must be URL-encoded when passed as a query parameter.

### 5.1 Available Actions

```json
// Click an element
{ "Action": "Click", "Selector": "#button_id" }

// Wait a fixed duration (ms)
{ "Action": "Wait", "Timeout": 1000 }

// Wait for a CSS selector to appear (with timeout)
{ "Action": "WaitSelector", "WaitSelector": "#content", "Timeout": 5000 }

// Scroll horizontally (pixels)
{ "Action": "ScrollX", "Value": 100 }

// Scroll vertically (pixels)
{ "Action": "ScrollY", "Value": 500 }

// Scroll to a specific element
{ "Action": "ScrollTo", "Selector": "#footer" }

// Fill an input field
{ "Action": "Fill", "Selector": "#search-input", "Value": "search term" }

// Execute arbitrary JavaScript
{ "Action": "Execute", "Execute": "document.title" }

// Take a screenshot mid-sequence (requires returnJSON=true)
{ "Action": "ScreenShot" }
{ "Action": "ScreenShot", "fullScreenShot": "true" }
{ "Action": "ScreenShot", "particularScreenShot": "#element" }

// Wait for a specific network request to complete
{ "Action": "WaitForRequestCompletion", "UrlPattern": "*api.example.com/data*", "Timeout": 10000 }
```

### 5.2 Go Example — Browser Interactions

```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	token := "YOUR_TOKEN"
	targetURL := url.QueryEscape("https://example.com")

	actions := `[{"Action":"Click","Selector":"#load-more"},{"Action":"Wait","Timeout":2000}]`
	encodedActions := url.QueryEscape(actions)

	apiURL := fmt.Sprintf(
		"https://api.scrape.do/?token=%s&url=%s&render=true&playWithBrowser=%s",
		token, targetURL, encodedActions,
	)

	resp, err := http.Get(apiURL)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}
```

---

## 6. Proxy Mode

Instead of calling the API endpoint, you can configure Scrape.do as an HTTP/HTTPS proxy. This is useful if you are already using proxy-based tooling or browser automation.

### 6.1 Proxy Details

| Field    | Value                |
|----------|----------------------|
| Protocol | `http` or `https`    |
| Host     | `proxy.scrape.do`    |
| Port     | `8080`               |
| Username | `YOUR_TOKEN`         |
| Password | Parameter string (or empty) |

Format: `http://YOUR_TOKEN:PARAMETERS@proxy.scrape.do:8080`

Parameters are passed in the password field, separated by commas or as key-value pairs depending on the parameter.

### 6.2 Important Notes

- **SSL verification must be disabled** or the Scrape.do CA certificate must be trusted, because Scrape.do upgrades and intercepts requests (MITM for anti-bot evasion).
- No URL encoding is needed in proxy mode — the proxy receives the raw URL.
- Proxy mode and API mode share the same subscription and credits.
- If you are using your own browser automation via proxy mode, do **not** enable headless browser features (`render=false`).

### 6.3 Go Example — Proxy Mode

```go
package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	token := "YOUR_TOKEN"
	proxyURL, _ := url.Parse(fmt.Sprintf("http://%s:@proxy.scrape.do:8080", token))

	transport := &http.Transport{
		Proxy:           http.ProxyURL(proxyURL),
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Required for proxy mode
	}
	client := &http.Client{Transport: transport}

	resp, err := client.Get("https://httpbin.co/anything")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}
```

### 6.4 Proxy Mode with Parameters

Pass parameters in the password field:

```go
// Use residential proxies from Germany
proxyURL, _ := url.Parse(fmt.Sprintf(
	"http://%s:super=true,geoCode=de@proxy.scrape.do:8080", token,
))
```

---

## 7. Asynchronous API

For batch scraping and large-scale jobs, use the Async API. It runs in a **separate thread pool** (30% of your plan's concurrency, additional to your main concurrency — not deducted from it).

### 7.1 Base URL

```
https://q.scrape.do
```

### 7.2 Authentication

All Async API requests use the `X-Token` header:

```
X-Token: YOUR_TOKEN
```

### 7.3 Create a Job — `POST /api/v1/jobs`

**Request body (JSON):**

```json
{
  "Targets": ["https://example.com/page1", "https://example.com/page2"],
  "Method": "GET",
  "Body": "",
  "GeoCode": "us",
  "RegionalGeoCode": "",
  "Super": true,
  "Headers": {"Accept": "text/html"},
  "ForwardHeaders": false,
  "SessionID": "",
  "Device": "desktop",
  "SetCookies": "",
  "Timeout": 60000,
  "RetryTimeout": 15000,
  "DisableRetry": false,
  "TransparentResponse": false,
  "DisableRedirection": false,
  "Output": "raw",
  "Render": {
    "BlockResources": false,
    "WaitUntil": "domcontentloaded",
    "CustomWait": 1000,
    "WaitSelector": ".content",
    "PlayWithBrowser": [
      {"Action": "Click", "Selector": "#btn"}
    ],
    "ReturnJSON": false,
    "ShowWebsocketRequests": false,
    "ShowFrames": false,
    "Screenshot": false,
    "FullScreenshot": false,
    "ParticularScreenshot": ""
  },
  "WebhookURL": "https://your-server.com/callback",
  "WebhookHeaders": {
    "Authorization": "Bearer your-token"
  }
}
```

All fields except `Targets` are optional. `Targets` is an array of URLs (no URL encoding needed here — they are in a JSON body).

**Response:**

```json
{
  "JobID": "550e8400-e29b-41d4-a716-446655440000",
  "Message": "Job created successfully",
  "TaskIDs": ["660e8400-...", "660e8400-..."]
}
```

### 7.4 Get Job Status — `GET /api/v1/jobs/{jobID}`

**Response:**

```json
{
  "JobID": "550e8400-...",
  "TaskIDs": ["660e8400-..."],
  "Status": "success",
  "StartTime": "2024-01-01T10:00:00Z",
  "EndTime": "2024-01-01T10:00:05Z",
  "AcquiredConcurrency": 5,
  "LimitConcurrency": 10,
  "Canceled": false,
  "Tasks": [
    {
      "TaskID": "660e8400-...",
      "URL": "https://example.com/page1",
      "Status": "success"
    }
  ]
}
```

**Job status values:** `queuing`, `queued`, `pending`, `rotating`, `success`, `error`, `canceled`.

### 7.5 Get Task Result — `GET /api/v1/jobs/{jobID}/{taskID}`

**Response:**

```json
{
  "TaskID": "660e8400-...",
  "JobID": "550e8400-...",
  "URL": "https://example.com/page1",
  "Status": "success",
  "StatusCode": 200,
  "Base64EncodedContent": false,
  "Content": "<html>...</html>",
  "ResponseHeaders": {"Content-Type": "text/html"},
  "Scrape.do": {
    "Credits-Used": "1",
    "Remaining-Credits": "9999"
  },
  "StartTime": "2024-01-01T10:00:00Z",
  "EndTime": "2024-01-01T10:00:05Z",
  "ExpiresAt": "2024-01-02T10:00:05Z",
  "ErrorMessage": ""
}
```

### 7.6 List All Jobs — `GET /api/v1/jobs?page=1&page_size=10`

Returns paginated list with `Jobs`, `TotalCount`, `PageSize`, `PageNumber`, `TotalPages`.

### 7.7 Cancel a Job — `DELETE /api/v1/jobs/{jobID}`

Returns `200` on success, `404` if not found, `406` if already completed/cancelled.

### 7.8 Account Info — `GET /api/v1/me`

```json
{
  "TotalConcurrency": 10,
  "FreeConcurrency": 7,
  "ActiveJobs": 3,
  "AvaliableCredits": 9999
}
```

### 7.9 Async Concurrency Limits by Plan

| Plan       | Main API Concurrency | Async Concurrency (separate pool) |
|------------|---------------------:|----------------------------------:|
| Free       |                    5 |                                 2 |
| Hobby      |                    5 |                                 2 |
| Pro        |                   15 |                                 5 |
| Business   |                   40 |                                12 |
| Advanced   |                  200 |                                60 |
| Enterprise |               Custom |                  30% of plan limit |

### 7.10 Go Example — Async Job Workflow

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const asyncBase = "https://q.scrape.do"

type CreateJobRequest struct {
	Targets []string `json:"Targets"`
	Super   bool     `json:"Super,omitempty"`
	GeoCode string   `json:"GeoCode,omitempty"`
	Output  string   `json:"Output,omitempty"`
}

type CreateJobResponse struct {
	JobID   string   `json:"JobID"`
	Message string   `json:"Message"`
	TaskIDs []string `json:"TaskIDs"`
}

type JobStatus struct {
	JobID  string `json:"JobID"`
	Status string `json:"Status"`
	Tasks  []struct {
		TaskID string `json:"TaskID"`
		URL    string `json:"URL"`
		Status string `json:"Status"`
	} `json:"Tasks"`
}

type TaskResult struct {
	TaskID     string `json:"TaskID"`
	Status     string `json:"Status"`
	StatusCode int    `json:"StatusCode"`
	Content    string `json:"Content"`
	ExpiresAt  string `json:"ExpiresAt"`
}

func asyncRequest(method, path, token string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, asyncBase+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Token", token)
	req.Header.Set("Content-Type", "application/json")
	return http.DefaultClient.Do(req)
}

func main() {
	token := "YOUR_TOKEN"

	// 1. Create a job
	jobReq := CreateJobRequest{
		Targets: []string{
			"https://httpbin.co/anything",
			"https://httpbin.co/headers",
		},
		Super:   true,
		GeoCode: "us",
	}
	payload, _ := json.Marshal(jobReq)
	resp, err := asyncRequest(http.MethodPost, "/api/v1/jobs", token, bytes.NewReader(payload))
	if err != nil {
		fmt.Println("create job failed:", err)
		return
	}
	defer resp.Body.Close()
	var created CreateJobResponse
	json.NewDecoder(resp.Body).Decode(&created)
	fmt.Printf("Job created: %s (%d tasks)\n", created.JobID, len(created.TaskIDs))

	// 2. Poll for completion (exponential backoff)
	delay := 2 * time.Second
	for {
		time.Sleep(delay)
		resp, err := asyncRequest(http.MethodGet, "/api/v1/jobs/"+created.JobID, token, nil)
		if err != nil {
			fmt.Println("poll failed:", err)
			return
		}
		var status JobStatus
		json.NewDecoder(resp.Body).Decode(&status)
		resp.Body.Close()

		fmt.Printf("  status: %s\n", status.Status)
		if status.Status == "success" || status.Status == "error" || status.Status == "canceled" {
			break
		}
		if delay < 30*time.Second {
			delay = delay * 2
		}
	}

	// 3. Retrieve task results
	for _, taskID := range created.TaskIDs {
		path := fmt.Sprintf("/api/v1/jobs/%s/%s", created.JobID, taskID)
		resp, err := asyncRequest(http.MethodGet, path, token, nil)
		if err != nil {
			fmt.Println("task fetch failed:", err)
			continue
		}
		var result TaskResult
		json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		fmt.Printf("Task %s: status=%s code=%d len=%d\n",
			result.TaskID, result.Status, result.StatusCode, len(result.Content))
	}
}
```

---

## 8. Usage Statistics Endpoint

Check your account usage at any time:

```
GET https://api.scrape.do/info?token=YOUR_TOKEN
```

Rate limit: 10 requests per minute (returns `429` if exceeded).

**Response:**

```json
{
  "IsActive": true,
  "ConcurrentRequest": 40,
  "MaxMonthlyRequest": 3500000,
  "RemainingConcurrentRequest": 15,
  "RemainingMonthlyRequest": 2565023
}
```

**Go example:**

```go
func checkUsage(token string) {
	apiURL := fmt.Sprintf("https://api.scrape.do/info?token=%s", token)
	resp, err := http.Get(apiURL)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}
```

---

## 9. Credit Costs

Credits are consumed only on successful responses (status codes: 2xx, 400, 404, 410).

| Request Type                          | Credits |
|---------------------------------------|--------:|
| Standard datacenter request           |       1 |
| Headless browser (datacenter)         |       5 |
| Residential/mobile (`super=true`)     |      10 |
| Residential/mobile + headless browser |      25 |

Some high-difficulty domains may have custom pricing. Use the API Playground to check before scraping at scale.

---

## 10. Status Codes

Scrape.do wraps target responses. By default, it returns its own status codes:

| Code | Meaning                                                              | Credits Charged |
|------|----------------------------------------------------------------------|:---------------:|
| 200  | Successful request                                                   | Yes             |
| 400  | Bad request / invalid parameters                                     | Yes             |
| 404  | Target page not found                                                | Yes             |
| 410  | Target resource gone                                                 | Yes             |
| 401  | Invalid or missing token                                             | No              |
| 429  | Rate limited / concurrency exceeded                                  | No              |
| 500  | Scrape.do internal error                                             | No              |
| 502  | Proxy error / target unreachable                                     | No              |
| 503  | Service temporarily unavailable                                      | No              |

When `transparentResponse=true`, the status code comes directly from the target website instead of Scrape.do's wrapper.

---

## 11. Geo-Targeting

### 11.1 Country-Level (`geoCode`)

Pass an ISO 3166-1 alpha-2 country code. Examples:

- `geoCode=us` — United States
- `geoCode=gb` — Great Britain
- `geoCode=de` — Germany
- `geoCode=uy` — Uruguay
- `geoCode=ar` — Argentina
- `geoCode=br` — Brazil
- `geoCode=jp` — Japan

**Datacenter proxies** support ~50 countries (requires Pro plan).
**Residential proxies** (`super=true`) support 150+ countries.

If `super=true` is set without a `geoCode`, the system defaults to `us`.

### 11.2 Regional (`regionalGeoCode`)

Target a continent instead of a specific country. Use when you need broad geographic targeting.

---

## 12. Sticky Sessions

To reuse the same IP across multiple requests (e.g., for multi-page navigation or logged-in sessions), pass a `sessionId` parameter:

```go
apiURL := fmt.Sprintf(
	"https://api.scrape.do/?token=%s&url=%s&sessionId=12345",
	token, targetURL,
)
```

The same `sessionId` value will route through the same IP for the duration of the session's lifetime.

---

## 13. Webhook / Callback

Instead of waiting for a synchronous response, provide a `callback` URL and Scrape.do will POST the result to it when ready:

```go
callbackURL := url.QueryEscape("https://your-server.com/webhook")
apiURL := fmt.Sprintf(
	"https://api.scrape.do/?token=%s&url=%s&callback=%s",
	token, targetURL, callbackURL,
)
```

---

## 14. Go Client Design Patterns

**Convention:** Import the `scrapedo` package with the alias `sc` throughout your codebase:

```go
import sc "github.com/yourorg/scrapedo"
```

### 14.1 Reusable Client Struct

```go
package scrapedo

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	Token      string
	HTTPClient *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		Token: token,
		HTTPClient: &http.Client{
			Timeout: 120 * time.Second, // Scrape.do max timeout is 120s
		},
	}
}

// Scrape performs a synchronous scrape via API mode.
func (c *Client) Scrape(targetURL string, opts ...Option) ([]byte, int, error) {
	params := defaultParams()
	for _, o := range opts {
		o(&params)
	}

	q := url.Values{}
	q.Set("token", c.Token)
	q.Set("url", targetURL) // url.Values.Encode() handles encoding
	params.apply(&q)

	apiURL := "https://api.scrape.do/?" + q.Encode()

	resp, err := c.HTTPClient.Get(apiURL)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read failed: %w", err)
	}
	return body, resp.StatusCode, nil
}

// Params holds optional API parameters.
type Params struct {
	Super           bool
	GeoCode         string
	Render          bool
	Device          string
	Timeout         int
	Output          string
	CustomWait      int
	WaitSelector    string
	BlockResources  *bool // pointer so we can distinguish "not set" from "false"
	SessionID       int
}

func defaultParams() Params {
	return Params{
		Device:  "desktop",
		Timeout: 60000,
		Output:  "raw",
	}
}

func (p *Params) apply(q *url.Values) {
	if p.Super {
		q.Set("super", "true")
	}
	if p.GeoCode != "" {
		q.Set("geoCode", p.GeoCode)
	}
	if p.Render {
		q.Set("render", "true")
	}
	if p.Device != "desktop" && p.Device != "" {
		q.Set("device", p.Device)
	}
	if p.Timeout != 60000 && p.Timeout > 0 {
		q.Set("timeout", fmt.Sprintf("%d", p.Timeout))
	}
	if p.Output != "raw" && p.Output != "" {
		q.Set("output", p.Output)
	}
	if p.CustomWait > 0 {
		q.Set("customWait", fmt.Sprintf("%d", p.CustomWait))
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
		q.Set("sessionId", fmt.Sprintf("%d", p.SessionID))
	}
}

// Option is a functional option for Scrape calls.
type Option func(*Params)

func WithSuper() Option           { return func(p *Params) { p.Super = true } }
func WithGeoCode(c string) Option { return func(p *Params) { p.GeoCode = c } }
func WithRender() Option          { return func(p *Params) { p.Render = true } }
func WithDevice(d string) Option  { return func(p *Params) { p.Device = d } }
func WithTimeout(ms int) Option   { return func(p *Params) { p.Timeout = ms } }
func WithMarkdown() Option        { return func(p *Params) { p.Output = "markdown" } }
func WithCustomWait(ms int) Option { return func(p *Params) { p.CustomWait = ms } }
func WithWaitSelector(s string) Option { return func(p *Params) { p.WaitSelector = s } }
func WithSession(id int) Option   { return func(p *Params) { p.SessionID = id } }
func WithBlockResources(b bool) Option {
	return func(p *Params) { p.BlockResources = &b }
}
```

**Usage:**

```go
client := sc.NewClient("YOUR_TOKEN")

// Simple datacenter scrape
body, status, err := client.Scrape("https://example.com")

// Residential proxy from Uruguay with JS rendering
body, status, err := client.Scrape("https://example.com",
	sc.WithSuper(),
	sc.WithGeoCode("uy"),
	sc.WithRender(),
	sc.WithCustomWait(3000),
)

// Get markdown output for LLM processing
body, status, err := client.Scrape("https://example.com",
	sc.WithRender(),
	sc.WithMarkdown(),
)
```

### 14.2 Concurrent Scraping with Rate Limiting

```go
func (c *Client) ScrapeMany(urls []string, concurrency int, opts ...Option) []ScrapeResult {
	results := make([]ScrapeResult, len(urls))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, u := range urls {
		wg.Add(1)
		go func(idx int, target string) {
			defer wg.Done()
			sem <- struct{}{}        // acquire
			defer func() { <-sem }() // release

			body, status, err := c.Scrape(target, opts...)
			results[idx] = ScrapeResult{
				URL:        target,
				Body:       body,
				StatusCode: status,
				Err:        err,
			}
		}(i, u)
	}
	wg.Wait()
	return results
}

type ScrapeResult struct {
	URL        string
	Body       []byte
	StatusCode int
	Err        error
}
```

**Important:** Respect your plan's concurrency limits. Check via the usage statistics endpoint before launching bulk jobs. Each headless browser request consumes 5 concurrency slots.

---

## 15. Troubleshooting — Escalation Steps

If you are getting blocked or receiving empty/incorrect content, follow this sequence:

1. **Enable residential proxies** — Add `super=true` and set an appropriate `geoCode`.
2. **Enable headless browser** — Add `render=true` to render JavaScript.
3. **Unblock resources** — Set `blockResources=false` (some sites detect blocked resources).
4. **Add wait time** — Set `customWait=2000` (or higher) to let dynamic content load.
5. **Wait for a specific element** — Use `waitSelector=.your-selector` to wait for the content you need.
6. **Contact support** — If none of the above works, contact support@scrape.do with your request details.

---

## 16. Key Differences from Their JS Examples

The official documentation defaults to JavaScript/Node.js examples. Key differences when using Go:

1. **URL encoding**: Use `url.QueryEscape()` or `url.Values.Encode()` instead of `encodeURIComponent()`.
2. **HTTP client**: Use `net/http` with `http.Client{}`. The standard library is sufficient — no need for external dependencies.
3. **Response reading**: Use `io.ReadAll()` (Go 1.16+). The older `ioutil.ReadAll()` shown in their Go snippets is deprecated.
4. **Proxy mode**: Use `http.Transport{Proxy: http.ProxyURL(...)}` with `TLSClientConfig: &tls.Config{InsecureSkipVerify: true}`.
5. **Async API**: Use `encoding/json` for marshalling/unmarshalling job requests and responses. Set `X-Token` header instead of `token` query param.
6. **Timeouts**: Set `http.Client.Timeout` to at least match your Scrape.do timeout parameter (default 60s, max 120s), plus network overhead.

---

## 17. Quick Reference — Common Recipes

```go
// Basic scrape
"https://api.scrape.do/?token=TOKEN&url=ENCODED_URL"

// With JS rendering
"...&render=true"

// With residential proxy from specific country
"...&super=true&geoCode=us"

// With custom headers
"...&customHeaders=true"  // then set headers on the http.Request

// Mobile device emulation
"...&device=mobile"

// Markdown output (good for LLM pipelines)
"...&output=markdown"

// Screenshot
"...&render=true&screenShot=true"

// Browser interaction (click + wait)
"...&render=true&playWithBrowser=ENCODED_JSON"

// Sticky session
"...&sessionId=12345"

// Disable redirects
"...&disableRedirection=true"

// Screenshot (viewport)
"...&render=true&screenShot=true&returnJSON=true"

// Screenshot (full page)
"...&render=true&fullScreenShot=true&returnJSON=true"

// Screenshot (specific element)
"...&render=true&particularScreenShot=CSS_SELECTOR&returnJSON=true"

// Google Search API — structured SERP JSON
"https://api.scrape.do/plugin/google/search?token=TOKEN&q=QUERY&hl=en&gl=us"

// Google Search API — page 2
"...&start=10"

// Google AI Mode — AI-generated response
"https://api.scrape.do/plugin/google/search/ai-mode?token=TOKEN&q=QUERY"

// Async batch job
// POST https://q.scrape.do/api/v1/jobs with X-Token header and JSON body

// Image extraction — list all images on a page
// refs, _ := sc.ParseImages(htmlBody, targetURL)

// Image extraction — download all embedded images
// imgs, _ := client.ScrapeAndDownloadAllImages(ctx, url, sc.ImageDownloadConfig{}, opts...)

// Image extraction — by ID or src pattern
// imgs, _ := client.ScrapeAndDownloadSelectedImages(ctx, url,
//     sc.ImageSelector{IDs: []string{"hero"}, SrcContains: []string{"/photos/"}}, cfg)

// Image extraction — by ordinal (0-based position in HTML)
// imgs, _ := client.ScrapeAndDownloadByOrdinal(ctx, url, []int{1, 2}, cfg)

// Image extraction — filter out UI chrome before downloading
// contentRefs := sc.SkipUIImages(allRefs)
```

---

## 18. Screenshot API

The screenshot functionality requires `render=true` (headless browser). There are three modes, and all three require `returnJSON=true` to receive the image data in the response.

### 18.1 Screenshot Types

| Parameter              | Value    | Description                                      |
|------------------------|----------|--------------------------------------------------|
| `screenShot`           | `true`   | Capture the visible viewport (default 1920×1080). |
| `fullScreenShot`       | `true`   | Capture the entire page (scrolled to bottom).     |
| `particularScreenShot` | CSS selector | Capture only the element matching the selector.  |

All three are mutually exclusive query parameters. The response includes the screenshot as base64-encoded image data within the JSON response body.

### 18.2 Go Examples

**Viewport screenshot:**

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

func main() {
	token := "YOUR_TOKEN"
	targetURL := url.QueryEscape("https://example.com")
	apiURL := fmt.Sprintf(
		"https://api.scrape.do/?token=%s&url=%s&render=true&screenShot=true&returnJSON=true",
		token, targetURL,
	)

	resp, err := http.Get(apiURL)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// The response is JSON containing the screenshot data.
	// Parse it to extract the base64 image.
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		// If not JSON, the body itself may be the image bytes
		os.WriteFile("screenshot.png", body, 0644)
		return
	}
	fmt.Println(string(body))
}
```

**Full-page screenshot:**

```go
apiURL := fmt.Sprintf(
	"https://api.scrape.do/?token=%s&url=%s&render=true&fullScreenShot=true&returnJSON=true",
	token, targetURL,
)
```

**Element-specific screenshot:**

```go
// Capture only the <h1> element
apiURL := fmt.Sprintf(
	"https://api.scrape.do/?token=%s&url=%s&render=true&particularScreenShot=h1&returnJSON=true",
	token, targetURL,
)
```

### 18.3 Screenshots in Browser Interactions

Screenshots can also be taken mid-sequence within `playWithBrowser` actions. This requires `returnJSON=true`:

```json
[
  { "Action": "Click", "Selector": "#load-content" },
  { "Action": "Wait", "Timeout": 2000 },
  { "Action": "ScreenShot" },
  { "Action": "ScrollY", "Value": 500 },
  { "Action": "ScreenShot", "fullScreenShot": "true" },
  { "Action": "ScreenShot", "particularScreenShot": "#results" }
]
```

### 18.4 Key Constraints

- `blockResources` must be `false` when taking screenshots (images/CSS need to load for the capture to be meaningful).
- Each render request consumes 5 concurrency slots.
- Screenshots add to the response size — plan for larger payloads.
- Viewport dimensions default to 1920×1080; override with `width` and `height` parameters if needed.

---

## 19. Google Search API

A specialised plugin that scrapes Google SERPs and returns fully parsed, structured JSON. No HTML parsing needed — organic results, ads, knowledge graphs, local packs, video results, related questions, and 10+ more result types are extracted and categorised.

### 19.1 Endpoints

| Endpoint                                   | Method | Credits | Description                                      |
|--------------------------------------------|--------|--------:|--------------------------------------------------|
| `/plugin/google/search`                    | GET    |  Standard| Structured SERP results as JSON                  |
| `/plugin/google/search/ai-mode`            | GET    |      10 | Google AI Mode — full AI-generated response       |
| `/plugin/google/search` (AI Overview)      | GET    |       5 | Deferred AI Overview follow-up (async)            |

Base URL: `https://api.scrape.do`

### 19.2 Search Endpoint — `GET /plugin/google/search`

#### Required Parameters

| Parameter | Type   | Description                                           |
|-----------|--------|-------------------------------------------------------|
| `token`   | string | API authentication token.                             |
| `q`       | string | Search query (URL-encode spaces: `pizza+new+york`).   |

#### General Parameters

| Parameter      | Type    | Default   | Description                                          |
|----------------|---------|-----------|------------------------------------------------------|
| `device`       | string  | `desktop` | `desktop` or `mobile`.                               |
| `start`        | int     | `0`       | Pagination offset. `0`=page 1, `10`=page 2, `20`=page 3. |
| `include_html` | bool    | `false`   | Include raw Google HTML in the `html` response field. |

#### Localisation and Geo-Targeting

| Parameter       | Type   | Default      | Description                                          |
|-----------------|--------|--------------|------------------------------------------------------|
| `hl`            | string | `en`         | Host language (Google UI language). ISO 639-1.        |
| `gl`            | string | `us`         | Geo location (country perspective). ISO 3166-1 alpha-2.|
| `google_domain` | string | `google.com` | Regional Google domain (84 supported). E.g., `google.co.uk`, `google.de`, `google.com.ar`. |
| `location`      | string | (none)       | Canonical location string, auto-encoded to UULE. E.g., `"Montevideo,Montevideo,Uruguay"`. |
| `uule`          | string | (none)       | Pre-encoded UULE string. Takes priority over `location`. |

#### Result Filtering

| Parameter     | Type   | Default | Description                                          |
|---------------|--------|---------|------------------------------------------------------|
| `lr`          | string | (none)  | **Strict** language filter. Format: `lang_XX` (e.g., `lang_en`, `lang_es`). |
| `cr`          | string | (none)  | **Strict** country filter. Format: `countryXX` (e.g., `countryUS`, `countryUY`). |
| `safe`        | string | (none)  | SafeSearch: `active` to filter adult content.         |
| `nfpr`        | bool   | `false` | Disable Google's automatic spelling correction.       |
| `filter`      | string | (none)  | `0` to disable "Similar/Omitted Results" filters.     |
| `time_period` | string | (none)  | Time filter: `last_hour`, `last_day`, `last_week`, `last_month`, `last_year`. |

**Key distinction:** `hl`/`gl` are *hints* to Google. `lr`/`cr` are *strict filters* — only results matching the specified language/country are returned.

#### Go Example — Google Search

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type SearchResult struct {
	SearchParameters  SearchParams      `json:"search_parameters"`
	SearchInformation SearchInfo        `json:"search_information"`
	OrganicResults    []OrganicResult   `json:"organic_results"`
	RelatedQuestions  []RelatedQuestion `json:"related_questions"`
	RelatedSearches   []RelatedSearch   `json:"related_searches"`
	Pagination        *Pagination       `json:"pagination"`
}

type SearchParams struct {
	Q            string `json:"q"`
	HL           string `json:"hl"`
	GL           string `json:"gl"`
	Device       string `json:"device"`
	Start        int    `json:"start"`
	GoogleDomain string `json:"google_domain"`
}

type SearchInfo struct {
	TotalResults      int     `json:"total_results"`
	TimeTakenDisplayed float64 `json:"time_taken_displayed"`
	QueryDisplayed    string  `json:"query_displayed"`
}

type OrganicResult struct {
	Position      int      `json:"position"`
	Title         string   `json:"title"`
	Link          string   `json:"link"`
	DisplayedLink string   `json:"displayed_link"`
	Snippet       string   `json:"snippet"`
	Source        string   `json:"source"`
	Date          string   `json:"date,omitempty"`
}

type RelatedQuestion struct {
	Question string `json:"question"`
}

type RelatedSearch struct {
	Query string `json:"query"`
	Link  string `json:"link"`
}

type Pagination struct {
	Current int    `json:"current"`
	Next    string `json:"next"`
}

func main() {
	token := "YOUR_TOKEN"

	params := url.Values{}
	params.Set("token", token)
	params.Set("q", "pizza new york")
	params.Set("hl", "en")
	params.Set("gl", "us")
	params.Set("device", "desktop")

	apiURL := "https://api.scrape.do/plugin/google/search?" + params.Encode()

	resp, err := http.Get(apiURL)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result SearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Println("parse error:", err)
		fmt.Println(string(body))
		return
	}

	fmt.Printf("Query: %s (%d results in %.2fs)\n",
		result.SearchInformation.QueryDisplayed,
		result.SearchInformation.TotalResults,
		result.SearchInformation.TimeTakenDisplayed,
	)
	for _, r := range result.OrganicResults {
		fmt.Printf("  %d. %s\n     %s\n", r.Position, r.Title, r.Link)
	}
}
```

#### Pagination

Increment `start` by 10 for each page:

```go
// Page 1
params.Set("start", "0")
// Page 2
params.Set("start", "10")
// Page 3
params.Set("start", "20")
```

#### Response Structure — Top-Level Fields

| Field                    | Type   | When Empty | Description                                     |
|--------------------------|--------|------------|-------------------------------------------------|
| `search_parameters`      | object | always     | Echo of request parameters.                      |
| `search_information`     | object | always     | Metadata: total results, timing, detected location. |
| `organic_results`        | array  | `[]`       | Standard web results.                            |
| `top_ads`                | array  | `[]`       | Sponsored results above organic.                 |
| `bottom_ads`             | array  | `[]`       | Sponsored results below organic.                 |
| `top_stories`            | array  | `[]`       | News carousel.                                   |
| `related_questions`      | array  | `[]`       | "People Also Ask" questions.                     |
| `related_searches`       | array  | `[]`       | Related query suggestions.                       |
| `navigation`             | array  | `[]`       | Search type tabs (All, Images, News, etc.).       |
| `video_results`          | array  | `[]`       | Video results section.                           |
| `discussions_and_forums` | array  | `[]`       | Forum/Reddit-style results.                      |
| `local_map`              | object | `null`     | Map widget with link and thumbnail.              |
| `local_results`          | object | `null`     | Local business listings (map pack).              |
| `knowledge_graph`        | object | `null`     | Knowledge panel for entities.                    |
| `pagination`             | object | `null`     | Pagination links.                                |
| `html`                   | string | omitted    | Raw HTML (only with `include_html=true`).        |

Array fields return `[]` when empty (never `null`). Object fields return `null` when absent.

#### Key Response Types — Field Summary

**`organic_results[]`**: `position`, `title`, `link`, `displayed_link`, `snippet`, `snippet_highlighted_words`, `source`, `date`, `sitelinks`, `rich_snippet`.

**`top_ads[]` / `bottom_ads[]`**: `position`, `title`, `url`, `displayed_url`, `description`, `phone`.

**`knowledge_graph`**: `title`, `type`, `knowledge_graph_type`, `kgmid`, `description`, `source`, `header_images`, `facts`, `rating`, `review_count`, `address`, `phone`, `website`, `open_hours`, `local_map`, `social_media`, `related_topics`, `user_reviews`. Fields vary by entity type.

**`local_results`**: `places[]` (with `position`, `title`, `rating`, `price`), `more_locations_link`.

**`video_results[]`**: `position`, `title`, `url`, `source`, `duration`.

**`discussions_and_forums[]`**: `position`, `title`, `link`, `source`, `date`, `community`.

### 19.3 AI Mode Endpoint — `GET /plugin/google/search/ai-mode`

Returns Google's AI-generated conversational response as structured JSON, rather than traditional SERP links. Best for informational, research, and comparison queries.

**Cost:** 10 credits per request.

#### Parameters

Same as the Search endpoint (`token`, `q`, `device`, `hl`, `gl`, `google_domain`, `location`, `uule`, `safe`, `include_html`) but **without** pagination (`start`), result filtering (`lr`, `cr`, `nfpr`, `filter`, `time_period`).

#### Go Example — AI Mode

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type AITextBlock struct {
	Type             string          `json:"type"` // "heading", "paragraph", "list", "ordered_list", "reference_cards"
	Snippet          string          `json:"snippet,omitempty"`
	Level            int             `json:"level,omitempty"`             // heading level
	SnippetLinks     []SnippetLink   `json:"snippet_links,omitempty"`
	List             []AIListItem    `json:"list,omitempty"`
	Cards            []ReferenceCard `json:"cards,omitempty"`
	ReferenceIndexes []int           `json:"reference_indexes,omitempty"`
}

type SnippetLink struct {
	Text string `json:"text"`
	Link string `json:"link"`
}

type AIListItem struct {
	Snippet          string        `json:"snippet"`
	SnippetLinks     []SnippetLink `json:"snippet_links,omitempty"`
	List             []AIListItem  `json:"list,omitempty"` // nested sub-items
	ReferenceIndexes []int         `json:"reference_indexes,omitempty"`
}

type ReferenceCard struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Snippet string `json:"snippet,omitempty"`
}

type AIReference struct {
	Title      string `json:"title"`
	Link       string `json:"link"`
	Snippet    string `json:"snippet"`
	Source     string `json:"source"`
	SourceIcon string `json:"source_icon,omitempty"`
	Thumbnail  string `json:"thumbnail,omitempty"`
	Index      int    `json:"index"`
}

type ShoppingResult struct {
	Title          string  `json:"title"`
	ProductLink    string  `json:"product_link"`
	Thumbnail      string  `json:"thumbnail,omitempty"`
	Price          string  `json:"price,omitempty"`
	ExtractedPrice float64 `json:"extracted_price,omitempty"`
	OldPrice       string  `json:"old_price,omitempty"`
	Source         string  `json:"source,omitempty"`
	Rating         float64 `json:"rating,omitempty"`
	Reviews        int     `json:"reviews,omitempty"`
	Index          int     `json:"index"`
}

type AIModeResponse struct {
	SearchParameters map[string]interface{} `json:"search_parameters"`
	TextBlocks       []AITextBlock          `json:"text_blocks"`
	References       []AIReference          `json:"references"`
	ShoppingResults  []ShoppingResult       `json:"shopping_results"`
}

func main() {
	token := "YOUR_TOKEN"

	params := url.Values{}
	params.Set("token", token)
	params.Set("q", "best noise cancelling headphones 2025")
	params.Set("hl", "en")
	params.Set("gl", "us")

	apiURL := "https://api.scrape.do/plugin/google/search/ai-mode?" + params.Encode()

	resp, err := http.Get(apiURL)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result AIModeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Println("parse error:", err)
		return
	}

	fmt.Printf("AI Mode response: %d text blocks, %d references, %d shopping results\n",
		len(result.TextBlocks), len(result.References), len(result.ShoppingResults))

	for _, block := range result.TextBlocks {
		switch block.Type {
		case "heading":
			fmt.Printf("\n## %s\n", block.Snippet)
		case "paragraph":
			fmt.Println(block.Snippet)
		case "list", "ordered_list":
			for _, item := range block.List {
				fmt.Printf("  - %s\n", item.Snippet)
			}
		}
	}
}
```

#### AI Mode Response Structure

| Field               | Type  | When Empty | Description                                      |
|---------------------|-------|------------|--------------------------------------------------|
| `search_parameters` | object| always     | Echo of request parameters.                       |
| `text_blocks`       | array | `[]`       | Ordered content blocks forming the AI response.   |
| `references`        | array | `[]`       | Sources cited by the AI, indexed by `reference_indexes` in text blocks. |
| `shopping_results`  | array | `[]`       | Product results with pricing (commercial queries). |
| `html`              | string| omitted    | Raw HTML (only with `include_html=true`).         |

**Text block types:** `heading` (with `level`), `paragraph`, `list`, `ordered_list`, `reference_cards`.

**AI Mode vs AI Overview:** AI Overview appears as an optional panel within standard SERP results from `/plugin/google/search`. AI Mode (`/plugin/google/search/ai-mode`) is a dedicated endpoint that returns a full AI-generated response as the primary content, with richer structure (headings, ordered lists, reference cards, shopping results).

### 19.4 Error Codes

| Status | Error                          | Description                                    |
|--------|--------------------------------|------------------------------------------------|
| `400`  | `token is required`            | Missing authentication token.                  |
| `400`  | `q (search query) is required` | Missing search query.                          |
| `400`  | `device must be one of: desktop, mobile` | Invalid device value.                |
| `400`  | `invalid google_domain`        | Domain not in the supported list.              |
| `400`  | `start must be a non-negative integer` | Invalid pagination offset.             |
| `502`  | `request failed`               | Upstream Google request failed — retry.         |
| `502`  | `unexpected response`          | Unparseable upstream response.                 |
| `500`  | `decompression failed`         | Response decompression error.                  |
| `500`  | `failed to parse search results` | HTML parsing failure.                        |
| `404`  | `session not found`            | AI Overview session key invalid or expired.    |

### 19.5 Response Format Notes

- Responses are gzip-compressed (minimum 2KB).
- Array fields always return `[]` when empty, never `null`.
- Object fields return `null` when absent.
- The `html` field is entirely omitted unless `include_html=true`.
- Parameter keys are case-insensitive (`q`, `Q`, `hl`, `HL` all work).

## 20. Image Extraction and Download Patterns

Scrape.do has no built-in image extraction endpoint. Downloading embedded images requires a two-pass approach: scrape the HTML via Scrape.do, parse out image references, then fetch the image bytes — either directly or through Scrape.do again if the images are behind anti-bot protection.

This section provides composable building blocks. All code assumes `import sc "github.com/yourorg/scrapedo"` as the package alias.

### 20.1 Image Reference Types

After parsing HTML, each discovered image is represented as:

```go
package scrapedo

// ImageRef describes an image found in an HTML document.
type ImageRef struct {
	// Ordinal is the 0-based position of this <img> in document order.
	Ordinal int

	// Src is the resolved absolute URL of the image.
	Src string

	// ID is the HTML id attribute, empty if absent.
	ID string

	// Alt is the alt text, empty if absent.
	Alt string

	// Classes holds the CSS class list, nil if absent.
	Classes []string

	// Width and Height from the HTML attributes (0 if absent or unparseable).
	Width  int
	Height int
}

// DownloadedImage pairs a reference with its fetched bytes.
type DownloadedImage struct {
	Ref         ImageRef
	Data        []byte
	ContentType string
	Err         error
}
```

### 20.2 HTML Image Parser

Extracts all `<img>` elements from HTML, resolving relative `src` URLs against the page's base URL.

```go
package scrapedo

import (
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// ParseImages extracts ImageRef entries from raw HTML.
// baseURL is the page URL, used to resolve relative src attributes.
func ParseImages(htmlBody []byte, baseURL string) ([]ImageRef, error) {
	doc, err := html.Parse(strings.NewReader(string(htmlBody)))
	if err != nil {
		return nil, fmt.Errorf("html parse: %w", err)
	}

	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("base url parse: %w", err)
	}

	var refs []ImageRef
	ordinal := 0

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "img" {
			ref := ImageRef{Ordinal: ordinal}
			ordinal++

			for _, a := range n.Attr {
				switch a.Key {
				case "src":
					if resolved, err := base.Parse(a.Val); err == nil {
						ref.Src = resolved.String()
					}
				case "id":
					ref.ID = a.Val
				case "alt":
					ref.Alt = a.Val
				case "class":
					ref.Classes = strings.Fields(a.Val)
				case "width":
					ref.Width, _ = strconv.Atoi(a.Val)
				case "height":
					ref.Height, _ = strconv.Atoi(a.Val)
				}
			}

			// Only include images with a resolvable src.
			if ref.Src != "" {
				refs = append(refs, ref)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return refs, nil
}
```

**Dependency:** `golang.org/x/net/html` — add with `go get golang.org/x/net`.

### 20.3 General Image Downloader Pool

A concurrency-limited, timeout-aware pool that fetches a slice of URLs and returns results. This is the engine behind all the higher-level functions.

```go
package scrapedo

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// ImageDownloadConfig controls pool behaviour.
type ImageDownloadConfig struct {
	// Concurrency is the maximum number of parallel downloads.
	// Default: 4.
	Concurrency int

	// Timeout is the per-image download timeout.
	// Default: 30s.
	Timeout time.Duration

	// RetryCount is the number of retries on transient failure (5xx, timeout).
	// Default: 2 (total attempts = 1 + RetryCount).
	RetryCount int

	// RetryDelay is the base delay between retries (doubled on each attempt).
	// Default: 1s.
	RetryDelay time.Duration

	// HTTPClient is an optional pre-configured client. If nil, a default
	// client with the configured Timeout is created.
	// Use a client with a Scrape.do proxy transport if images are behind
	// anti-bot protection.
	HTTPClient *http.Client

	// UserAgent overrides the default User-Agent header.
	UserAgent string
}

func (c *ImageDownloadConfig) defaults() {
	if c.Concurrency <= 0 {
		c.Concurrency = 4
	}
	if c.Timeout <= 0 {
		c.Timeout = 30 * time.Second
	}
	if c.RetryCount < 0 {
		c.RetryCount = 0
	}
	if c.RetryDelay <= 0 {
		c.RetryDelay = 1 * time.Second
	}
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{Timeout: c.Timeout}
	}
	if c.UserAgent == "" {
		c.UserAgent = "Mozilla/5.0 (compatible; ScrapedoImageFetcher/1.0)"
	}
}

// DownloadImages fetches all provided image refs concurrently.
// The returned slice preserves the input order.
// The parent context can be used for cancellation of the entire batch.
func DownloadImages(ctx context.Context, refs []ImageRef, cfg ImageDownloadConfig) []DownloadedImage {
	cfg.defaults()

	results := make([]DownloadedImage, len(refs))
	sem := make(chan struct{}, cfg.Concurrency)
	var wg sync.WaitGroup

	for i, ref := range refs {
		wg.Add(1)
		go func(idx int, r ImageRef) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[idx] = DownloadedImage{Ref: r, Err: ctx.Err()}
				return
			}

			data, contentType, err := fetchWithRetry(ctx, cfg, r.Src)
			results[idx] = DownloadedImage{
				Ref:         r,
				Data:        data,
				ContentType: contentType,
				Err:         err,
			}
		}(i, ref)
	}
	wg.Wait()
	return results
}

func fetchWithRetry(ctx context.Context, cfg ImageDownloadConfig, rawURL string) ([]byte, string, error) {
	var lastErr error

	for attempt := 0; attempt <= cfg.RetryCount; attempt++ {
		if attempt > 0 {
			delay := cfg.RetryDelay * time.Duration(1<<(attempt-1)) // exponential
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, "", ctx.Err()
			}
		}

		reqCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
		if err != nil {
			cancel()
			return nil, "", fmt.Errorf("bad url %q: %w", rawURL, err)
		}
		req.Header.Set("User-Agent", cfg.UserAgent)

		resp, err := cfg.HTTPClient.Do(req)
		if err != nil {
			cancel()
			lastErr = fmt.Errorf("fetch %q attempt %d: %w", rawURL, attempt+1, err)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()

		if err != nil {
			lastErr = fmt.Errorf("read %q attempt %d: %w", rawURL, attempt+1, err)
			continue
		}

		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("fetch %q attempt %d: HTTP %d", rawURL, attempt+1, resp.StatusCode)
			continue
		}

		if resp.StatusCode >= 400 {
			return nil, "", fmt.Errorf("fetch %q: HTTP %d (non-retryable)", rawURL, resp.StatusCode)
		}

		return body, resp.Header.Get("Content-Type"), nil
	}

	return nil, "", lastErr
}
```

### 20.4 Download All Embedded Images

Scrapes a page via Scrape.do, parses all `<img>` elements, and downloads them.

```go
package scrapedo

import (
	"context"
	"fmt"
)

// ScrapeAndDownloadAllImages fetches a page via Scrape.do, extracts every
// <img> element, and downloads them using the image pool.
func (c *Client) ScrapeAndDownloadAllImages(
	ctx context.Context,
	targetURL string,
	imgCfg ImageDownloadConfig,
	opts ...Option,
) ([]DownloadedImage, error) {
	htmlBody, status, err := c.Scrape(targetURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("scrape: %w", err)
	}
	if status >= 400 {
		return nil, fmt.Errorf("scrape returned HTTP %d", status)
	}

	refs, err := ParseImages(htmlBody, targetURL)
	if err != nil {
		return nil, fmt.Errorf("parse images: %w", err)
	}
	if len(refs) == 0 {
		return nil, nil
	}

	return DownloadImages(ctx, refs, imgCfg), nil
}
```

**Usage:**

```go
client := sc.NewClient("YOUR_TOKEN")
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

imgs, err := client.ScrapeAndDownloadAllImages(ctx,
	"https://example.com/product/123",
	sc.ImageDownloadConfig{Concurrency: 6, Timeout: 15 * time.Second},
	sc.WithRender(),            // JS-rendered page
	sc.WithBlockResources(false), // let images load in the browser too
)
if err != nil {
	log.Fatal(err)
}

for _, img := range imgs {
	if img.Err != nil {
		log.Printf("FAIL [%d] %s: %v", img.Ref.Ordinal, img.Ref.Src, img.Err)
		continue
	}
	log.Printf("OK   [%d] %s (%s, %d bytes)",
		img.Ref.Ordinal, img.Ref.Src, img.ContentType, len(img.Data))
}
```

### 20.5 Download Specific Images by ID or Src

Filter the parsed image list by HTML `id` attribute or by `src` substring before downloading. Useful when you know the element identifiers from the page structure.

```go
package scrapedo

import (
	"context"
	"fmt"
	"strings"
)

// ImageSelector describes which images to keep from the full set.
type ImageSelector struct {
	// IDs matches images whose HTML id attribute is in this set.
	// Case-sensitive. An image matches if its id equals any entry.
	IDs []string

	// SrcContains matches images whose resolved src URL contains
	// any of these substrings. Case-insensitive.
	SrcContains []string
}

// filterBySelector returns refs matching the selector. An empty selector
// matches nothing (returns nil).
func filterBySelector(refs []ImageRef, sel ImageSelector) []ImageRef {
	if len(sel.IDs) == 0 && len(sel.SrcContains) == 0 {
		return nil
	}

	idSet := make(map[string]struct{}, len(sel.IDs))
	for _, id := range sel.IDs {
		idSet[id] = struct{}{}
	}

	var out []ImageRef
	for _, r := range refs {
		if _, ok := idSet[r.ID]; ok && r.ID != "" {
			out = append(out, r)
			continue
		}
		srcLower := strings.ToLower(r.Src)
		for _, sub := range sel.SrcContains {
			if strings.Contains(srcLower, strings.ToLower(sub)) {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// ScrapeAndDownloadSelectedImages fetches a page, then downloads only
// the images matching the selector.
func (c *Client) ScrapeAndDownloadSelectedImages(
	ctx context.Context,
	targetURL string,
	sel ImageSelector,
	imgCfg ImageDownloadConfig,
	opts ...Option,
) ([]DownloadedImage, error) {
	htmlBody, status, err := c.Scrape(targetURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("scrape: %w", err)
	}
	if status >= 400 {
		return nil, fmt.Errorf("scrape returned HTTP %d", status)
	}

	allRefs, err := ParseImages(htmlBody, targetURL)
	if err != nil {
		return nil, fmt.Errorf("parse images: %w", err)
	}

	selected := filterBySelector(allRefs, sel)
	if len(selected) == 0 {
		return nil, nil
	}

	return DownloadImages(ctx, selected, imgCfg), nil
}
```

**Usage:**

```go
// Download only the product hero image and the brand logo
imgs, err := client.ScrapeAndDownloadSelectedImages(ctx,
	"https://example.com/product/123",
	sc.ImageSelector{
		IDs:         []string{"hero-image", "brand-logo"},
		SrcContains: []string{"/product-photos/"},
	},
	sc.ImageDownloadConfig{Concurrency: 4},
	sc.WithRender(),
)
```

### 20.6 Download Specific Images by Ordinal Position

Select images by their 0-based position in the HTML document tree. This is useful when pages have a predictable layout but no stable IDs — e.g., "the 3rd image is always the profile picture."

```go
package scrapedo

import (
	"context"
	"fmt"
)

// filterByOrdinals returns refs whose Ordinal is in the provided set.
// Ordinals are 0-based.
func filterByOrdinals(refs []ImageRef, ordinals []int) []ImageRef {
	if len(ordinals) == 0 {
		return nil
	}

	wanted := make(map[int]struct{}, len(ordinals))
	for _, o := range ordinals {
		wanted[o] = struct{}{}
	}

	var out []ImageRef
	for _, r := range refs {
		if _, ok := wanted[r.Ordinal]; ok {
			out = append(out, r)
		}
	}
	return out
}

// ScrapeAndDownloadByOrdinal fetches a page, then downloads only the
// images at the specified ordinal positions (0-based).
func (c *Client) ScrapeAndDownloadByOrdinal(
	ctx context.Context,
	targetURL string,
	ordinals []int,
	imgCfg ImageDownloadConfig,
	opts ...Option,
) ([]DownloadedImage, error) {
	htmlBody, status, err := c.Scrape(targetURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("scrape: %w", err)
	}
	if status >= 400 {
		return nil, fmt.Errorf("scrape returned HTTP %d", status)
	}

	allRefs, err := ParseImages(htmlBody, targetURL)
	if err != nil {
		return nil, fmt.Errorf("parse images: %w", err)
	}

	selected := filterByOrdinals(allRefs, ordinals)
	if len(selected) == 0 {
		return nil, nil
	}

	return DownloadImages(ctx, selected, imgCfg), nil
}
```

**Usage:**

```go
// Blog layout: image 0 is the site logo, image 1 is the article hero,
// images 2+ are inline. Grab only the hero.
imgs, err := client.ScrapeAndDownloadByOrdinal(ctx,
	"https://blog.example.com/post/42",
	[]int{1},
	sc.ImageDownloadConfig{},
	sc.WithRender(),
)
```

**Grab the first 3 content images, skipping the logo:**

```go
imgs, err := client.ScrapeAndDownloadByOrdinal(ctx,
	"https://blog.example.com/post/42",
	[]int{1, 2, 3},
	sc.ImageDownloadConfig{Concurrency: 3},
)
```

### 20.7 Downloading Images Through Scrape.do

If image URLs are behind anti-bot protection (e.g., same domain uses Cloudflare), the direct HTTP fetch will fail. Route image downloads through Scrape.do by configuring the pool's `HTTPClient` to use proxy mode:

```go
import (
	"crypto/tls"
	"net/http"
	"net/url"
)

func scrapedoProxyClient(token string, timeout time.Duration) *http.Client {
	proxyURL, _ := url.Parse(fmt.Sprintf("http://%s:@proxy.scrape.do:8080", token))
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:           http.ProxyURL(proxyURL),
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
}

// Usage: route image downloads through Scrape.do proxies
imgs, err := client.ScrapeAndDownloadAllImages(ctx,
	"https://protected-site.com/gallery",
	sc.ImageDownloadConfig{
		Concurrency: 3,
		Timeout:     30 * time.Second,
		HTTPClient:  scrapedoProxyClient("YOUR_TOKEN", 30*time.Second),
	},
	sc.WithRender(),
	sc.WithBlockResources(false),
)
```

**Credit cost warning:** Each image routed through Scrape.do proxy consumes at least 1 API credit. A page with 40 images would cost 40 credits for the images alone, plus 1–5 for the page itself. Use this only when direct download fails.

### 20.8 Listing Without Downloading

Sometimes you just want to inspect which images a page contains before deciding what to download. Use `ParseImages` directly:

```go
htmlBody, _, _ := client.Scrape("https://example.com", sc.WithRender())
refs, _ := sc.ParseImages(htmlBody, "https://example.com")

for _, r := range refs {
	fmt.Printf("[%d] id=%q src=%s alt=%q\n", r.Ordinal, r.ID, r.Src, r.Alt)
}
```

This lets you build selection logic dynamically — e.g., skip images smaller than a threshold, skip data URIs, skip images from CDN paths that serve UI chrome, etc.

### 20.9 Filtering Heuristics for Content vs. UI Images

Common patterns for distinguishing useful content images from UI chrome:

```go
// SkipUIImages returns only images likely to be content, not decoration.
func SkipUIImages(refs []ImageRef) []ImageRef {
	var content []ImageRef
	for _, r := range refs {
		// Skip data URIs (inline pixel trackers, SVG icons)
		if strings.HasPrefix(r.Src, "data:") {
			continue
		}
		// Skip tiny images (likely icons, spacers, tracking pixels)
		if (r.Width > 0 && r.Width < 32) || (r.Height > 0 && r.Height < 32) {
			continue
		}
		// Skip common UI image path patterns
		srcLower := strings.ToLower(r.Src)
		skip := false
		for _, pattern := range []string{
			"/icon", "/sprite", "/pixel", "/spacer",
			"/logo", "/favicon", "/badge", "/arrow",
			"/btn", "/button", ".svg",
			"tracker", "analytics", "beacon",
		} {
			if strings.Contains(srcLower, pattern) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}

		content = append(content, r)
	}
	return content
}
```

**Usage (combine with any download method):**

```go
htmlBody, _, _ := client.Scrape(targetURL, sc.WithRender())
allRefs, _ := sc.ParseImages(htmlBody, targetURL)
contentRefs := sc.SkipUIImages(allRefs)

results := sc.DownloadImages(ctx, contentRefs, sc.ImageDownloadConfig{Concurrency: 4})
```

---

*Document generated from https://scrape.do/documentation/ — March 2026*
