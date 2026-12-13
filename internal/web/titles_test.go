package web

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// checkMeta fails t unless title is a search-result title (1–60 characters,
// decoded) and desc a meta description (70–160).
func checkMeta(t *testing.T, where, title, desc string) {
	t.Helper()
	if n := utf8.RuneCountInString(title); n == 0 || n > views.MaxTitle {
		t.Errorf("%s: title is %d characters, want 1–%d: %q", where, n, views.MaxTitle, title)
	}
	if n := utf8.RuneCountInString(desc); n < 70 || n > views.MaxDesc {
		t.Errorf("%s: description is %d characters, want 70–%d: %q", where, n, views.MaxDesc, desc)
	}
}

// TestSitemapTitles renders every sitemap URL (home, static pages, /data,
// /deadlines, /townships, each township and guide, the neighborhood pages)
// and checks that each title fits a search result, no two pages share one,
// each description fits too, and the link preview says the same as the tab.
func TestSitemapTitles(t *testing.T) {
	_, ts := newSite(t, false)
	_, _, sm := get(t, ts.URL+"/sitemap.xml")
	locs := regexp.MustCompile(`<loc>([^<]*)</loc>`).FindAllStringSubmatch(string(sm), -1)
	if len(locs) < 50 {
		t.Fatalf("%d sitemap URLs", len(locs))
	}
	titleRe := regexp.MustCompile(`<title>([^<]*)</title>`)
	descRe := regexp.MustCompile(`<meta name="description" content="([^"]*)"`)
	ogRe := regexp.MustCompile(`<meta property="og:title" content="([^"]*)"`)
	titles, descs := map[string]string{}, map[string]string{}
	for _, l := range locs {
		status, _, b := get(t, l[1])
		path := strings.TrimPrefix(l[1], ts.URL)
		if status != 200 {
			t.Errorf("%s: status %d", path, status)
			continue
		}
		var title, desc, og string
		if m := titleRe.FindSubmatch(b); m != nil {
			title = html.UnescapeString(string(m[1]))
		}
		if m := descRe.FindSubmatch(b); m != nil {
			desc = html.UnescapeString(string(m[1]))
		}
		if m := ogRe.FindSubmatch(b); m != nil {
			og = html.UnescapeString(string(m[1]))
		}
		checkMeta(t, path, title, desc)
		if og != title {
			t.Errorf("%s: og:title %q, title %q", path, og, title)
		}
		if other, dup := titles[title]; dup {
			t.Errorf("%s and %s share the title %q", path, other, title)
		}
		if other, dup := descs[desc]; dup {
			t.Errorf("%s and %s share the description %q", path, other, desc)
		}
		titles[title], descs[desc] = path, path
	}
}

// TestTownshipTitlesAllStates checks every township's title and description
// on every day of 2026 and 2027, so each window state (open, upcoming,
// closed, not posted, Assessor-only) is checked for every name, the longest
// included, whatever today's date: within the limits, and no two townships
// with one title on the same day. /townships' description too.
func TestTownshipTitlesAllStates(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for now := time.Date(2026, 1, 1, 12, 0, 0, 0, chicago); now.Year() < 2028; now = now.AddDate(0, 0, 1) {
		titles := map[string]string{}
		for _, name := range bor.Townships {
			title, desc, _ := townshipMeta(i18n.En, name, now, compiledDates)
			where := fmt.Sprintf("%s on %s", name, now.Format(time.DateOnly))
			checkMeta(t, where, views.TabTitle(title), desc)
			if other, dup := titles[title]; dup {
				t.Errorf("%s and %s share the title %q", where, other, title)
			}
			titles[title] = name
			state := bor.StatusOf(name, now).State.Slug()
			if bor.StatusOf(name, now).State != bor.Open && assessor.StatusOf(name, now).State == assessor.Open {
				state = "assessor-only"
			}
			seen[state]++
			if !strings.Contains(desc, "Cook County") || !strings.Contains(title, "(Cook Co") {
				t.Errorf("%s: title or description lacks the county: %q, %q", where, title, desc)
			}
		}
		checkMeta(t, "/il/cook/townships on "+now.Format(time.DateOnly), "Cook County property tax appeal dates by township", townshipsDesc(i18n.En, now))
	}
	for _, s := range []string{"open", "upcoming", "closed", "unscheduled", "assessor-only"} {
		if seen[s] == 0 {
			t.Errorf("no township was %s on any day checked", s)
		}
	}
}

// TestNbhdTitles checks neighborhood titles and descriptions for the longest
// place names on the 2026-12-05 serving database (64 characters, four
// Chicago ZIP codes, three municipalities) in the longest townships: within
// the limits, unique by code, and the place named in the description,
// without its ZIP codes at most.
func TestNbhdTitles(t *testing.T) {
	munis := func(names ...string) []placeCount {
		var ps []placeCount
		for i, n := range names {
			ps = append(ps, placeCount{n, 100 - i})
		}
		return ps
	}
	tests := []struct {
		f     nbhdFacts
		title string
	}{
		{nbhdFacts{code: "38026", township: "Wheeling", homes: 1000, noMuni: 200,
			munis: munis("Arlington Heights", "Prospect Heights"), zips: munis("60056", "60004", "60070")},
			"Arlington Heights area tax appeals, neighborhood 38026"},
		{nbhdFacts{code: "74042", township: "North Chicago", homes: 1000,
			munis: munis("Chicago"), zips: munis("60625", "60613", "60618", "60640")},
			"Chicago 60625 area property tax appeals, neighborhood 74042"},
		{nbhdFacts{code: "74012", township: "North Chicago", homes: 1000,
			munis: munis("Chicago"), zips: munis("60614")},
			"Chicago (ZIP 60614) property tax appeals, neighborhood 74012"},
		{nbhdFacts{code: "16094", township: "Elk Grove", homes: 1000,
			munis: munis("Elk Grove Village", "Des Plaines", "Mt Prospect")},
			"Elk Grove Village area tax appeals, neighborhood 16094"},
		{nbhdFacts{code: "77011", township: "South Chicago", homes: 1000, zips: munis("60617", "60633")},
			"ZIP 60617, 60633 property tax appeals, neighborhood 77011"},
		{nbhdFacts{code: "27080", township: "Oak Park", homes: 1000, munis: munis("Oak Park")},
			"Oak Park property tax appeals, neighborhood 27080"},
	}
	for _, tt := range tests {
		title, desc := nbhdMeta(i18n.En, tt.f, "1,234", "2023–2025")
		where := "neighborhood " + tt.f.code
		checkMeta(t, where, views.TabTitle(title), desc)
		if title != tt.title {
			t.Errorf("%s: title %q, want %q", where, title, tt.title)
		}
		named := false
		for _, p := range placeLabels(i18n.En, tt.f)[:min(2, len(placeLabels(i18n.En, tt.f)))] {
			named = named || strings.HasPrefix(desc, p+", "+tt.f.township+" Township, Cook County, neighborhood "+tt.f.code+": 1,234 ")
		}
		if !named {
			t.Errorf("%s: description lacks the place, township or count: %q", where, desc)
		}
	}
}
