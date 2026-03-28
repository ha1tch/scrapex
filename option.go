package scrapex

import "time"

// ---------------------------------------------------------------------------
// Scrape options
// ---------------------------------------------------------------------------

// ScrapeParams holds the resolved parameters for a Scrape call.
// Providers read these fields to build their API requests.
type ScrapeParams struct {
	Method             string
	RequestBody        []byte
	Super              bool
	GeoCode            string
	RegionalGeoCode    string
	Render             bool
	Device             string
	Timeout            time.Duration
	RetryTimeout       time.Duration
	DisableRetry       bool
	Output             string // "raw" or "markdown"
	CustomWait         int    // milliseconds
	WaitUntil          string // "domcontentloaded", "networkidle0", "networkidle2"
	WaitSelector       string
	BlockResources     *bool // nil = use provider default
	SessionID          int
	CustomHeaders      bool
	ExtraHeaders       bool
	ForwardHeaders     bool
	SetCookies         string
	DisableRedirection bool
	TransparentResp    bool
	Callback           string
	Screenshot         ScreenshotMode
	ScreenshotSelector string
	ReturnJSON         bool
	BrowserActions     []BrowserAction
	Width              int
	Height             int

	// Strict causes an error if the provider does not support a
	// requested capability. When false (default), unsupported
	// options are silently ignored.
	Strict bool
}

// ScreenshotMode selects the type of screenshot to capture.
type ScreenshotMode int

const (
	ScreenshotNone     ScreenshotMode = iota
	ScreenshotViewport                // visible area
	ScreenshotFull                    // full page
	ScreenshotElement                 // specific CSS selector
)

// DefaultScrapeParams returns sensible defaults.
func DefaultScrapeParams() ScrapeParams {
	return ScrapeParams{
		Method:  "GET",
		Device:  "desktop",
		Timeout: 60 * time.Second,
		Output:  "raw",
	}
}

// Option is a functional option applied to ScrapeParams.
type Option func(*ScrapeParams)

// WithMethod sets the HTTP method (GET, POST, PUT, etc.).
func WithMethod(m string) Option {
	return func(p *ScrapeParams) { p.Method = m }
}

// WithBody sets the request body for POST/PUT requests.
func WithBody(body []byte) Option {
	return func(p *ScrapeParams) { p.RequestBody = body }
}

// WithSuper enables residential/mobile proxy networks.
func WithSuper() Option {
	return func(p *ScrapeParams) { p.Super = true }
}

// WithGeoCode sets the country code for geo-targeting (e.g. "us", "uy").
func WithGeoCode(code string) Option {
	return func(p *ScrapeParams) { p.GeoCode = code }
}

// WithRegionalGeoCode sets the continent for regional geo-targeting.
func WithRegionalGeoCode(code string) Option {
	return func(p *ScrapeParams) { p.RegionalGeoCode = code }
}

// WithRender enables headless browser (JavaScript rendering).
func WithRender() Option {
	return func(p *ScrapeParams) { p.Render = true }
}

// WithDevice sets the device emulation type ("desktop", "mobile", "tablet").
func WithDevice(d string) Option {
	return func(p *ScrapeParams) { p.Device = d }
}

// WithTimeout sets the total request timeout.
func WithTimeout(d time.Duration) Option {
	return func(p *ScrapeParams) { p.Timeout = d }
}

// WithRetryTimeout sets the per-retry timeout.
func WithRetryTimeout(d time.Duration) Option {
	return func(p *ScrapeParams) { p.RetryTimeout = d }
}

// WithDisableRetry disables automatic retry on failure.
func WithDisableRetry() Option {
	return func(p *ScrapeParams) { p.DisableRetry = true }
}

// WithMarkdown requests markdown output instead of raw HTML.
func WithMarkdown() Option {
	return func(p *ScrapeParams) { p.Output = "markdown" }
}

// WithCustomWait sets additional wait time in milliseconds after page load.
func WithCustomWait(ms int) Option {
	return func(p *ScrapeParams) { p.CustomWait = ms }
}

// WithWaitUntil controls when the browser considers the page loaded.
// Valid values: "domcontentloaded", "networkidle0", "networkidle2".
func WithWaitUntil(event string) Option {
	return func(p *ScrapeParams) { p.WaitUntil = event }
}

// WithWaitSelector waits for a CSS selector to appear in the DOM.
func WithWaitSelector(sel string) Option {
	return func(p *ScrapeParams) { p.WaitSelector = sel }
}

// WithBlockResources controls whether CSS, images, and fonts are blocked
// during headless browser rendering. Provider default is typically true.
func WithBlockResources(block bool) Option {
	return func(p *ScrapeParams) { p.BlockResources = &block }
}

// WithSession enables sticky sessions with the given numeric session ID.
func WithSession(id int) Option {
	return func(p *ScrapeParams) { p.SessionID = id }
}

// WithCustomHeaders enables forwarding of all request headers to the target.
func WithCustomHeaders() Option {
	return func(p *ScrapeParams) { p.CustomHeaders = true }
}

// WithExtraHeaders merges your headers with the provider's defaults.
func WithExtraHeaders() Option {
	return func(p *ScrapeParams) { p.ExtraHeaders = true }
}

// WithForwardHeaders forwards your headers directly to the target.
func WithForwardHeaders() Option {
	return func(p *ScrapeParams) { p.ForwardHeaders = true }
}

// WithCookies sets cookies to send with the request.
func WithCookies(cookies string) Option {
	return func(p *ScrapeParams) { p.SetCookies = cookies }
}

