# Changelog

## 0.1.0 — 2026-03-28

Initial release.

- Core `Scraper`, `SearchEngine`, and `AsyncScraper` interfaces with
  capability bitmask for feature discovery.
- Functional options: `WithRender`, `WithSuper`, `WithGeoCode`,
  `WithTimeout`, `WithDevice`, `WithMarkdown`, `WithCustomWait`,
  `WithWaitSelector`, `WithBlockResources`, `WithSession`,
  `WithCustomHeaders`, `WithDisableRedirection`.
- HTML image parser (`ParseImages`) and heuristic UI-image filter
  (`SkipUIImages`).
- Concurrent image download pool (`DownloadImages`) with per-image
  timeout, exponential-backoff retry, and context cancellation.
- `ScrapeAndDownloadAllImages`, `ScrapeAndDownloadSelectedImages`,
  and `ScrapeAndDownloadByOrdinal` convenience methods.
- **Provider: Scrape.do** (`provider/scrapedo`)
  - Synchronous GET/POST scraping via API mode.
  - Proxy mode support.
  - Async batch API (create, poll, retrieve, cancel jobs).
  - Google Search API (structured SERP JSON, AI Mode).
  - Screenshot support (viewport, full-page, element).
  - Browser interaction support (`playWithBrowser`).
