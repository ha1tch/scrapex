package scrapex

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

// ImageRef describes an image found in an HTML document, including its
// structural context within the page.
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

	// Width and Height from the HTML attributes (0 if absent/unparseable).
	Width  int
	Height int

	// --- Structural context ---

	// ArticleIndex is the 0-based index of the article-like container
	// this image belongs to, or -1 if not inside any article context.
	// "Article-like" includes <article>, <main>, and divs/sections
	// whose class or id suggests article content (e.g. class="story",
	// id="post-body").
	ArticleIndex int

	// InFigure is true if the image is inside a <figure> element or
	// a div whose class suggests a figure role (e.g. class="figure",
	// class="media-wrapper").
	InFigure bool

	// Caption is the text content of the nearest <figcaption> sibling,
	// or of a div with caption-like class, within the same figure
	// context.  Empty if no caption was found.
	Caption string

	// InPicture is true if the image is inside a <picture> element,
	// indicating responsive source sets.
	InPicture bool

	// ContainerTag is the tag name of the nearest article-like ancestor
	// (e.g. "article", "div", "section").  Empty if ArticleIndex is -1.
	ContainerTag string

	// ContainerClasses are the CSS classes on the article-like ancestor.
	ContainerClasses []string

	// ContainerID is the id attribute of the article-like ancestor.
	ContainerID string

	// SemHints holds structural hints derived from the image's own
	// classes, its ancestors' classes, or its role in the page.
	SemHints ImageHints
}

// ImageHints are boolean flags derived from structural analysis.
type ImageHints struct {
	// LikelyHero is true when class/id patterns on the image or its
	// container suggest a hero, featured, or lead image.
	LikelyHero bool

	// LikelyCaptioned is true when the image has an associated caption.
	LikelyCaptioned bool

	// LikelyEditorial combines several signals: inside an article,
	// inside a figure, or marked as hero/featured.
	LikelyEditorial bool

	// LikelyUI is true when signals suggest a UI element: tiny size,
	// icon/sprite/tracking patterns, data URI, etc.
	LikelyUI bool
}

// ImageSelector describes which images to select from a parsed set.
type ImageSelector struct {
	// IDs matches images whose HTML id attribute is in this set.
	// Case-sensitive.
	IDs []string

	// SrcContains matches images whose resolved src URL contains
	// any of these substrings. Case-insensitive.
	SrcContains []string
}

// ---------------------------------------------------------------------------
// Parser
// ---------------------------------------------------------------------------

// parseContext tracks ancestor state during the tree walk.
type parseContext struct {
	articleIndex int    // current article-like container index, -1 if none
	articleTag   string // tag name of current article container
	articleClass []string
	articleID    string
	inFigure     bool
	figCaption   string // accumulated from nearest figcaption
	inPicture    bool
}

// ParseImages extracts ImageRef entries from raw HTML with structural
// context.  baseURL is the page URL used to resolve relative src
// attributes.
//
// The parser recognises both modern semantic HTML (<article>, <figure>,
// <picture>) and older patterns where divs/sections/tables carry
// article-like or figure-like class names.
func ParseImages(htmlBody []byte, baseURL string) ([]ImageRef, error) {
	doc, err := html.Parse(strings.NewReader(string(htmlBody)))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}

	var refs []ImageRef
	ordinal := 0
	articleCounter := 0

	var walk func(*html.Node, parseContext)
	walk = func(n *html.Node, ctx parseContext) {
		if n.Type == html.ElementNode {
			// Check if this node opens a new structural context.
			ctx = updateContext(n, ctx, &articleCounter)

			if n.Data == "img" {
				ref := buildImageRef(n, base, ordinal, ctx)
				ordinal++
				if ref.Src != "" {
					refs = append(refs, ref)
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, ctx)
		}
	}

	walk(doc, parseContext{articleIndex: -1})
	return refs, nil
}

// updateContext adjusts the parse context when entering a new element.
func updateContext(n *html.Node, ctx parseContext, articleCounter *int) parseContext {
	tag := n.Data
	cls := attrVal(n, "class")
	id := attrVal(n, "id")
	clsLower := strings.ToLower(cls)
	idLower := strings.ToLower(id)

	// Article-like containers.
	if isArticleLike(tag, clsLower, idLower) {
		ctx.articleIndex = *articleCounter
		ctx.articleTag = tag
		ctx.articleClass = strings.Fields(cls)
		ctx.articleID = id
		*articleCounter++
	}

	// Figure-like containers.
	if isFigureLike(tag, clsLower, idLower) {
		ctx.inFigure = true
		ctx.figCaption = extractCaption(n)
	}

	// <picture> element.
	if tag == "picture" {
		ctx.inPicture = true
	}

	return ctx
}