// WithDisableRedirection prevents following HTTP redirects.
func WithDisableRedirection() Option {
	return func(p *ScrapeParams) { p.DisableRedirection = true }
}

// WithTransparentResponse returns the target's raw response without
// provider processing.
func WithTransparentResponse() Option {
	return func(p *ScrapeParams) { p.TransparentResp = true }
}

// WithCallback sets a webhook URL for asynchronous result delivery.
func WithCallback(url string) Option {
	return func(p *ScrapeParams) { p.Callback = url }
}

// WithScreenshot enables viewport screenshot capture. Implies render=true.
func WithScreenshot() Option {
	return func(p *ScrapeParams) {
		p.Screenshot = ScreenshotViewport
		p.Render = true
		p.ReturnJSON = true
	}
}

// WithFullScreenshot enables full-page screenshot capture. Implies render=true.
func WithFullScreenshot() Option {
	return func(p *ScrapeParams) {
		p.Screenshot = ScreenshotFull
		p.Render = true
		p.ReturnJSON = true
	}
}

// WithElementScreenshot captures a screenshot of a specific CSS selector.
// Implies render=true.
func WithElementScreenshot(selector string) Option {
	return func(p *ScrapeParams) {
		p.Screenshot = ScreenshotElement
		p.ScreenshotSelector = selector
		p.Render = true
		p.ReturnJSON = true
	}
}

// WithReturnJSON enables JSON response mode (network request capture).
func WithReturnJSON() Option {
	return func(p *ScrapeParams) { p.ReturnJSON = true }
}

// WithBrowserActions sets a sequence of browser interaction steps.
// Implies render=true.
func WithBrowserActions(actions ...BrowserAction) Option {
	return func(p *ScrapeParams) {
		p.BrowserActions = actions
		p.Render = true
	}
}

// WithViewport sets the headless browser viewport dimensions.
func WithViewport(width, height int) Option {
	return func(p *ScrapeParams) {
		p.Width = width
		p.Height = height
	}
}

// WithStrict causes Scrape to return ErrUnsupported if any requested
// option requires a capability the provider does not support.
func WithStrict() Option {
	return func(p *ScrapeParams) { p.Strict = true }
}

// ---------------------------------------------------------------------------
// Search options
// ---------------------------------------------------------------------------

// SearchParams holds resolved parameters for a Search call.
type SearchParams struct {
	Device       string
	Start        int
	IncludeHTML   bool
	HL           string // host language
	GL           string // geo location
	GoogleDomain string
	Location     string // canonical location string
	UULE         string
	LR           string // language restrict
	CR           string // country restrict
	Safe         string
	NFPR         bool   // disable spell correction
	Filter       string // "0" to show all results
	TimePeriod   string // last_hour, last_day, etc.
}

// DefaultSearchParams returns sensible defaults.
func DefaultSearchParams() SearchParams {
	return SearchParams{
		Device:       "desktop",
		HL:           "en",
		GL:           "us",
		GoogleDomain: "google.com",
	}
}

// SearchOption is a functional option applied to SearchParams.
type SearchOption func(*SearchParams)

// SearchDevice sets the device type for search.
func SearchDevice(d string) SearchOption {
	return func(p *SearchParams) { p.Device = d }
}

// SearchStart sets the pagination offset (0=page 1, 10=page 2, etc.).
func SearchStart(offset int) SearchOption {
	return func(p *SearchParams) { p.Start = offset }
}

// SearchIncludeHTML includes raw Google HTML in the response.
func SearchIncludeHTML() SearchOption {
	return func(p *SearchParams) { p.IncludeHTML = true }
}

// SearchHL sets the host language (ISO 639-1).
func SearchHL(lang string) SearchOption {
	return func(p *SearchParams) { p.HL = lang }
}

// SearchGL sets the geo location country (ISO 3166-1 alpha-2).
func SearchGL(country string) SearchOption {
	return func(p *SearchParams) { p.GL = country }
}

// SearchDomain sets the Google domain to query (e.g. "google.de").
func SearchDomain(domain string) SearchOption {
	return func(p *SearchParams) { p.GoogleDomain = domain }
}

// SearchLocation sets a canonical location string for UULE encoding.
func SearchLocation(loc string) SearchOption {
	return func(p *SearchParams) { p.Location = loc }
}

// SearchUULE sets a pre-encoded UULE string (overrides Location).
func SearchUULE(uule string) SearchOption {
	return func(p *SearchParams) { p.UULE = uule }
}

// SearchLangRestrict applies a strict language filter (e.g. "lang_en").
func SearchLangRestrict(lr string) SearchOption {
	return func(p *SearchParams) { p.LR = lr }
}

// SearchCountryRestrict applies a strict country filter (e.g. "countryUS").
func SearchCountryRestrict(cr string) SearchOption {
	return func(p *SearchParams) { p.CR = cr }
}

// SearchSafe enables SafeSearch filtering.
func SearchSafe() SearchOption {
	return func(p *SearchParams) { p.Safe = "active" }
}

// SearchNoSpellCorrect disables Google's automatic spelling correction.
func SearchNoSpellCorrect() SearchOption {
	return func(p *SearchParams) { p.NFPR = true }
}

// SearchShowAll disables "Similar/Omitted Results" filters.
func SearchShowAll() SearchOption {
	return func(p *SearchParams) { p.Filter = "0" }
}

// SearchTimePeriod restricts results to a time window.
// Valid values: "last_hour", "last_day", "last_week", "last_month", "last_year".
func SearchTimePeriod(period string) SearchOption {
	return func(p *SearchParams) { p.TimePeriod = period }
}
