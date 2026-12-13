package web

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/i18n"
)

// crumbsRe finds a page's breadcrumb trail; crumbLinkRe its links and
// crumbCurrentRe the current page's crumb.
var (
	crumbsRe       = regexp.MustCompile(`(?s)<nav aria-label="Breadcrumb".*?</nav>`)
	crumbLinkRe    = regexp.MustCompile(`<a href="([^"]*)"`)
	crumbCurrentRe = regexp.MustCompile(`aria-current="page"[^>]*>([^<]*)<`)
)

// TestLakeBreadcrumbs: a Lake township's page is the current crumb after
// links to Lake's home and the townships list, and the list is current after
// Lake's home (#202).
func TestLakeBreadcrumbs(t *testing.T) {
	ts := newLangSite(t)
	for _, tc := range []struct {
		path    string
		links   []string
		current string
	}{
		{"/il/lake/townships/antioch", []string{"/il/lake", "/il/lake/townships"}, "Antioch"},
		{"/il/lake/townships", []string{"/il/lake"}, "Townships"},
	} {
		code, _, body := noFollow(t, ts.URL+tc.path)
		if code != http.StatusOK {
			t.Fatalf("%s: %d", tc.path, code)
		}
		nav := crumbsRe.FindString(body)
		var links []string
		for _, m := range crumbLinkRe.FindAllStringSubmatch(nav, -1) {
			links = append(links, m[1])
		}
		cur := crumbCurrentRe.FindStringSubmatch(nav)
		if !slices.Equal(links, tc.links) || cur == nil || cur[1] != tc.current {
			t.Errorf("%s: crumbs link %q, current %v; want %q, current %q", tc.path, links, cur, tc.links, tc.current)
		}
	}
}

// TestLakeCheckURLs: a Lake check has one URL (a dashed PIN answers 301 to
// its digits), and a Cook PIN in a Lake check's URL gets Lake's 404 with the
// link to its Cook check, as Lake's search offers; any other unknown PIN gets
// Lake's 404 with no such link (#203).
func TestLakeCheckURLs(t *testing.T) {
	ts := newLangSite(t)
	const cookLink = `href="/il/cook/check/13331030130000"`
	if code, loc, _ := noFollow(t, ts.URL+"/il/lake/check/02-07-401-105"); code != http.StatusMovedPermanently || loc != "/il/lake/check/0207401105" {
		t.Errorf("dashed Lake PIN: %d %q, want 301 to /il/lake/check/0207401105", code, loc)
	}
	for _, tc := range []struct {
		path string
		cook bool
	}{
		{"/il/lake/check/13331030130000", true},
		{"/il/lake/check/13-33-103-013-0000", true},
		{"/il/lake/check/13331030130000/file", true},
		{"/il/lake/check/0207409999", false}, // a Lake-shaped PIN not in the fixture
		{"/il/lake/check/1333103013", false}, // 10 digits are never a Cook parcel
	} {
		code, loc, body := noFollow(t, ts.URL+tc.path)
		if code != http.StatusNotFound || !strings.Contains(body, `<a href="/il/lake" class=`) {
			t.Errorf("%s: %d %q, want Lake's 404", tc.path, code, loc)
		}
		if got := strings.Contains(body, cookLink); got != tc.cook {
			t.Errorf("%s: links to the Cook check: %v, want %v", tc.path, got, tc.cook)
		}
	}
}

// TestLakeDatesLine: Lake's landing and townships pages say no township's
// session dates are posted until one is, then point to the township pages
// (#201).
func TestLakeDatesLine(t *testing.T) {
	old := county.LakeWindows
	t.Cleanup(func() { county.LakeWindows = old })

	county.LakeWindows = map[int]map[string]county.LakeWindow{}
	if got := lakeDatesLine(i18n.En); !strings.HasPrefix(got, "The county hasn't posted any township's 2027 dates yet.") {
		t.Errorf("no dates posted: %q", got)
	}
	// Made up: the county hasn't posted any 2027 dates. A half-entered
	// window counts as not posted.
	county.LakeWindows = map[int]map[string]county.LakeWindow{county.LakeSession: {"Ela": {Published: county.LakeDate("2027-07-26")}}}
	if got := lakeDatesLine(i18n.En); !strings.HasPrefix(got, "The county hasn't posted any township's 2027 dates yet.") {
		t.Errorf("a half-entered window: %q", got)
	}
	county.LakeWindows = map[int]map[string]county.LakeWindow{county.LakeSession: {"Ela": {Published: county.LakeDate("2027-07-26"), Deadline: county.LakeDate("2027-08-25")}}}
	if got := lakeDatesLine(i18n.En); !strings.HasPrefix(got, "Each township's page has its 2027 dates") {
		t.Errorf("one township's dates posted: %q", got)
	}
}

// TestLakeSaleYear: the sale rule's January 1 follows the appeal the page
// points to. When the compared values are an earlier year's than the coming
// session, both years' dates are named; in the session's year, that year's
// alone (#199).
func TestLakeSaleYear(t *testing.T) {
	sale := &comps.Sale{Date: "2025-01-17", Price: 350000}
	for _, tc := range []struct {
		year      int
		want, not string
	}{
		{2026, "January 1, 2026, for appeals of 2026 values, and January 1, 2027, for the 2027 appeal.", ""},
		{2027, "within 12 months of January 1, 2027, as possible evidence", "2026"},
	} {
		got := lakeSaleText(i18n.En, &comps.Report{Year: tc.year, RecentSale: sale})
		if !strings.Contains(got, tc.want) || (tc.not != "" && strings.Contains(got, tc.not)) {
			t.Errorf("roll year %d: %q, want it to contain %q", tc.year, got, tc.want)
		}
	}
}
