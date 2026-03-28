// Package scrapex provides a backend-agnostic interface for web scraping
// services. Providers implement the Scraper interface; callers query
// capabilities before using features that may not be universally supported.
//
// Import convention:
//
//	import "github.com/ha1tch/scrapex"
//	import "github.com/ha1tch/scrapex/provider/scrapedo"
package scrapex

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ---------------------------------------------------------------------------
// Core interfaces
// ---------------------------------------------------------------------------

// Scraper is the primary interface every scraping backend must implement.
type Scraper interface {
	// Scrape fetches the target URL and returns the response body.
	// Options that the backend does not support are silently ignored
	// unless OptionStrict is set, in which case ErrUnsupported is returned.
	Scrape(ctx context.Context, target string, opts ...Option) (*Response, error)

	// ScrapeRaw is like Scrape but also returns the raw HTTP status code
	// and response headers from the upstream service.
	ScrapeRaw(ctx context.Context, target string, opts ...Option) (*RawResponse, error)

	// Capabilities returns the set of capabilities this provider supports.
	Capabilities() CapSet

	// Name returns a short, human-readable identifier (e.g. "scrapedo").
	Name() string
}

// SearchEngine is an optional interface for providers that offer
// structured search result APIs (e.g. Google SERP scraping).
type SearchEngine interface {
	// Search performs a search query and returns structured results.
	Search(ctx context.Context, query string, opts ...SearchOption) (*SearchResult, error)

	// SearchAI performs a search using an AI-mode endpoint and returns
	// a structured AI-generated response.
	SearchAI(ctx context.Context, query string, opts ...SearchOption) (*AISearchResult, error)
}

// AsyncScraper is an optional interface for providers that support
// asynchronous batch scraping jobs.
type AsyncScraper interface {
	// CreateJob submits a batch of URLs for asynchronous scraping.
	CreateJob(ctx context.Context, req *AsyncJobRequest) (*AsyncJobCreated, error)

	// JobStatus retrieves the current status of an async job.
	JobStatus(ctx context.Context, jobID string) (*AsyncJobStatus, error)

	// TaskResult retrieves the scraped content for a single task within a job.
	TaskResult(ctx context.Context, jobID, taskID string) (*AsyncTaskResult, error)

	// CancelJob cancels a running async job.
	CancelJob(ctx context.Context, jobID string) error

	// ListJobs returns a paginated list of all jobs.
	ListJobs(ctx context.Context, page, pageSize int) (*AsyncJobList, error)
}

// ImageScraper is a convenience interface combining Scraper with
// image extraction and download capabilities.
type ImageScraper interface {
	Scraper

	// ScrapeAndDownloadAllImages fetches a page and downloads every
	// embedded <img> element.
	ScrapeAndDownloadAllImages(ctx context.Context, target string, imgCfg ImageDownloadConfig, opts ...Option) ([]DownloadedImage, error)

	// ScrapeAndDownloadSelectedImages fetches a page and downloads only
	// images matching the given selector (by ID or src pattern).
	ScrapeAndDownloadSelectedImages(ctx context.Context, target string, sel ImageSelector, imgCfg ImageDownloadConfig, opts ...Option) ([]DownloadedImage, error)

	// ScrapeAndDownloadByOrdinal fetches a page and downloads only
	// images at the specified ordinal positions (0-based document order).
	ScrapeAndDownloadByOrdinal(ctx context.Context, target string, ordinals []int, imgCfg ImageDownloadConfig, opts ...Option) ([]DownloadedImage, error)
}

// ---------------------------------------------------------------------------
// Response types
// ---------------------------------------------------------------------------

// Response is the standard response from a Scrape call.
type Response struct {
	// Body is the scraped content (HTML, JSON, or other).
	Body []byte

	// StatusCode is the HTTP status code from the target website.
	StatusCode int

	// ContentType is the MIME type of the response body.
	ContentType string
}

// RawResponse extends Response with upstream metadata.
type RawResponse struct {
	Response

	// Headers contains the HTTP response headers from the scraping service.
	Headers map[string][]string

	// CreditsUsed is the number of API credits consumed (if reported).
	CreditsUsed int

	// CreditsRemaining is the remaining credit balance (if reported).
	CreditsRemaining int
}

