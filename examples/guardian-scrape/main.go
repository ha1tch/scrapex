// Example: Scrape The Guardian UK with cost-aware escalation,
// find the leading editorial illustration, and capture a screenshot.
//
// Usage:
//
//	export SCRAPEDO_TOKEN="your-token-here"
//	go run main.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ha1tch/scrapex"
	sdo "github.com/ha1tch/scrapex/provider/scrapedo"
)

func main() {
	token := os.Getenv("SCRAPEDO_TOKEN")
	if token == "" {
		log.Fatal("SCRAPEDO_TOKEN environment variable is not set")
	}

	client := sdo.New(token)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	const target = "https://www.theguardian.com"

	os.MkdirAll("output", 0755)

	// -----------------------------------------------------------------
	// Phase 1: Grab the homepage, escalating on failure.
	// -----------------------------------------------------------------

	type attempt struct {
		label   string
		credits string
		opts    []scrapex.Option
	}

	attempts := []attempt{
		{
			label:   "datacenter, no render",
			credits: "~1",
			opts:    nil,
		},
		{
			label:   "datacenter + JS render",
			credits: "~5",
			opts: []scrapex.Option{
				scrapex.WithRender(),
				scrapex.WithCustomWait(2000),
				scrapex.WithBlockResources(false),
			},
		},
		{
			label:   "residential proxy + JS render",
			credits: "~25",
			opts: []scrapex.Option{
				scrapex.WithSuper(),
				scrapex.WithGeoCode("gb"),
				scrapex.WithRender(),
				scrapex.WithCustomWait(2000),
				scrapex.WithBlockResources(false),
			},
		},
	}

	var resp *scrapex.Response
	for i, a := range attempts {
		fmt.Printf("[attempt %d/%d] %s (%s credits) ... ",
			i+1, len(attempts), a.label, a.credits)

		r, err := client.Scrape(ctx, target, a.opts...)
		if err != nil {
			fmt.Printf("FAIL: %v\n", err)
			continue
		}

		if !looksLikeGuardian(r.Body) {
			fmt.Printf("THIN: %d bytes, likely blocked or empty\n", len(r.Body))
			continue
		}

		fmt.Printf("OK: HTTP %d, %d bytes\n", r.StatusCode, len(r.Body))
		resp = r
		break
	}

	if resp == nil {
		log.Fatal("all attempts failed — the site may require contacting Scrape.do support")
	}

	if err := os.WriteFile("output/guardian-homepage.html", resp.Body, 0644); err != nil {
		log.Fatalf("write html: %v", err)
	}
	fmt.Printf("\nSaved page to output/guardian-homepage.html (%d bytes)\n", len(resp.Body))

	// -----------------------------------------------------------------
	// Phase 2: Structural image analysis.
	// -----------------------------------------------------------------

	fmt.Println("\nParsing embedded images with structural context ...")
	allRefs, err := scrapex.ParseImages(resp.Body, target)
	if err != nil {
		log.Fatalf("parse images: %v", err)
	}
	fmt.Printf("  Total <img> elements:  %d\n", len(allRefs))

	editorial := scrapex.FilterEditorial(allRefs)
	fmt.Printf("  Editorial images:      %d\n", len(editorial))

	captioned := scrapex.FilterCaptioned(allRefs)
	fmt.Printf("  Captioned images:      %d\n", len(captioned))

	heroes := scrapex.FilterHero(allRefs)
	fmt.Printf("  Hero/featured images:  %d\n", len(heroes))

	article0 := scrapex.FilterByArticle(allRefs, 0)
	fmt.Printf("  Images in article #0:  %d\n", len(article0))

	// Show editorial images with context.
	fmt.Println("\n  Editorial images found:")
	for _, r := range editorial {
		flags := describeFlags(r)
		fmt.Printf("    [ord=%d art=%d] %s\n", r.Ordinal, r.ArticleIndex, flags)
		fmt.Printf("      src: %s\n", truncate(r.Src, 90))
		if r.Caption != "" {
			fmt.Printf("      caption: %s\n", truncate(r.Caption, 80))
		}
		if r.Alt != "" {
			fmt.Printf("      alt: %s\n", truncate(r.Alt, 80))
		}
	}

	// -----------------------------------------------------------------
	// Phase 3: Download the leading editorial illustration.
	// -----------------------------------------------------------------

	featured := scrapex.FirstFeaturedImage(allRefs)
	if featured == nil {
		fmt.Println("\nNo featured image found — falling back to first content image.")
		nonUI := scrapex.SkipUIImages(allRefs)
		if len(nonUI) > 0 {
			featured = &nonUI[0]
		}
	}

	if featured != nil {
		fmt.Printf("\nLeading illustration [ordinal %d, article %d]:\n",
			featured.Ordinal, featured.ArticleIndex)
		fmt.Printf("  src:     %s\n", truncate(featured.Src, 90))
		if featured.Caption != "" {
			fmt.Printf("  caption: %s\n", truncate(featured.Caption, 80))
		}
		fmt.Printf("  flags:   %s\n", describeFlags(*featured))

		fmt.Print("  Downloading ... ")
		results := scrapex.DownloadImages(ctx, []scrapex.ImageRef{*featured},
			scrapex.ImageDownloadConfig{
				Concurrency: 1,
				Timeout:     20 * time.Second,
				RetryCount:  2,
			},
		)
		dl := results[0]

		if dl.Err != nil {
			fmt.Printf("direct failed (%v), retrying via proxy ... ", dl.Err)
			proxyClient := client.ProxyClient(20*time.Second, "")
			results = scrapex.DownloadImages(ctx, []scrapex.ImageRef{*featured},
				scrapex.ImageDownloadConfig{
					Concurrency: 1,
					Timeout:     20 * time.Second,
					RetryCount:  1,
					HTTPClient:  proxyClient,
				},
			)
			dl = results[0]
		}

		if dl.Err != nil {
			fmt.Printf("FAIL: %v\n", dl.Err)
		} else {
			ext := guessExtension(dl.ContentType)
			outPath := filepath.Join("output", "guardian-lead"+ext)
			if err := os.WriteFile(outPath, dl.Data, 0644); err != nil {
				log.Fatalf("write image: %v", err)
			}
			fmt.Printf("OK: %s (%s, %d bytes)\n", outPath, dl.ContentType, len(dl.Data))
		}
	} else {
		fmt.Println("\nNo images found at all.")
	}

	// -----------------------------------------------------------------
	// Phase 4: Capture a visible-viewport screenshot.
	// -----------------------------------------------------------------

	fmt.Print("\nCapturing homepage screenshot ... ")

	screenshotOpts := []scrapex.Option{
		scrapex.WithScreenshot(),
		scrapex.WithBlockResources(false),
		scrapex.WithCustomWait(2000),
		scrapex.WithGeoCode("gb"),
	}

	raw, err := client.ScrapeRaw(ctx, target, screenshotOpts...)
	if err != nil {
		fmt.Printf("datacenter failed (%v), trying residential ... ", err)
		screenshotOpts = append(screenshotOpts, scrapex.WithSuper())
		raw, err = client.ScrapeRaw(ctx, target, screenshotOpts...)
	}
	if err != nil {
		log.Fatalf("screenshot failed: %v", err)
	}

	if err := os.WriteFile("output/guardian-screenshot.json", raw.Body, 0644); err != nil {
		log.Fatalf("write screenshot: %v", err)
	}
	fmt.Printf("OK: %d bytes -> output/guardian-screenshot.json\n", len(raw.Body))

	// -----------------------------------------------------------------
	// Summary
	// -----------------------------------------------------------------

	fmt.Println("\nDone. Output files:")
	entries, _ := os.ReadDir("output")
	for _, e := range entries {
		info, _ := e.Info()
		fmt.Printf("  %-40s %s\n", e.Name(), humanSize(info.Size()))
	}
}

