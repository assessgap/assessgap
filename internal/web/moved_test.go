package web

import (
	"bufio"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/i18n"
)

// premoveSitemap is the fixture site's sitemap before the move under
// /il/<county>/ (docs/dev/county-urls.md), written by main's server.
func premoveSitemap(t *testing.T, name string) []string {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var ps []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := sc.Text(); l != "" && !strings.HasPrefix(l, "#") {
			ps = append(ps, l)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return ps
}

// movedTo is where an old path moved, by its first segment, hardcoded here
// rather than read from canonical.go: Cook's pages under /il/cook, Lake's
// /lake under /il/lake; any other path didn't move ("").
func movedTo(p string) string {
	for _, seg := range []string{"/check", "/townships", "/deadlines", "/data", "/guides"} {
		if p == seg || strings.HasPrefix(p, seg+"/") {
			return "/il/cook" + p
		}
	}
	if p == "/lake" || strings.HasPrefix(p, "/lake/") {
		return "/il/lake" + strings.TrimPrefix(p, "/lake")
	}
	return ""
}

// TestOldURLsRedirect: every URL the sitemap listed before the move, in
// every language, and every other old shape (a check's steps and PDF with
// answers, a calendar, a CSV, Lake's pages, dashed PINs, trailing slashes)
// answers one 301 to its new home with the query kept, which answers 200.
// A page that didn't move answers 200 at once. Old links in sent emails,
// shared reports and search engines depend on it.
func TestOldURLsRedirect(t *testing.T) {
	ts := newLangSite(t, i18n.Es, i18n.Pl)
	type hop struct{ old, to string }
	var hops []hop
	for _, p := range premoveSitemap(t, "premove-sitemap-fixture.txt") {
		hops = append(hops, hop{p, movedTo(p)})
	}
	if len(hops) < 50 {
		t.Fatalf("%d pre-move sitemap URLs, want the fixture's 59", len(hops))
	}
	const pin, lakePIN = "13331030130000", "0207401105"
	hops = append(hops,
		hop{"/check/" + pin, "/il/cook/check/" + pin},
		hop{"/check/" + pin + "/checks", "/il/cook/check/" + pin + "/checks"},
		hop{"/check/" + pin + "/packet?rec=no&wrong=sqft", "/il/cook/check/" + pin + "/packet?rec=no&wrong=sqft"},
		hop{"/check/" + pin + "/file?rec=no&wrong=sqft", "/il/cook/check/" + pin + "/file?rec=no&wrong=sqft"},
		hop{"/check/" + pin + "/after?rec=no&wrong=sqft", "/il/cook/check/" + pin + "/after?rec=no&wrong=sqft"},
		hop{"/check/" + pin + "/details?from=%2Fcheck%2F" + pin, "/il/cook/check/" + pin + "/details?from=%2Fcheck%2F" + pin},
		hop{"/check/" + pin + "/report.pdf", "/il/cook/check/" + pin + "/report.pdf"},
		hop{"/check/" + pin + "/report.pdf?rec=no&wrong=sqft", "/il/cook/check/" + pin + "/report.pdf?rec=no&wrong=sqft"},
		// Dashes and trailing slashes are fixed in the same hop.
		hop{"/check/13-33-103-013-0000/file/?rec=no", "/il/cook/check/" + pin + "/file?rec=no"},
		hop{"/townships/", "/il/cook/townships"},
		hop{"/guides/written-statement/", "/il/cook/guides/written-statement"},
		hop{"/townships/jefferson.ics", "/il/cook/townships/jefferson.ics"},
		hop{"/data/board-of-review-townships.csv", "/il/cook/data/board-of-review-townships.csv"},
		hop{"/lake", "/il/lake"},
		hop{"/lake/", "/il/lake"},
		hop{"/lake/townships", "/il/lake/townships"},
		hop{"/lake/townships/antioch", "/il/lake/townships/antioch"},
		hop{"/lake/check/" + lakePIN, "/il/lake/check/" + lakePIN},
		hop{"/lake/check/02-07-401-105/file", "/il/lake/check/" + lakePIN + "/file"},
		hop{"/lake/check/" + lakePIN + "/report.pdf", "/il/lake/check/" + lakePIN + "/report.pdf"},
		hop{"/lake/search?q=no+such+street", "/il/lake/search?q=no+such+street"},
		// Unmoved pages keep their URLs.
		hop{"/search?q=no+such+street", ""},
		hop{"/methodology", ""},
	)
	for _, l := range []i18n.Lang{i18n.En, i18n.Es, i18n.Pl} {
		for _, h := range hops {
			// Files that are the same in every language (the PDF, the
			// calendar, the CSV) have no language prefix, before or after.
			old, to := i18n.Path(l, h.old), i18n.Path(l, h.to)
			code, loc, _ := noFollow(t, ts.URL+old)
			if to == "" {
				if code != http.StatusOK {
					t.Errorf("%s: %d %q, want 200 (it didn't move)", old, code, loc)
				}
				continue
			}
			if code != http.StatusMovedPermanently || loc != to {
				t.Errorf("%s: %d %q, want 301 %q", old, code, loc, to)
				continue
			}
			if code, loc, _ := noFollow(t, ts.URL+to); code != http.StatusOK {
				t.Errorf("%s → %s: %d %q, want 200 (one hop)", old, to, code, loc)
			}
		}
	}
}

// TestOldLakeURLsWithLakeOff: with Lake off, /lake is the site's 404 as
// before the move, never a redirect that would name Lake's new home.
func TestOldLakeURLsWithLakeOff(t *testing.T) {
	ts := newTestServer(t)
	for _, p := range []string{"/lake", "/lake/townships", "/lake/check/0207401105", "/il/lake", "/il/lake/check/0207401105", "/il/lake/check/02-07-401-105"} {
		if code, loc, _ := noFollow(t, ts.URL+p); code != http.StatusNotFound {
			t.Errorf("%s: %d %q, want 404 with Lake off", p, code, loc)
		}
	}
}

// TestProdSitemapMoves: every URL production's sitemap listed before the
// move (691 on 2026-12-12) has a new home of the same shape under
// /il/cook, or is a site-wide page that stayed. The fixture can't serve
// every neighborhood; SMOKE_OLD_URLS=1 scripts/smoke.sh walks them all
// against the live site after the deploy.
func TestProdSitemapMoves(t *testing.T) {
	s := &Server{}
	ps := premoveSitemap(t, "premove-sitemap-prod.txt")
	if len(ps) != 691 {
		t.Fatalf("%d URLs, want 691", len(ps))
	}
	stay := []string{"/", "/how-it-works", "/methodology", "/about", "/terms", "/privacy"}
	for _, p := range ps {
		want := movedTo(p)
		if want == "" {
			if !slices.Contains(stay, p) {
				t.Errorf("%s: neither moved nor a site-wide page", p)
			}
			want = p
		}
		if got := s.canonicalPath(p); got != want {
			t.Errorf("%s → %s, want %s", p, got, want)
		}
	}
}

// oldShape is a site path in a pre-move shape: one that now only redirects.
var oldShape = regexp.MustCompile(`^(/(es|pl))*/(check|townships|deadlines|data|guides|lake)([/?#.]|$)`)

// siteLinks are a page's links and form targets on the site.
var siteLinks = regexp.MustCompile(`(?:href|action|hx-get|src)="(/[^"/][^"]*|/)"`)

// TestNoLinkToOldURL: no page links to a URL that only redirects now, in
// any language, with Lake on: the guided check's screens, the townships,
// guides, deadlines, data, the search, Lake's pages and the 404s. A link
// through a redirect costs a visitor a round trip and spends crawl budget.
func TestNoLinkToOldURL(t *testing.T) {
	ts := newLangSite(t, i18n.Es, i18n.Pl)
	_, _, sm := noFollow(t, ts.URL+"/sitemap.xml")
	var pages []string
	for _, m := range regexp.MustCompile(`<loc>([^<]+)</loc>`).FindAllStringSubmatch(sm, -1) {
		pages = append(pages, strings.TrimPrefix(m[1], ts.URL))
	}
	if len(pages) < 150 {
		t.Fatalf("%d sitemap pages, want the fixture's 177", len(pages))
	}
	const pin = "13331030130000"
	for _, p := range []string{
		"/il/cook/check/" + pin, "/il/cook/check/" + pin + "/checks", "/il/cook/check/" + pin + "/packet?rec=no&wrong=sqft",
		"/il/cook/check/" + pin + "/file?rec=no", "/il/cook/check/" + pin + "/after", "/il/cook/check/" + pin + "/details",
		"/il/cook/check/13331120411001", "/il/cook/check/13331020180000/file", "/il/cook/check/0207401105",
		"/search?q=" + pin[:10], "/search?q=s+morgan", "/search?q=s+morgan&for=township", "/no-such-page", "/il/cook/townships/nowhere",
		"/il/lake", "/il/lake/townships", "/il/lake/townships/antioch", "/il/lake/check/0207401105", "/il/lake/check/0207401105/file",
		"/il/lake/search?q=0207401", "/il/lake/nope",
	} {
		pages = append(pages, p, i18n.Path(i18n.Es, p))
	}
	for _, p := range pages {
		_, _, body := noFollow(t, ts.URL+p)
		for _, m := range siteLinks.FindAllStringSubmatch(body, -1) {
			if oldShape.MatchString(m[1]) {
				t.Errorf("%s links to %s, a URL that only redirects", p, m[1])
			}
		}
	}
	// Downloads that name the site: the CSVs cite their page, the calendar
	// links its township.
	for _, p := range []string{"/il/cook/data/board-of-review-townships.csv", "/il/cook/data/board-of-review-neighborhoods.csv",
		"/il/cook/data/board-of-review-classes.csv", "/il/cook/data/board-of-review-class-groups.csv", "/il/cook/townships/jefferson.ics"} {
		code, _, body := noFollow(t, ts.URL+p)
		if code != http.StatusOK {
			t.Errorf("%s: %d", p, code)
		}
		if m := oldSiteURL.FindString(body); m != "" {
			t.Errorf("%s names %s, a URL that only redirects", p, m)
		}
	}
}

// oldSiteURL is an absolute site URL in a pre-move shape.
var oldSiteURL = regexp.MustCompile(`assessgap\.com(/(es|pl))*/(check|townships|deadlines|data|guides|lake)([/?#.,\s"]|$)`)