// ---------------------------------------------------------------------------
// Async types
// ---------------------------------------------------------------------------

// AsyncJobRequest describes a batch of URLs to scrape asynchronously.
type AsyncJobRequest struct {
	Targets            []string          `json:"Targets"`
	Method             string            `json:"Method,omitempty"`
	Body               string            `json:"Body,omitempty"`
	GeoCode            string            `json:"GeoCode,omitempty"`
	RegionalGeoCode    string            `json:"RegionalGeoCode,omitempty"`
	Super              bool              `json:"Super,omitempty"`
	Headers            map[string]string `json:"Headers,omitempty"`
	ForwardHeaders     bool              `json:"ForwardHeaders,omitempty"`
	SessionID          string            `json:"SessionID,omitempty"`
	Device             string            `json:"Device,omitempty"`
	SetCookies         string            `json:"SetCookies,omitempty"`
	Timeout            int               `json:"Timeout,omitempty"`
	RetryTimeout       int               `json:"RetryTimeout,omitempty"`
	DisableRetry       bool              `json:"DisableRetry,omitempty"`
	TransparentResp    bool              `json:"TransparentResponse,omitempty"`
	DisableRedirection bool              `json:"DisableRedirection,omitempty"`
	Output             string            `json:"Output,omitempty"`
	Render             *AsyncRenderOpts  `json:"Render,omitempty"`
	WebhookURL         string            `json:"WebhookURL,omitempty"`
	WebhookHeaders     map[string]string `json:"WebhookHeaders,omitempty"`
}

// AsyncRenderOpts configures headless browser options for async jobs.
type AsyncRenderOpts struct {
	BlockResources      bool              `json:"BlockResources,omitempty"`
	WaitUntil           string            `json:"WaitUntil,omitempty"`
	CustomWait          int               `json:"CustomWait,omitempty"`
	WaitSelector        string            `json:"WaitSelector,omitempty"`
	PlayWithBrowser     []BrowserAction   `json:"PlayWithBrowser,omitempty"`
	ReturnJSON          bool              `json:"ReturnJSON,omitempty"`
	ShowWebsocketReqs   bool              `json:"ShowWebsocketRequests,omitempty"`
	ShowFrames          bool              `json:"ShowFrames,omitempty"`
	Screenshot          bool              `json:"Screenshot,omitempty"`
	FullScreenshot      bool              `json:"FullScreenshot,omitempty"`
	ParticularScreenshot string           `json:"ParticularScreenshot,omitempty"`
}

// BrowserAction describes a single browser interaction step.
type BrowserAction struct {
	Action       string `json:"Action"`
	Selector     string `json:"Selector,omitempty"`
	WaitSelector string `json:"WaitSelector,omitempty"`
	Timeout      int    `json:"Timeout,omitempty"`
	Value        int    `json:"Value,omitempty"`
	Execute      string `json:"Execute,omitempty"`
	URLPattern   string `json:"UrlPattern,omitempty"`
}

// AsyncJobCreated is returned when a new async job is submitted.
type AsyncJobCreated struct {
	JobID   string   `json:"JobID"`
	Message string   `json:"Message"`
	TaskIDs []string `json:"TaskIDs"`
}

// AsyncJobStatus describes the current state of an async job.
type AsyncJobStatus struct {
	JobID               string          `json:"JobID"`
	Status              string          `json:"Status"`
	TaskIDs             []string        `json:"TaskIDs"`
	StartTime           time.Time       `json:"StartTime"`
	EndTime             time.Time       `json:"EndTime"`
	AcquiredConcurrency int             `json:"AcquiredConcurrency"`
	LimitConcurrency    int             `json:"LimitConcurrency"`
	Canceled            bool            `json:"Canceled"`
	Tasks               []AsyncTaskInfo `json:"Tasks"`
}

// AsyncTaskInfo is a summary of a single task within a job.
type AsyncTaskInfo struct {
	TaskID string `json:"TaskID"`
	URL    string `json:"URL"`
	Status string `json:"Status"`
}