func looksLikeGuardian(body []byte) bool {
	if len(body) < 3000 {
		return false
	}
	s := strings.ToLower(string(body))
	markers := []string{"theguardian", "guardian", "dcr-", "gu-", "headline"}
	hits := 0
	for _, m := range markers {
		if strings.Contains(s, m) {
			hits++
		}
	}
	return hits >= 2
}

func describeFlags(r scrapex.ImageRef) string {
	var parts []string
	if r.SemHints.LikelyHero {
		parts = append(parts, "hero")
	}
	if r.SemHints.LikelyCaptioned {
		parts = append(parts, "captioned")
	}
	if r.SemHints.LikelyEditorial {
		parts = append(parts, "editorial")
	}
	if r.SemHints.LikelyUI {
		parts = append(parts, "ui")
	}
	if r.InFigure {
		parts = append(parts, "in-figure")
	}
	if r.InPicture {
		parts = append(parts, "in-picture")
	}
	if len(parts) == 0 {
		return "(none)"
	}
	return strings.Join(parts, ", ")
}

func guessExtension(ct string) string {
	ct = strings.ToLower(ct)
	switch {
	case strings.Contains(ct, "jpeg") || strings.Contains(ct, "jpg"):
		return ".jpg"
	case strings.Contains(ct, "png"):
		return ".png"
	case strings.Contains(ct, "webp"):
		return ".webp"
	case strings.Contains(ct, "gif"):
		return ".gif"
	case strings.Contains(ct, "avif"):
		return ".avif"
	default:
		return ".img"
	}
}

func truncate(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen-3] + "..."
	}
	return s
}

func humanSize(b int64) string {
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(1<<10))
	default:
		return fmt.Sprintf("%d B", b)
	}
}
