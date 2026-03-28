package scrapex

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// DownloadedImage pairs an image reference with its fetched data.
type DownloadedImage struct {
	Ref         ImageRef
	Data        []byte
	ContentType string
	Err         error
}

// ImageDownloadConfig controls the download pool behaviour.
type ImageDownloadConfig struct {
	// Concurrency is the max number of parallel downloads. Default: 4.
	Concurrency int

	// Timeout is the per-image download timeout. Default: 30s.
	Timeout time.Duration

	// RetryCount is the number of retries on transient failures.
	// Total attempts = 1 + RetryCount. Default: 2.
	RetryCount int

	// RetryDelay is the base delay between retries; doubled on each
	// subsequent attempt (exponential backoff). Default: 1s.
	RetryDelay time.Duration

	// HTTPClient is an optional pre-configured client. When nil, a
	// default client with the configured Timeout is created.
	// Provide a client with a Scrape.do proxy transport to route
	// downloads through the scraping service.
	HTTPClient *http.Client

	// UserAgent overrides the default User-Agent header.
	UserAgent string
}

func (c *ImageDownloadConfig) applyDefaults() {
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
		c.UserAgent = "Mozilla/5.0 (compatible; scrapex/0.1)"
	}
}

// DownloadImages fetches all provided image refs concurrently.
// Results are returned in the same order as the input slice.
// The parent context can cancel the entire batch.
func DownloadImages(ctx context.Context, refs []ImageRef, cfg ImageDownloadConfig) []DownloadedImage {
	cfg.applyDefaults()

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

			data, ct, err := fetchWithRetry(ctx, cfg, r.Src)
			results[idx] = DownloadedImage{
				Ref:         r,
				Data:        data,
				ContentType: ct,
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
			delay := cfg.RetryDelay * time.Duration(1<<uint(attempt-1))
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
			return nil, "", fmt.Errorf("build request for %q: %w", rawURL, err)
		}
		req.Header.Set("User-Agent", cfg.UserAgent)

		resp, err := cfg.HTTPClient.Do(req)
		if err != nil {
			cancel()
			lastErr = fmt.Errorf("fetch %q (attempt %d/%d): %w",
				rawURL, attempt+1, cfg.RetryCount+1, err)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()

		if err != nil {
			lastErr = fmt.Errorf("read %q (attempt %d/%d): %w",
				rawURL, attempt+1, cfg.RetryCount+1, err)
			continue
		}

		// Retry on 5xx (server errors); fail immediately on 4xx.
		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("fetch %q (attempt %d/%d): HTTP %d",
				rawURL, attempt+1, cfg.RetryCount+1, resp.StatusCode)
			continue
		}
		if resp.StatusCode >= 400 {
			return nil, "", fmt.Errorf("fetch %q: HTTP %d (non-retryable)",
				rawURL, resp.StatusCode)
		}

		return body, resp.Header.Get("Content-Type"), nil
	}
	return nil, "", lastErr
}