// buildImageRef creates an ImageRef from an <img> node with the
// current parse context.
func buildImageRef(n *html.Node, base *url.URL, ordinal int, ctx parseContext) ImageRef {
	ref := ImageRef{
		Ordinal:      ordinal,
		ArticleIndex: ctx.articleIndex,
		InFigure:     ctx.inFigure,
		Caption:      ctx.figCaption,
		InPicture:    ctx.inPicture,
		ContainerTag: ctx.articleTag,
		ContainerClasses: ctx.articleClass,
		ContainerID:  ctx.articleID,
	}

	for _, a := range n.Attr {
		switch a.Key {
		case "src":
			if resolved, err := base.Parse(a.Val); err == nil {
				ref.Src = resolved.String()
			}
		case "data-src", "data-lazy-src", "data-original":
			// Lazy-loading variants — use as fallback if src is missing
			// or is a placeholder.
			if ref.Src == "" || isPlaceholderSrc(ref.Src) {
				if resolved, err := base.Parse(a.Val); err == nil {
					ref.Src = resolved.String()
				}
			}
		case "srcset":
			// If src was empty or a placeholder, pick the best from srcset.
			if ref.Src == "" || isPlaceholderSrc(ref.Src) {
				if best := bestFromSrcSet(a.Val, base); best != "" {
					ref.Src = best
				}
			}
		case "id":
			ref.ID = a.Val
		case "alt":
			ref.Alt = a.Val
		case "class":
			ref.Classes = strings.Fields(a.Val)
		case "width":
			ref.Width = parseIntAttr(a.Val)
		case "height":
			ref.Height = parseIntAttr(a.Val)
		}
	}

	// Derive semantic hints.
	ref.SemHints = deriveHints(ref)
	return ref
}

// ---------------------------------------------------------------------------
// Article-like detection
// ---------------------------------------------------------------------------

// isArticleLike returns true if the element looks like it wraps an
// article, story, or post — whether through semantic tags or old-style
// class/id patterns.
func isArticleLike(tag, clsLower, idLower string) bool {
	// Semantic tags.
	switch tag {
	case "article":
		return true
	case "main":
		return true
	}

	// Only consider container-ish tags for class/id matching —
	// not every <span> with "article" in its class is an article.
	switch tag {
	case "div", "section", "td", "li", "aside":
		// continue to class/id check
	default:
		return false
	}

	combined := clsLower + " " + idLower
	for _, p := range articlePatterns {
		if strings.Contains(combined, p) {
			return true
		}
	}
	return false
}

var articlePatterns = []string{
	"article",
	"story",
	"post-body",
	"post-content",
	"entry-content",
	"entry-body",
	"content-body",
	"content-main",
	"main-content",
	"feature-body",
	"lead-story",
	"lead-article",
	"hentry",      // microformat
	"h-entry",     // microformat2
	"blog-post",
	"news-item",
	"card--type-media", // Guardian-style cards
}

// ---------------------------------------------------------------------------
// Figure-like detection
// ---------------------------------------------------------------------------

// isFigureLike returns true if the element looks like it wraps a
// captioned or editorial image — <figure>, or a div with
// figure/media/image-wrapper in its class.
func isFigureLike(tag, clsLower, idLower string) bool {
	if tag == "figure" {
		return true
	}

	switch tag {
	case "div", "aside", "span", "section":
		// continue
	default:
		return false
	}

	combined := clsLower + " " + idLower
	for _, p := range figurePatterns {
		if strings.Contains(combined, p) {
			return true
		}
	}
	return false
}

var figurePatterns = []string{
	"figure",
	"fig-",
	"media-wrapper",
	"media-container",
	"image-wrapper",
	"image-container",
	"img-wrapper",
	"photo-wrapper",
	"picture-wrapper",
	"wp-caption",       // WordPress
	"gallery-item",
	"teaserimage",
	"article-image",
	"story-image",
	"featured-media",
	"post-thumbnail",
}

// ---------------------------------------------------------------------------
// Caption extraction
// ---------------------------------------------------------------------------

