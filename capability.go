package scrapex

import "strings"

// Cap represents a single scraper capability.
type Cap uint64

const (
	// CapGET indicates the provider can perform HTTP GET requests.
	CapGET Cap = 1 << iota

	// CapPOST indicates the provider can forward POST requests to the target.
	CapPOST

	// CapJSRender indicates the provider can render JavaScript via
	// a headless browser.
	CapJSRender

	// CapResidentialProxy indicates the provider offers residential
	// and/or mobile proxy networks.
	CapResidentialProxy

	// CapGeoTarget indicates the provider supports country-level
	// geo-targeting of requests.
	CapGeoTarget

	// CapScreenshot indicates the provider can capture page screenshots.
	CapScreenshot

	// CapCustomHeaders indicates the provider can forward custom
	// HTTP headers to the target.
	CapCustomHeaders

	// CapStickySessions indicates the provider can pin requests to
	// the same outbound IP address.
	CapStickySessions

	// CapBrowserInteract indicates the provider supports browser
	// interaction sequences (click, scroll, fill, etc.).
	CapBrowserInteract

	// CapAsyncBatch indicates the provider supports asynchronous
	// batch scraping jobs.
	CapAsyncBatch

	// CapStructuredSearch indicates the provider offers structured
	// search result APIs (e.g. Google SERP).
	CapStructuredSearch

	// CapAISearch indicates the provider offers AI-generated search
	// responses.
	CapAISearch

	// CapMarkdownOutput indicates the provider can return content
	// as cleaned markdown.
	CapMarkdownOutput

	// CapProxyMode indicates the provider can be used as an HTTP/HTTPS
	// proxy rather than an API endpoint.
	CapProxyMode

	// CapWebhook indicates the provider supports webhook callbacks
	// for async result delivery.
	CapWebhook
)

// capNames maps each capability to a human-readable label.
var capNames = map[Cap]string{
	CapGET:              "GET",
	CapPOST:             "POST",
	CapJSRender:         "JSRender",
	CapResidentialProxy: "ResidentialProxy",
	CapGeoTarget:        "GeoTarget",
	CapScreenshot:       "Screenshot",
	CapCustomHeaders:    "CustomHeaders",
	CapStickySessions:   "StickySessions",
	CapBrowserInteract:  "BrowserInteract",
	CapAsyncBatch:       "AsyncBatch",
	CapStructuredSearch: "StructuredSearch",
	CapAISearch:         "AISearch",
	CapMarkdownOutput:   "MarkdownOutput",
	CapProxyMode:        "ProxyMode",
	CapWebhook:          "Webhook",
}

// String returns the capability name.
func (c Cap) String() string {
	if name, ok := capNames[c]; ok {
		return name
	}
	return "Unknown"
}

// CapSet is a bitmask of capabilities.
type CapSet uint64

// Has returns true if the set includes the given capability.
func (s CapSet) Has(c Cap) bool {
	return s&CapSet(c) != 0
}

// HasAll returns true if the set includes all given capabilities.
func (s CapSet) HasAll(caps ...Cap) bool {
	for _, c := range caps {
		if !s.Has(c) {
			return false
		}
	}
	return true
}

// HasAny returns true if the set includes at least one of the given capabilities.
func (s CapSet) HasAny(caps ...Cap) bool {
	for _, c := range caps {
		if s.Has(c) {
			return true
		}
	}
	return false
}

// Add returns a new CapSet with the given capabilities added.
func (s CapSet) Add(caps ...Cap) CapSet {
	for _, c := range caps {
		s |= CapSet(c)
	}
	return s
}

// List returns all individual capabilities in the set.
func (s CapSet) List() []Cap {
	var out []Cap
	for bit := Cap(1); bit != 0; bit <<= 1 {
		if s.Has(bit) {
			out = append(out, bit)
		}
	}
	return out
}

// String returns a comma-separated list of capability names.
func (s CapSet) String() string {
	caps := s.List()
	names := make([]string, len(caps))
	for i, c := range caps {
		names[i] = c.String()
	}
	return strings.Join(names, ", ")
}

// NewCapSet creates a CapSet from individual capabilities.
func NewCapSet(caps ...Cap) CapSet {
	var s CapSet
	return s.Add(caps...)
}
