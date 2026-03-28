# scrapex

Backend-agnostic web scraping interface for Go.

Provides a unified API across scraping providers with capability
discovery, so callers can query what a backend supports before
using features.

## Requirements

- Go 1.22 or later

## Installation

```bash
go get github.com/ha1tch/scrapex
```

## Architecture

The core package defines interfaces and common types. Providers
live under `provider/` and implement one or more of:

| Interface       | Purpose                                           |
|-----------------|---------------------------------------------------|
| `Scraper`       | Synchronous page fetching (GET/POST)              |
| `ImageScraper`  | Page fetch + embedded image extraction/download   |
| `SearchEngine`  | Structured search (Google SERP, AI Mode)          |
| `AsyncScraper`  | Batch/async job management                        |

Every provider declares a `CapSet` — callers check capabilities at
runtime rather than discovering unsupported features through errors.

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/ha1tch/scrapex"
    sdo "github.com/ha1tch/scrapex/provider/scrapedo"
)

func main() {
    client := sdo.New("YOUR_TOKEN")

    // Check capabilities
    if !client.Capabilities().Has(scrapex.CapJSRender) {
        log.Fatal("provider does not support JS rendering")
    }

    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
    defer cancel()

    // Simple scrape
    resp, err := client.Scrape(ctx, "https://example.com")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Status %d, %d bytes\n", resp.StatusCode, len(resp.Body))

    // JS-rendered scrape with residential proxy from Uruguay
    resp, err = client.Scrape(ctx, "https://example.com",
        scrapex.WithRender(),
        scrapex.WithSuper(),
        scrapex.WithGeoCode("uy"),
        scrapex.WithCustomWait(2000),
    )
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Rendered: %d bytes\n", len(resp.Body))
}
```

## Image Extraction

Download all content images from a page, skipping UI chrome:

```go
// Scrape the page and download all embedded images
imgs, err := client.ScrapeAndDownloadAllImages(ctx,
    "https://example.com/product/42",
    scrapex.ImageDownloadConfig{Concurrency: 6},
    scrapex.WithRender(),
    scrapex.WithBlockResources(false),
)

// Or download only specific images by ID / src pattern
imgs, err = client.ScrapeAndDownloadSelectedImages(ctx,
    "https://example.com/product/42",
    scrapex.ImageSelector{
        IDs:         []string{"hero-image"},
        SrcContains: []string{"/photos/"},
    },
    scrapex.ImageDownloadConfig{},
)

// Or by ordinal position (0-based) — skip logo, grab hero
imgs, err = client.ScrapeAndDownloadByOrdinal(ctx,
    "https://example.com/product/42",
    []int{1, 2, 3},
    scrapex.ImageDownloadConfig{},
)

// Or parse first, filter, then download manually
refs, _ := scrapex.ParseImages(resp.Body, targetURL)
content := scrapex.SkipUIImages(refs)
results := scrapex.DownloadImages(ctx, content, scrapex.ImageDownloadConfig{})
```

## Google Search API

```go
// Structured SERP results
result, err := client.Search(ctx, "pizza new york",
    scrapex.SearchGL("us"),
    scrapex.SearchHL("en"),
)
for _, r := range result.Organic {
    fmt.Printf("%d. %s — %s\n", r.Position, r.Title, r.Link)
}

// AI Mode — full AI-generated response
aiResult, err := client.SearchAI(ctx, "best laptops 2026",
    scrapex.SearchGL("us"),
)
for _, block := range aiResult.TextBlocks {
    fmt.Println(block.Snippet)
}
```

## Async Batch Jobs

```go
job, err := client.CreateJob(ctx, &scrapex.AsyncJobRequest{
    Targets: []string{
        "https://example.com/page/1",
        "https://example.com/page/2",
    },
    Super:   true,
    GeoCode: "us",
})

// Poll for completion
for {
    status, _ := client.JobStatus(ctx, job.JobID)
    if status.Status == "success" || status.Status == "error" {
        break
    }
    time.Sleep(5 * time.Second)
}

// Retrieve results
for _, taskID := range job.TaskIDs {
    result, _ := client.TaskResult(ctx, job.JobID, taskID)
    fmt.Println(result.StatusCode, len(result.Content))
}
```

## Capabilities

```go
caps := client.Capabilities()

fmt.Println(caps)
// Output: GET, POST, JSRender, ResidentialProxy, GeoTarget, ...

if caps.Has(scrapex.CapScreenshot) {
    // safe to use screenshot options
}

if caps.HasAll(scrapex.CapJSRender, scrapex.CapBrowserInteract) {
    // safe to use browser interactions
}
```

## Providers

| Provider | Package | Status |
|----------|---------|--------|
| Scrape.do | `provider/scrapedo` | v0.1.0 |

## Licence

Apache 2.0 — see [LICENSE](LICENSE).

## Author

haitch — h@ual.fi — https://oldbytes.space/@haitchfive