// AsyncTaskResult contains the full scraped content for a single task.
type AsyncTaskResult struct {
	TaskID          string            `json:"TaskID"`
	JobID           string            `json:"JobID"`
	URL             string            `json:"URL"`
	Status          string            `json:"Status"`
	StatusCode      int               `json:"StatusCode"`
	Content         string            `json:"Content"`
	Base64Encoded   bool              `json:"Base64EncodedContent"`
	ResponseHeaders map[string]string `json:"ResponseHeaders"`
	CreditsUsed     string            `json:"Credits-Used"`
	StartTime       time.Time         `json:"StartTime"`
	EndTime         time.Time         `json:"EndTime"`
	ExpiresAt       time.Time         `json:"ExpiresAt"`
	ErrorMessage    string            `json:"ErrorMessage"`
}

// AsyncJobList is a paginated list of jobs.
type AsyncJobList struct {
	Jobs       []AsyncJobStatus `json:"Jobs"`
	TotalCount int              `json:"TotalCount"`
	PageSize   int              `json:"PageSize"`
	PageNumber int              `json:"PageNumber"`
	TotalPages int              `json:"TotalPages"`
}

// ---------------------------------------------------------------------------
// Search types
// ---------------------------------------------------------------------------

// SearchResult holds structured Google SERP data.
type SearchResult struct {
	SearchParams  map[string]interface{} `json:"search_parameters"`
	SearchInfo    SearchInfo             `json:"search_information"`
	Organic       []OrganicResult        `json:"organic_results"`
	TopAds        []AdResult             `json:"top_ads"`
	BottomAds     []AdResult             `json:"bottom_ads"`
	TopStories    []interface{}          `json:"top_stories"`
	Questions     []RelatedQuestion      `json:"related_questions"`
	RelSearches   []RelatedSearch        `json:"related_searches"`
	Navigation    []NavItem              `json:"navigation"`
	Videos        []VideoResult          `json:"video_results"`
	Discussions   []DiscussionResult     `json:"discussions_and_forums"`
	LocalMap      interface{}            `json:"local_map"`
	LocalResults  interface{}            `json:"local_results"`
	KnowledgeGraph interface{}           `json:"knowledge_graph"`
	Pagination    *PaginationInfo        `json:"pagination"`
	HTML          string                 `json:"html,omitempty"`
}

// SearchInfo contains metadata about a search result.
type SearchInfo struct {
	PageTitle    string  `json:"page_title"`
	QueryShown   string  `json:"query_displayed"`
	TotalResults int     `json:"total_results"`
	TimeTaken    float64 `json:"time_taken_displayed"`
	ResultState  string  `json:"organic_results_state"`
	ResultsFor   string  `json:"results_for"`
	Country      string  `json:"country"`
	City         string  `json:"city"`
}

// OrganicResult is a single organic search result.
type OrganicResult struct {
	Position      int         `json:"position"`
	Title         string      `json:"title"`
	Link          string      `json:"link"`
	DisplayedLink string      `json:"displayed_link"`
	Snippet       string      `json:"snippet"`
	Highlighted   []string    `json:"snippet_highlighted_words"`
	Source        string      `json:"source"`
	Date          string      `json:"date,omitempty"`
	Sitelinks     interface{} `json:"sitelinks,omitempty"`
	RichSnippet   interface{} `json:"rich_snippet,omitempty"`
}

// AdResult is a single sponsored result.
type AdResult struct {
	Position     int    `json:"position"`
	Title        string `json:"title"`
	URL          string `json:"url"`
	DisplayedURL string `json:"displayed_url"`
	Description  string `json:"description"`
	Phone        string `json:"phone,omitempty"`
}

// RelatedQuestion is a "People Also Ask" entry.
type RelatedQuestion struct {
	Question string `json:"question"`
}

// RelatedSearch is a suggested related query.
type RelatedSearch struct {
	Query string `json:"query"`
	Link  string `json:"link"`
}

