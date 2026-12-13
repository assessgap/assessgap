package golden_test

import (
	"context"
	"errors"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/golden"
	"github.com/assessgap/assessgap/internal/packet"
	"github.com/assessgap/assessgap/internal/store"
	"github.com/assessgap/assessgap/internal/web"
)

// lakeSite serves the Cook and Lake fixtures with Lake turned on, or off.
func lakeSite(t *testing.T, on bool) *httptest.Server {
	t.Helper()
	app, err := store.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	site, err := web.New(fixture.Open(t), app, false, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if on {
		if err := site.EnableLake(fixture.OpenLake(t)); err != nil {
			t.Fatal(err)
		}
	}
	<-site.Ready()
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func get(t *testing.T, url string) (int, http.Header, string) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, string(b)
}

var lakePaths = []string{"/il/lake", "/il/lake/townships", "/il/lake/townships/ela", "/il/lake/check/0207401105", "/il/lake/check/0207401105/file",
	"/il/lake/check/0207401105/report.pdf", "/il/lake/search?q=0207401105"}

// TestLakeUnavailable: a Lake file that isn't Lake's (here Cook's) is
// refused; as serve does then, Lake stays off and /healthz answers 503 with a
// "lake:" line, while Cook serves as usual.
func TestLakeUnavailable(t *testing.T) {
	app, err := store.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	site, err := web.New(fixture.Open(t), app, false, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	err = site.EnableLake(fixture.Open(t))
	if err == nil {
		t.Fatal("EnableLake took Cook's database")
	}
	site.LakeUnavailable(err.Error())
	<-site.Ready()
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)
	if code, _, body := get(t, ts.URL+"/healthz"); code != http.StatusServiceUnavailable || !strings.Contains(body, "lake: the Lake database lacks lake_meta") {
		t.Errorf("/healthz: %d %q, want 503 naming Lake's missing table", code, body)
	}
	for p, want := range map[string]int{"/il/lake": 404, "/il/lake/check/0207401105": 404, "/": 200, "/il/cook/check/13331030130000": 200} {
		if code, _, _ := get(t, ts.URL+p); code != want {
			t.Errorf("%s: %d, want %d", p, code, want)
		}
	}
}

// TestLakeHiddenWhenOff: without Lake's database every Lake path is the
// site's 404, and a Lake signup is refused.
func TestLakeHiddenWhenOff(t *testing.T) {
	ts := lakeSite(t, false)
	for _, p := range lakePaths {
		if code, _, _ := get(t, ts.URL+p); code != http.StatusNotFound {
			t.Errorf("Lake off: %s answers %d, want 404", p, code)
		}
	}
	resp, err := http.PostForm(ts.URL+"/notify", map[string][]string{"reason": {"lake-township-opens"}, "township": {"ela"}, "email": {"a@example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Lake off: a Lake signup answers %d, want 404", resp.StatusCode)
	}
}

// TestLakeHiddenWhenOn: with Lake on its pages answer, are noindex, and
// nothing public links to them: not the sitemap or the home page. (Cook's
// search does link a Lake PIN to its Lake check: TestShortPINNeverCook.)
func TestLakeHiddenWhenOn(t *testing.T) {
	ts := lakeSite(t, true)
	for _, p := range lakePaths {
		code, h, _ := get(t, ts.URL+p)
		if code != http.StatusOK && code != http.StatusSeeOther {
			t.Errorf("Lake on: %s answers %d", p, code)
		}
		if !strings.Contains(h.Get("X-Robots-Tag"), "noindex") {
			t.Errorf("Lake on: %s is not noindex", p)
		}
	}
	// The township page's signup takes a Lake township and nothing else.
	for _, tc := range []struct {
		township, pin string
		want          int
	}{{"ela", "", http.StatusOK}, {"nowhere", "", http.StatusNotFound}} {
		resp, err := http.PostForm(ts.URL+"/notify", map[string][]string{"reason": {"lake-township-opens"}, "township": {tc.township},
			"pin": {tc.pin}, "email": {"a@example.com"}})
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("Lake signup for %q (pin %q): %d, want %d", tc.township, tc.pin, resp.StatusCode, tc.want)
		}
	}
	for _, p := range []string{"/sitemap.xml", "/", "/il/cook/townships", "/how-it-works"} {
		// Cook's own Lake Township is /townships/lake: only a Lake County path counts.
		if _, _, body := get(t, ts.URL+p); strings.Contains(body, `href="/il/lake`) || strings.Contains(body, ts.URL+"/il/lake") {
			t.Errorf("Lake on: %s links to a Lake page", p)
		}
	}
}

// TestLakeFrame: with Lake on, Lake's pages and its 404s have Lake's own
// header and footer (the brand leads to /lake; the disclaimer names Lake's
// offices) and none of Cook's; Cook's pages keep Cook's. With Lake off a
// /lake path is the site's own 404, with nothing about Lake.
func TestLakeFrame(t *testing.T) {
	const (
		lakeBrand  = `<a href="/il/lake" class=`
		lakeFooter = "We're not affiliated with Lake County, its Board of Review"
		cookFooter = "We're not affiliated with the Cook County Assessor"
	)
	on := lakeSite(t, true)
	lakeFrame := func(p string, code int, body string) {
		t.Helper()
		// The whole document, head included: link previews too must not say Cook.
		if !strings.Contains(body, lakeBrand) || !strings.Contains(body, lakeFooter) || strings.Contains(body, cookFooter) ||
			strings.Contains(body, "Cook County") {
			t.Errorf("Lake on: %s (%d) hasn't Lake's frame, or names Cook County", p, code)
		}
	}
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/il/lake", 200}, {"/il/lake/townships", 200}, {"/il/lake/townships/ela", 200}, {"/il/lake/check/0207401105", 200},
		{"/il/lake/check/0207401105/file", 200}, {"/il/lake/search?q=lake", 200},
		{"/il/lake/nope", 404}, {"/il/lake/check/0207409999", 404}, {"/il/lake/townships/nowhere", 404},
		// A home with no house type has no evidence report.
		{"/il/lake/check/1404104037/report.pdf", 404},
	} {
		code, _, body := get(t, on.URL+tc.path)
		if code != tc.want {
			t.Errorf("Lake on: %s answers %d, want %d", tc.path, code, tc.want)
		}
		lakeFrame(tc.path, code, body)
	}
	// A Lake township's signup posted without JavaScript.
	resp, err := http.PostForm(on.URL+"/notify", map[string][]string{"reason": {"lake-township-opens"}, "township": {"ela"}, "email": {"a@example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	lakeFrame("a Lake signup's result", resp.StatusCode, string(b))
	for _, p := range []string{"/", "/il/cook/townships/lake", "/nope", "/il/cook/check/13331030130000"} {
		if _, _, body := get(t, on.URL+p); strings.Contains(body, lakeFooter) || !strings.Contains(body, cookFooter) {
			t.Errorf("Lake on: Cook's %s hasn't Cook's frame", p)
		}
	}
	off := lakeSite(t, false)
	for _, p := range []string{"/il/lake", "/il/lake/nope"} {
		code, _, body := get(t, off.URL+p)
		if code != http.StatusNotFound || strings.Contains(body, "Lake County") || !strings.Contains(body, cookFooter) {
			t.Errorf("Lake off: %s answers %d, or shows Lake", p, code)
		}
	}
}

// TestComplianceLakePages scans the Lake pages, frame and all (the <body>),
// for every home in the Lake fixture, and every Lake evidence report.
func TestComplianceLakePages(t *testing.T) {
	ts := lakeSite(t, true)
	paths := []string{"/il/lake", "/il/lake/townships"}
	for _, tw := range county.LakeTownships {
		paths = append(paths, "/il/lake/townships/"+county.Slug(tw))
	}
	for _, pin := range lakePINs(t) {
		paths = append(paths, "/il/lake/check/"+pin, "/il/lake/check/"+pin+"/file")
	}
	mainRe := regexp.MustCompile(`(?s)<body[^>]*>(.*)</body>`)
	tags := regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]*>`)
	for _, p := range paths {
		code, _, body := get(t, ts.URL+p)
		if code != http.StatusOK {
			t.Errorf("%s: status %d", p, code)
			continue
		}
		m := mainRe.FindStringSubmatch(body)
		if m == nil {
			t.Fatalf("%s: no <body>", p)
		}
		text := html.UnescapeString(tags.ReplaceAllString(m[1], " "))
		for _, bad := range lakeViolations(text) {
			t.Errorf("%s: %s", p, bad)
		}
	}
	e := comps.NewFor(fixture.OpenLake(t), comps.Lake)
	for _, pin := range lakePINs(t) {
		r, err := e.Report(context.Background(), pin, 0)
		if err != nil {
			continue
		}
		txt, err := packet.TextCounty(r, generated, web.LakePacket(r))
		if err != nil {
			continue // no evidence report for this home
		}
		for _, bad := range lakeViolations(txt) {
			t.Errorf("%s: evidence report: %s", pin, bad)
		}
	}
}

// TestGoldenLakePacket compares the Lake evidence report's text with
// testdata/golden/lake/pdf for the Lake golden homes.
func TestGoldenLakePacket(t *testing.T) {
	e := comps.NewFor(fixture.OpenLake(t), comps.Lake)
	for _, c := range golden.LakeCases {
		t.Run(c.Name, func(t *testing.T) {
			r, err := e.Report(context.Background(), c.Args[0], 0)
			if err != nil {
				t.Fatal(err)
			}
			txt, err := packet.TextCounty(r, generated, web.LakePacket(r))
			if r.Unsupported != "" {
				// A home the engine can't compare (one comps.Lake holds) never
				// gets an evidence report.
				if !errors.Is(err, packet.ErrUnsupported) {
					t.Fatalf("an evidence report for a home we can't compare: err %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			header := "Lake evidence report text for PIN " + c.Args[0] + ", prepared " + generated.Format("2006-01-02") + "\n" + regenerate
			golden.CheckLines(t, "lake/pdf/"+c.Name+".txt", c.Name+" ("+c.Args[0]+")", header, strings.Split(txt, "\n"))
		})
	}
}
