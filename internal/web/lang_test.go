package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/store"
)

// newLangSite serves the fixture with the given languages on (not dev, so
// pages are indexed as in production).
func newLangSite(t *testing.T, langs ...i18n.Lang) *httptest.Server {
	t.Helper()
	app, err := store.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	site, err := New(fixture.Open(t), app, false, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	site.EnableLangs(langs)
	<-site.Ready()
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)
	return ts
}

// noFollow fetches url without following a redirect.
func noFollow(t *testing.T, url string) (int, string, string) {
	t.Helper()
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Location"), string(b)
}

// TestLangsOff: with no language enabled, the prefixes are unknown paths
// and nothing on a page mentions another language.
func TestLangsOff(t *testing.T) {
	ts := newLangSite(t)
	for _, p := range []string{"/es", "/pl/townships", "/es/check/13331030130000"} {
		if code, _, _ := noFollow(t, ts.URL+p); code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", p, code)
		}
	}
	_, _, home := noFollow(t, ts.URL+"/")
	for _, s := range []string{"hreflang", `lang="es"`, "/es/", "Español"} {
		if strings.Contains(home, s) {
			t.Errorf("home page has %q with every language off", s)
		}
	}
	_, _, sm := noFollow(t, ts.URL+"/sitemap.xml")
	if strings.Contains(sm, "/es/") || strings.Contains(sm, "/pl/") {
		t.Error("sitemap lists a translated page with every language off")
	}
}

// TestLangsOn: a language's pages live under its prefix, its redirects keep
// it, and each indexed page names its alternates and its own canonical.
func TestLangsOn(t *testing.T) {
	ts := newLangSite(t, i18n.Es)
	o := ts.URL
	for _, c := range []struct{ path, loc string }{
		{"/es/", "/es"},
		{"/es/townships/", "/es/townships"},
		{"/es/check/13-33-103-013-0000/file", "/es/check/13331030130000/file"},
		{"/es/search?q=13331030130000", "/es/check/13331030130000"},
	} {
		code, loc, _ := noFollow(t, o+c.path)
		if code/100 != 3 || loc != c.loc {
			t.Errorf("%s: %d to %q, want a redirect to %q", c.path, code, loc, c.loc)
		}
	}
	if code, _, _ := noFollow(t, o+"/pl/townships"); code != http.StatusNotFound {
		t.Errorf("/pl/townships with only Spanish on: %d, want 404", code)
	}
	code, _, page := noFollow(t, o+"/es/townships")
	if code != 200 {
		t.Fatalf("/es/townships: %d", code)
	}
	for _, want := range []string{
		`<html lang="es"`,
		`<link rel="canonical" href="` + o + `/es/townships">`,
		`<link rel="alternate" hreflang="en" href="` + o + `/townships">`,
		`<link rel="alternate" hreflang="es" href="` + o + `/es/townships">`,
		`<link rel="alternate" hreflang="x-default" href="` + o + `/townships">`,
		`href="/townships" hreflang="en" lang="en"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("/es/townships lacks %s", want)
		}
	}
	_, _, en := noFollow(t, o+"/townships")
	for _, want := range []string{`<html lang="en"`, `<link rel="canonical" href="` + o + `/townships">`, `href="/es/townships" hreflang="es" lang="es"`} {
		if !strings.Contains(en, want) {
			t.Errorf("/townships lacks %s", want)
		}
	}
	// A phone sees the other language in the header bar itself, not only
	// behind the English "Menu": its code, named in full.
	head, _, _ := strings.Cut(en, "<main")
	bar, menu, _ := strings.Cut(head, "<details")
	if !strings.Contains(bar, `hreflang="es" lang="es" aria-label="Español"`) || !strings.Contains(bar, `<span class="sm:hidden">ES</span>`) {
		t.Error("/townships: no Spanish link in the header bar for phones")
	}
	if strings.Contains(menu, "hreflang") {
		t.Error("/townships: the phone menu repeats the language links")
	}
	// A report keeps its answers in the other language's link, and isn't
	// indexed, so it has no alternates.
	_, _, rep := noFollow(t, o+"/check/13331030130000/file?rec=yes")
	if !strings.Contains(rep, `href="/es/check/13331030130000/file?rec=yes"`) || strings.Contains(rep, "hreflang=\"x-default\"") {
		t.Error("a report page's Spanish link lost its answers, or the page lists alternates")
	}
	_, _, sm := noFollow(t, o+"/sitemap.xml")
	if !strings.Contains(sm, "<loc>"+o+"/es/townships</loc>") || !strings.Contains(sm, "<loc>"+o+"/es</loc>") {
		t.Error("sitemap lacks the Spanish pages")
	}
}

// TestEnglishFormats: i18n's English formats are format's, so an English
// page that switches to them doesn't change.
func TestEnglishFormats(t *testing.T) {
	d := time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC)
	for _, v := range []float64{0, 0.4, 999.5, 1234, 12345.67, 1234567, -1234} {
		if a, b := i18n.Money(i18n.En, v), format.Money(v); a != b {
			t.Errorf("Money(%v): i18n %q, format %q", v, a, b)
		}
		if a, b := i18n.Num(i18n.En, v), format.Num(v); a != b {
			t.Errorf("Num(%v): i18n %q, format %q", v, a, b)
		}
		if a, b := i18n.PerSF(i18n.En, v/100), format.PerSF(v/100); a != b {
			t.Errorf("PerSF(%v): i18n %q, format %q", v/100, a, b)
		}
		if a, b := i18n.Pct(i18n.En, v/10000), format.Pct(v/10000); a != b {
			t.Errorf("Pct(%v): i18n %q, format %q", v/10000, a, b)
		}
	}
	if a, b := i18n.LongDate(i18n.En, d), format.LongDate(d); a != b {
		t.Errorf("LongDate: i18n %q, format %q", a, b)
	}
	if a, b := i18n.MonthYear(i18n.En, d), format.Month("2026-03"); a != b {
		t.Errorf("MonthYear: i18n %q, format %q", a, b)
	}
}

// TestMaskPINLang: a language prefix doesn't let a PIN into the log.
func TestMaskPINLang(t *testing.T) {
	for in, want := range map[string]string{
		"/es/check/13331030130000/packet": "/es/check/{pin}/packet",
		"/pl/lake/check/0207401105":       "/pl/lake/check/{pin}",
		"/es/townships/lake":              "/es/townships/lake",
		"/es/es/check/13331030130000":     "/es/es/check/{pin}",
		"/en/check/13331030130000":        "/en/check/13331030130000", // not a prefix: a 404 anyway, nothing masked wrongly
		"/es/static/app.css":              "/es/static/app.css",
	} {
		if got := maskPIN(in); got != want {
			t.Errorf("maskPIN(%s) = %s, want %s", in, got, want)
		}
	}
	for _, p := range []string{"/es/notify", "/pl/confirm", "/es/unsubscribe", "/notify"} {
		if !unlogged(p) {
			t.Errorf("%s is logged", p)
		}
	}
	if unlogged("/es/townships") {
		t.Error("/es/townships isn't logged")
	}
}