// NavItem is a search type tab.
type NavItem struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// VideoResult is a video result entry.
type VideoResult struct {
	Position int    `json:"position"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Source   string `json:"source"`
	Duration string `json:"duration,omitempty"`
}

// DiscussionResult is a forum/discussion entry.
type DiscussionResult struct {
	Position  int    `json:"position"`
	Title     string `json:"title"`
	Link      string `json:"link"`
	Source    string  `json:"source"`
	Date      string `json:"date,omitempty"`
	Community string `json:"community,omitempty"`
}

// PaginationInfo describes SERP pagination.
type PaginationInfo struct {
	Current    int               `json:"current"`
	Next       string            `json:"next"`
	OtherPages map[string]string `json:"other_pages"`
}

// AISearchResult holds a Google AI Mode response.
type AISearchResult struct {
	SearchParams    map[string]interface{} `json:"search_parameters"`
	TextBlocks      []AITextBlock          `json:"text_blocks"`
	References      []AIReference          `json:"references"`
	ShoppingResults []ShoppingResult       `json:"shopping_results"`
	HTML            string                 `json:"html,omitempty"`
}

// AITextBlock is a single content block in an AI Mode response.
type AITextBlock struct {
	Type          string          `json:"type"`
	Snippet       string          `json:"snippet,omitempty"`
	Level         int             `json:"level,omitempty"`
	SnippetLinks  []SnippetLink   `json:"snippet_links,omitempty"`
	List          []AIListItem    `json:"list,omitempty"`
	Cards         []ReferenceCard `json:"cards,omitempty"`
	RefIndexes    []int           `json:"reference_indexes,omitempty"`
}

// SnippetLink is an inline link within AI-generated text.
type SnippetLink struct {
	Text string `json:"text"`
	Link string `json:"link"`
}

// AIListItem is a single item in an AI-generated list.
type AIListItem struct {
	Snippet      string        `json:"snippet"`
	SnippetLinks []SnippetLink `json:"snippet_links,omitempty"`
	List         []AIListItem  `json:"list,omitempty"`
	RefIndexes   []int         `json:"reference_indexes,omitempty"`
}

// ReferenceCard is a preview card in AI-generated content.
type ReferenceCard struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Snippet string `json:"snippet,omitempty"`
}

// AIReference is a source cited by an AI-generated response.
type AIReference struct {
	Title      string `json:"title"`
	Link       string `json:"link"`
	Snippet    string `json:"snippet"`
	Source     string `json:"source"`
	SourceIcon string `json:"source_icon,omitempty"`
	Thumbnail  string `json:"thumbnail,omitempty"`
	Index      int    `json:"index"`
}

// ShoppingResult is a product result with pricing.
type ShoppingResult struct {
	Title          string  `json:"title"`
	ProductLink    string  `json:"product_link"`
	Thumbnail      string  `json:"thumbnail,omitempty"`
	Price          string  `json:"price,omitempty"`
	ExtractedPrice float64 `json:"extracted_price,omitempty"`
	OldPrice       string  `json:"old_price,omitempty"`
	ExtractedOld   float64 `json:"extracted_old_price,omitempty"`
	Source         string  `json:"source,omitempty"`
	Rating         float64 `json:"rating,omitempty"`
	Reviews        int     `json:"reviews,omitempty"`
	Index          int     `json:"index"`
}

// ---------------------------------------------------------------------------
// Errors
// ---------------------------------------------------------------------------

var (
	// ErrUnsupported is returned when a requested capability is not
	// supported by the provider.
	ErrUnsupported = errors.New("scrapex: capability not supported by this provider")

	// ErrNoToken is returned when a provider requires an API token
	// but none was supplied.
	ErrNoToken = errors.New("scrapex: API token is required")

	// ErrBadStatus is returned when the scraping service returns a
	// non-success HTTP status code.
	ErrBadStatus = errors.New("scrapex: upstream returned error status")

	// ErrJobNotFound is returned when an async job ID does not exist.
	ErrJobNotFound = errors.New("scrapex: job not found")

	// ErrJobFinished is returned when attempting to cancel a completed
	// or already-cancelled async job.
	ErrJobFinished = errors.New("scrapex: job already completed or cancelled")

	// ErrRateLimited is returned when the provider rate-limits the request.
	ErrRateLimited = errors.New("scrapex: rate limited")
)

// StatusError wraps an HTTP status code with context.
type StatusError struct {
	Code    int
	Message string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("scrapex: HTTP %d: %s", e.Code, e.Message)
}

func (e *StatusError) Unwrap() error {
	if e.Code == 429 {
		return ErrRateLimited
	}
	return ErrBadStatus
}
