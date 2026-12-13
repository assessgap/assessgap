package web

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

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
	s := county.LakeSession
	none := fmt.Sprintf("The county hasn't posted any township's %d dates yet.", s)
	day := func(md string) time.Time { return county.LakeDate(fmt.Sprintf("%d-%s", s, md)) }

	county.LakeWindows = map[int]map[string]county.LakeWindow{}
	if got := lakeDatesLine(i18n.En); !strings.HasPrefix(got, none) {
		t.Errorf("no dates posted: %q", got)
	}
	// Made-up dates. A half-entered window counts as not posted.
	county.LakeWindows = map[int]map[string]county.LakeWindow{s: {"Ela": {Published: day("07-26")}}}
	if got := lakeDatesLine(i18n.En); !strings.HasPrefix(got, none) {
		t.Errorf("a half-entered window: %q", got)
	}
	county.LakeWindows = map[int]map[string]county.LakeWindow{s: {"Ela": {Published: day("07-26"), Deadline: day("08-25")}}}
	if got, want := lakeDatesLine(i18n.En), fmt.Sprintf("Each township's page has its %d dates", s); !strings.HasPrefix(got, want) {
		t.Errorf("one township's dates posted: %q, want it to start %q", got, want)
	}
}

// TestLakeSaleYear: the sale rule's January 1 is the one for the appeal the
// page points to: the coming session's when the values are an earlier
// year's. A sale in that window is stated with the rule; a sale only in the
// roll year's window is stated with the fact that it falls outside (#199).
// Sales are newest first, as the engine loads them; RecentSale is the roll
// year's (comps.RecentSaleIn).
func TestLakeSaleYear(t *testing.T) {
	s := county.LakeSession
	const sold = "a sale the county's records mark as qualified. "
	rule := func(y int) string {
		return fmt.Sprintf("The Board of Review considers an arm's-length sale within 12 months of January 1, %d, as possible evidence of a home's value.", y)
	}
	outside := fmt.Sprintf("This sale was more than 12 months before January 1, %d, the date the Board's rule uses for the %d appeal.", s, s)
	sale := func(y int, md string, price float64) comps.Sale {
		return comps.Sale{Date: fmt.Sprintf("%d-%s", y, md), Price: price}
	}
	inBoth := sale(s-1, "03-02", 300000)    // in the roll year's window and the session's
	rollOnly := sale(s-2, "01-17", 350000)  // in the roll year's window only
	sessionOnly := sale(s, "02-01", 410000) // after the roll year's window, in the session's
	for _, tc := range []struct {
		name   string
		year   int
		sales  []comps.Sale
		recent *comps.Sale
		want   string
	}{
		{"older roll, sale in the session's window", s - 1, []comps.Sale{inBoth, rollOnly}, &inBoth,
			fmt.Sprintf("This home sold for $300,000 on March 2, %d, ", s-1) + sold + rule(s)},
		{"older roll, sale outside the session's window", s - 1, []comps.Sale{rollOnly}, &rollOnly,
			fmt.Sprintf("This home sold for $350,000 on January 17, %d, ", s-2) + sold + outside},
		{"older roll, sale after the roll year's window", s - 1, []comps.Sale{sessionOnly, rollOnly}, &rollOnly,
			fmt.Sprintf("This home sold for $410,000 on February 1, %d, ", s) + sold + rule(s)},
		{"older roll, no sale in either window", s - 1, []comps.Sale{sale(s-3, "06-01", 200000)}, nil, ""},
		{"session's roll", s, []comps.Sale{inBoth}, &inBoth,
			fmt.Sprintf("This home sold for $300,000 on March 2, %d, ", s-1) + sold + rule(s)},
	} {
		got := lakeSaleText(i18n.En, &comps.Report{Year: tc.year, Sales: tc.sales, RecentSale: tc.recent})
		if got != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, tc.want)
		}
	}
}