// extractCaption looks for caption text within a figure-like container.
// It checks for <figcaption>, or divs/spans with caption-like classes.
func extractCaption(figureNode *html.Node) string {
	var caption string
	var search func(*html.Node)
	search = func(n *html.Node) {
		if caption != "" {
			return // already found
		}
		if n.Type == html.ElementNode {
			tag := n.Data
			clsLower := strings.ToLower(attrVal(n, "class"))

			isCaptionEl := tag == "figcaption"
			if !isCaptionEl {
				for _, p := range captionPatterns {
					if strings.Contains(clsLower, p) {
						isCaptionEl = true
						break
					}
				}
			}

			if isCaptionEl {
				caption = strings.TrimSpace(textContent(n))
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			search(c)
		}
	}
	search(figureNode)
	return caption
}

var captionPatterns = []string{
	"caption",
	"figcaption",
	"wp-caption-text",
	"media-caption",
	"image-caption",
	"photo-caption",
	"img-caption",
}

// textContent returns the concatenated text content of a node and all
// its descendants, with whitespace normalised.
func textContent(n *html.Node) string {
	var sb strings.Builder
	var collect func(*html.Node)
	collect = func(node *html.Node) {
		if node.Type == html.TextNode {
			sb.WriteString(node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			collect(c)
		}
	}
	collect(n)
	return strings.Join(strings.Fields(sb.String()), " ")
}

// ---------------------------------------------------------------------------
// Semantic hints
// ---------------------------------------------------------------------------

// deriveHints analyses the image's own attributes and its container
// context to flag likely roles.
func deriveHints(ref ImageRef) ImageHints {
	var h ImageHints

	// --- UI detection ---
	if strings.HasPrefix(ref.Src, "data:") {
		h.LikelyUI = true
	}
	if (ref.Width > 0 && ref.Width < 32) || (ref.Height > 0 && ref.Height < 32) {
		h.LikelyUI = true
	}
	srcLower := strings.ToLower(ref.Src)
	for _, p := range uiPatterns {
		if strings.Contains(srcLower, p) {
			h.LikelyUI = true
			break
		}
	}

	// --- Hero/featured detection ---
	allClasses := strings.ToLower(strings.Join(ref.Classes, " "))
	idLower := strings.ToLower(ref.ID)
	containerClasses := strings.ToLower(strings.Join(ref.ContainerClasses, " "))
	containerID := strings.ToLower(ref.ContainerID)

	combined := allClasses + " " + idLower + " " + containerClasses + " " + containerID
	for _, p := range heroPatterns {
		if strings.Contains(combined, p) {
			h.LikelyHero = true
			break
		}
	}

	// --- Caption ---
	h.LikelyCaptioned = ref.Caption != ""

	// --- Editorial ---
	// An image is likely editorial if it's inside an article, inside a
	// figure, captioned, or flagged as hero — and not flagged as UI.
	if !h.LikelyUI {
		if ref.ArticleIndex >= 0 || ref.InFigure || h.LikelyCaptioned || h.LikelyHero {
			h.LikelyEditorial = true
		}
	}

	return h
}

var heroPatterns = []string{
	"hero",
	"featured",
	"lead-image",
	"lead-asset",
	"lead-media",
	"primary-image",
	"main-image",
	"main-media",
	"cover-image",
	"cover-photo",
	"splash",
	"banner-image",
	"top-image",
	"dcr-", // Guardian's dynamic content renderer
}

// uiPatterns are URL substrings commonly associated with UI images.
var uiPatterns = []string{
	"/icon", "/sprite", "/pixel", "/spacer",
	"/logo", "/favicon", "/badge", "/arrow",
	"/btn", "/button", ".svg",
	"tracker", "analytics", "beacon",
	"1x1", "blank.gif", "transparent.png",
}

// ---------------------------------------------------------------------------
// Srcset and placeholder helpers
// ---------------------------------------------------------------------------

// isPlaceholderSrc returns true if the src looks like a lazy-load
// placeholder rather than a real image URL.
func isPlaceholderSrc(src string) bool {
	lower := strings.ToLower(src)
	return strings.HasPrefix(lower, "data:") ||
		strings.Contains(lower, "placeholder") ||
		strings.Contains(lower, "blank.") ||
		strings.Contains(lower, "spacer.") ||
		strings.Contains(lower, "1x1") ||
		strings.Contains(lower, "pixel.")
}

// bestFromSrcSet picks the highest-resolution URL from a srcset attribute.
// Format: "url1 100w, url2 200w, url3 300w" or "url1 1x, url2 2x".
func bestFromSrcSet(srcset string, base *url.URL) string {
	var bestURL string
	var bestVal float64

	for _, entry := range strings.Split(srcset, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		parts := strings.Fields(entry)
		if len(parts) == 0 {
			continue
		}

		rawURL := parts[0]
		descriptor := float64(1)
		if len(parts) >= 2 {
			d := parts[1]
			d = strings.TrimRight(d, "wxWX")
			if v, err := strconv.ParseFloat(d, 64); err == nil {
				descriptor = v
			}
		}

		if descriptor > bestVal {
			if resolved, err := base.Parse(rawURL); err == nil {
				bestURL = resolved.String()
				bestVal = descriptor
			}
		}
	}
	return bestURL
}

// ---------------------------------------------------------------------------
// Attribute helpers
// ---------------------------------------------------------------------------

// attrVal returns the value of the named attribute on n, or "".
func attrVal(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// parseIntAttr parses a dimension attribute that might include "px"
// or other suffixes (old-style HTML).
func parseIntAttr(s string) int {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "px")
	s = strings.TrimSuffix(s, "PX")
	s = strings.TrimSuffix(s, "%") // won't be meaningful as int, but don't crash
	v, _ := strconv.Atoi(s)
	return v
}

// ---------------------------------------------------------------------------
// Filters
// ---------------------------------------------------------------------------

// FilterBySelector returns refs matching the selector criteria.
// An empty selector (no IDs and no SrcContains) returns nil.
func FilterBySelector(refs []ImageRef, sel ImageSelector) []ImageRef {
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

// FilterByOrdinals returns refs whose Ordinal is in the provided set.
func FilterByOrdinals(refs []ImageRef, ordinals []int) []ImageRef {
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

// FilterByArticle returns images belonging to article-like container
// at the given 0-based index.  Use index 0 for the first article on
// the page, 1 for the second, etc.
func FilterByArticle(refs []ImageRef, articleIndex int) []ImageRef {
	var out []ImageRef
	for _, r := range refs {
		if r.ArticleIndex == articleIndex {
			out = append(out, r)
		}
	}
	return out
}

// FilterEditorial returns images flagged as LikelyEditorial — those
// inside an article or figure context, captioned, or marked as
// hero/featured, excluding UI images.
func FilterEditorial(refs []ImageRef) []ImageRef {
	var out []ImageRef
	for _, r := range refs {
		if r.SemHints.LikelyEditorial {
			out = append(out, r)
		}
	}
	return out
}

// FilterCaptioned returns only images that have an associated caption.
func FilterCaptioned(refs []ImageRef) []ImageRef {
	var out []ImageRef
	for _, r := range refs {
		if r.SemHints.LikelyCaptioned {
			out = append(out, r)
		}
	}
	return out
}

// FilterHero returns images whose class/id or container class/id
// contains hero/featured/lead patterns.
func FilterHero(refs []ImageRef) []ImageRef {
	var out []ImageRef
	for _, r := range refs {
		if r.SemHints.LikelyHero {
			out = append(out, r)
		}
	}
	return out
}

// SkipUIImages returns only images not flagged as LikelyUI.
func SkipUIImages(refs []ImageRef) []ImageRef {
	var out []ImageRef
	for _, r := range refs {
		if !r.SemHints.LikelyUI {
			out = append(out, r)
		}
	}
	return out
}

// FirstFeaturedImage returns the leading editorial image from the
// first article on the page.  It tries, in order:
//
//  1. Hero-flagged image in the first article.
//  2. Captioned image in the first article.
//  3. First editorial image in the first article.
//  4. First captioned image anywhere on the page.
//  5. First editorial image anywhere on the page.
//
// Returns nil if nothing matches.
func FirstFeaturedImage(refs []ImageRef) *ImageRef {
	article0 := FilterByArticle(refs, 0)

	// 1. Hero in first article.
	for i := range article0 {
		if article0[i].SemHints.LikelyHero && !article0[i].SemHints.LikelyUI {
			return &article0[i]
		}
	}

	// 2. Captioned in first article.
	for i := range article0 {
		if article0[i].SemHints.LikelyCaptioned && !article0[i].SemHints.LikelyUI {
			return &article0[i]
		}
	}

	// 3. Any editorial in first article.
	for i := range article0 {
		if article0[i].SemHints.LikelyEditorial {
			return &article0[i]
		}
	}

	// 4. First captioned anywhere.
	for i := range refs {
		if refs[i].SemHints.LikelyCaptioned && !refs[i].SemHints.LikelyUI {
			return &refs[i]
		}
	}

	// 5. First editorial anywhere.
	for i := range refs {
		if refs[i].SemHints.LikelyEditorial {
			return &refs[i]
		}
	}

	return nil
}
