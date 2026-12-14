package views

import (
	"context"
	"github.com/assessgap/assessgap/internal/county"
	"unicode/utf8"

	"github.com/assessgap/assessgap/internal/i18n"
)

// Share is the link-preview (Open Graph, Twitter card) and canonical-URL
// information for one request. Package web puts it in the render context, so
// Layout's signature stays the same for every page.
type Share struct {
	Origin    string // "https://assessgap.com"
	URL       string // og:url, absolute
	Canonical string // <link rel="canonical">; "" for pages that aren't indexed
	Image     string // og:image, absolute
	// Private pages (reports) get a generic preview: previews are cached by
	// third parties, so a shared report link must never carry an address or PIN.
	Private bool
	Path    string // the request path, for marking the current page in the header
	// NotFound marks a 404, whose header marks no page current: the path
	// names a page that isn't there (#69).
	NotFound bool
	// Langs are the languages the server enables besides English (none by
	// default): the page links to itself in each, and an indexed page lists
	// them as alternates. PathQuery is the request's English path and query,
	// which each language's link prefixes (docs/design/i18n.md).
	Langs     []i18n.Lang
	PathQuery string
	// SwitchPath, when set, is where the language links lead instead of
	// PathQuery: an English path, for a page whose own URL would be a dead
	// end in another language (a 404, a POST result).
	SwitchPath string
	// Alternates are an indexed page's URLs in every language, for its
	// hreflang links; none when no other language is on.
	Alternates []Alternate
	// MultiCounty: the site-wide search covers more than one county (Lake
	// with -lake-public), so the site's frame names each (countiesKey).
	MultiCounty bool
}

// searchKey is countiesKey for a search's words: the townships page's
// search finds Cook's townships only, so its words name Cook alone.
func searchKey(ctx context.Context, f SearchFor, key string) string {
	if f == ForTownship {
		return key
	}
	return countiesKey(ctx, key)
}

// countiesKey is the catalog key for the site-wide words key, worded for
// the counties the search covers: key itself names Cook County alone, and
// key+"_counties" Cook and Lake once Lake is public.
func countiesKey(ctx context.Context, key string) string {
	if shareFrom(ctx).MultiCounty {
		return key + "_counties"
	}
	return key
}

// Alternate is one language's URL of a page, for <link rel="alternate">;
// Lang "x-default" is the one for readers of any other language.
type Alternate struct {
	Lang string
	URL  string
}

type shareKey struct{}

// WithShare returns ctx carrying sh for Layout.
func WithShare(ctx context.Context, sh Share) context.Context {
	return context.WithValue(ctx, shareKey{}, sh)
}

func shareFrom(ctx context.Context) Share {
	sh, _ := ctx.Value(shareKey{}).(Share)
	return sh
}

// headerPath is the path the header marks its current item by: none on a 404.
func headerPath(ctx context.Context) string {
	if sh := shareFrom(ctx); !sh.NotFound {
		return sh.Path
	}
	return ""
}

// usesHTMX reports whether a page loads htmx. The guided check's pages don't:
// htmx writes the page's path and query to sessionStorage the moment it
// loads, whatever its history setting, and on /check/ the query holds the
// homeowner's answers, which must live only in the URL (#92). Not loading it
// there is the fix no later htmx version can undo. The one form those pages
// have, the email signup, is posted in place by flow.js (and without
// JavaScript as a plain form, which gets the full result page).
func usesHTMX(path string) bool {
	return !county.IsCheckPath(path)
}

// MaxTitle is the longest page title, in characters: Bing and Google cut
// search-result titles at about 60.
const MaxTitle = 60

const titleSuffix = " · AssessGap"

// TabTitle is a page's <title>: t, with " · AssessGap" when that still fits
// in MaxTitle. On a long title the place and date matter more than the name.
func TabTitle(t string) string {
	if utf8.RuneCountInString(t+titleSuffix) <= MaxTitle {
		return t + titleSuffix
	}
	return t
}

// FitTitle is the first of titles, most detailed first, that fits in
// MaxTitle, or the last one.
func FitTitle(titles ...string) string { return first(MaxTitle, titles) }

func first(limit int, ss []string) string {
	for _, s := range ss {
		if utf8.RuneCountInString(s) <= limit {
			return s
		}
	}
	return ss[len(ss)-1]
}

// FirstDesc is the first of descs, most detailed first, that fits in
// MaxDesc, or the last one.
func FirstDesc(descs ...string) string { return first(MaxDesc, descs) }

// MaxDesc is the longest meta description, in characters, before search
// results cut it.
const MaxDesc = 160

// FitDesc is base followed by the first of alts, longest first, that still
// fits in MaxDesc, or base alone: detail a long description can lose.
func FitDesc(base string, alts ...string) string {
	for _, a := range alts {
		if utf8.RuneCountInString(base+a) <= MaxDesc {
			return base + a
		}
	}
	return base
}

// The generic link preview's words, as catalog keys.
const (
	shareTitle = "frame.share.title"
	shareDesc  = "frame.share.desc"
	shareAlt   = "frame.share.image_alt"

	lakeShareTitle = "frame.share.lake_title"
	lakeShareDesc  = "frame.share.lake_desc"
)

// previewText is the title and description a link preview shows.
func (sh Share) previewText(ctx context.Context, title, desc string) (string, string) {
	if sh.Private {
		return T(ctx, countiesKey(ctx, shareTitle)), T(ctx, countiesKey(ctx, shareDesc))
	}
	if desc == "" {
		desc = T(ctx, countiesKey(ctx, shareDesc))
	}
	return title, desc
}
