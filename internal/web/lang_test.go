package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"slices"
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
	if err := site.EnableLake(fixture.OpenLake(t)); err != nil {
		t.Fatal(err)
	}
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
	for _, p := range []string{"/es", "/pl/il/cook/townships", "/es/il/cook/check/13331030130000"} {
		if code, _, _ := noFollow(t, ts.URL+p); code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", p, code)
		}
	}
	// Cook's frame, Lake's frame and a 404: no strip, no footer list.
	for _, p := range []string{"/", "/il/cook/townships", "/il/lake", "/no-such-page"} {
		_, _, page := noFollow(t, ts.URL+p)
		for _, s := range []string{"hreflang", `lang="es"`, "/es/", "Español", "footer-lang", `aria-current="true"`} {
			if strings.Contains(page, s) {
				t.Errorf("%s has %q with every language off", p, s)
			}
		}
	}
	_, _, sm := noFollow(t, ts.URL+"/sitemap.xml")
	if strings.Contains(sm, "/es/") || strings.Contains(sm, "/pl/") || strings.Contains(sm, "xhtml") {
		t.Error("sitemap lists a translated page or alternates with every language off")
	}
}

// TestLangsOffEmailLinks: an email sent while Spanish was on links to
// /es/confirm and /es/unsubscribe (one-click POST included); with Spanish
// off those answer as the English routes do, and nothing else under /es is
// served.
func TestLangsOffEmailLinks(t *testing.T) {
	ts := newLangSite(t)
	for _, route := range []string{"/unsubscribe", "/confirm"} {
		wantCode, _, want := noFollow(t, ts.URL+route+"?t=not-a-token")
		if wantCode != http.StatusBadRequest {
			t.Fatalf("GET %s: %d, want 400", route, wantCode)
		}
		for _, lang := range []string{"/es", "/pl"} {
			if code, _, body := noFollow(t, ts.URL+lang+route+"?t=not-a-token"); code != wantCode || body != want {
				t.Errorf("GET %s%s: %d, want the English route's %d page\n%s", lang, route, code, wantCode, body)
			}
			code, body := post(t, ts.URL+lang+route+"?t=not-a-token", "application/x-www-form-urlencoded", strings.NewReader("List-Unsubscribe=One-Click"), nil)
			if code != wantCode || body != want {
				t.Errorf("POST %s%s: %d, want the English route's %d page\n%s", lang, route, code, wantCode, body)
			}
		}
	}
	for _, p := range []string{"/es/il/cook/townships", "/es/confirm/x", "/es/es/unsubscribe"} {
		if code, _, _ := noFollow(t, ts.URL+p); code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", p, code)
		}
	}
}

// TestLangsOn: a language's pages live under its prefix, its redirects keep
// it, and each indexed page names its alternates and its own canonical.
func TestLangsOn(t *testing.T) {
	ts := newLangSite(t, i18n.Es)
	o := ts.URL
	for _, c := range []struct{ path, loc string }{
		{"/es/", "/es"},
		{"/es/il/cook/townships/", "/es/il/cook/townships"},
		{"/es/il/cook/check/13-33-103-013-0000/file", "/es/il/cook/check/13331030130000/file"},
		{"/es/search?q=13331030130000", "/es/il/cook/check/13331030130000"},
	} {
		code, loc, _ := noFollow(t, o+c.path)
		if code/100 != 3 || loc != c.loc {
			t.Errorf("%s: %d to %q, want a redirect to %q", c.path, code, loc, c.loc)
		}
	}
	if code, _, _ := noFollow(t, o+"/pl/il/cook/townships"); code != http.StatusNotFound {
		t.Errorf("/pl/il/cook/townships with only Spanish on: %d, want 404", code)
	}
	code, _, page := noFollow(t, o+"/es/il/cook/townships")
	if code != 200 {
		t.Fatalf("/es/townships: %d", code)
	}
	for _, want := range []string{
		`<html lang="es"`,
		`<link rel="canonical" href="` + o + `/es/il/cook/townships">`,
		`<link rel="alternate" hreflang="en" href="` + o + `/il/cook/townships">`,
		`<link rel="alternate" hreflang="es" href="` + o + `/es/il/cook/townships">`,
		`<link rel="alternate" hreflang="x-default" href="` + o + `/il/cook/townships">`,
		`href="/il/cook/townships" hreflang="en" lang="en"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("/es/il/cook/townships lacks %s", want)
		}
	}
	_, _, en := noFollow(t, o+"/il/cook/townships")
	for _, want := range []string{`<html lang="en"`, `<link rel="canonical" href="` + o + `/il/cook/townships">`, `href="/es/il/cook/townships" hreflang="es" lang="es"`} {
		if !strings.Contains(en, want) {
			t.Errorf("/il/cook/townships lacks %s", want)
		}
	}
	// A report keeps its answers in the other language's link, and isn't
	// indexed, so it has no alternates.
	_, _, rep := noFollow(t, o+"/il/cook/check/13331030130000/file?rec=yes")
	if !strings.Contains(rep, `href="/es/il/cook/check/13331030130000/file?rec=yes"`) || strings.Contains(rep, "hreflang=\"x-default\"") {
		t.Error("a report page's Spanish link lost its answers, or the page lists alternates")
	}
	_, _, sm := noFollow(t, o+"/sitemap.xml")
	if !strings.Contains(sm, "<loc>"+o+"/es/il/cook/townships</loc>") || !strings.Contains(sm, "<loc>"+o+"/es</loc>") {
		t.Error("sitemap lacks the Spanish pages")
	}
	// Each URL lists every version, itself included, and x-default.
	alts := `<xhtml:link rel="alternate" hreflang="en" href="` + o + `/il/cook/townships"/><xhtml:link rel="alternate" hreflang="es" href="` + o + `/es/il/cook/townships"/><xhtml:link rel="alternate" hreflang="x-default" href="` + o + `/il/cook/townships"/>`
	for _, loc := range []string{"/il/cook/townships", "/es/il/cook/townships"} {
		if !strings.Contains(sm, "<url><loc>"+o+loc+"</loc><lastmod>") || !strings.Contains(sm, "</lastmod>"+alts+"</url>") {
			t.Errorf("sitemap: %s lacks its alternates", loc)
		}
	}
	if !strings.Contains(sm, `xmlns:xhtml="http://www.w3.org/1999/xhtml"`) {
		t.Error("sitemap: no xhtml namespace for its alternates")
	}
}

// TestLangStrip: every page, Cook's and Lake's, in every language, starts
// with one language landmark above the header that names every language in
// the same order, the page's own as plain text marked current and the
// others as links to the same page; the footer repeats them as a plain list,
// not a second landmark, and the phone menu doesn't repeat them at all.
func TestLangStrip(t *testing.T) {
	ts := newLangSite(t, i18n.Es, i18n.Pl)
	items := regexp.MustCompile(`<span aria-current="true"[^>]*>([^<]+)</span>|<a href="([^"]+)" hreflang="([a-z]+)" lang="([a-z]+)" rel="alternate"[^>]*>([^<]+)</a>`)
	for _, c := range []struct {
		path, cur string
		want      []string // each language's item: "*Name" for the current one, else its link
	}{
		{"/il/cook/townships?x=1", "English", []string{"*English", "/es/il/cook/townships?x=1 es Español", "/pl/il/cook/townships?x=1 pl Polski"}},
		{"/es/il/cook/townships", "Español", []string{"/il/cook/townships en English", "*Español", "/pl/il/cook/townships pl Polski"}},
		{"/pl/il/lake", "Polski", []string{"/il/lake en English", "/es/il/lake es Español", "*Polski"}},
	} {
		_, _, page := noFollow(t, ts.URL+c.path)
		strip, rest, ok := strings.Cut(page, "<header")
		if !ok {
			t.Fatalf("%s: no <header>", c.path)
		}
		_, strip, _ = strings.Cut(strip, "<body")
		bar, _, _ := strings.Cut(rest, "<main")
		_, footer, _ := strings.Cut(page, "<footer")
		label := map[string]string{"English": "Language", "Español": "Idioma", "Polski": "Język"}[c.cur]
		if n := strings.Count(page, `<nav aria-label="`+label+`"`); n != 1 || !strings.Contains(strip, `<nav aria-label="`+label+`"`) {
			t.Errorf("%s: %d language landmarks named %q, want one, above the header", c.path, n, label)
		}
		if strings.Contains(bar, "hreflang") {
			t.Errorf("%s: the header bar or its phone menu repeats the language links", c.path)
		}
		for _, part := range []struct{ name, html string }{{"strip", strip}, {"footer", footer}} {
			var got []string
			for _, m := range items.FindAllStringSubmatch(part.html, -1) {
				if m[1] != "" {
					got = append(got, "*"+m[1])
					continue
				}
				if m[3] != m[4] {
					t.Errorf("%s %s: %s link has hreflang %s but lang %s", c.path, part.name, m[5], m[3], m[4])
				}
				got = append(got, m[2]+" "+m[3]+" "+m[5])
			}
			if strings.Join(got, " | ") != strings.Join(c.want, " | ") {
				t.Errorf("%s %s:\n got %q\nwant %q", c.path, part.name, got, c.want)
			}
		}
		if strings.Contains(footer, `<nav aria-label="`) || !strings.Contains(footer, `<h2 id="footer-lang" class="font-semibold text-white">`+label+`</h2>`) {
			t.Errorf("%s: the footer's languages aren't a plain list under %q", c.path, label)
		}
	}
	// Lake's county label shows beside the logo on a phone too: the strip,
	// not the bar, holds the languages now.
	_, _, lake := noFollow(t, ts.URL+"/il/lake")
	if !strings.Contains(lake, `<span class="text-sm leading-4 font-medium text-slate-600">Lake County</span>`) {
		t.Error("/il/lake: the county label is hidden on a phone")
	}
}

// TestLangDeadEnds: a page with no version in another language (a 404, a
// signup posted without JavaScript, a PDF's URL with no PDF) still gets
// language links, each to a page that is there in that language: the home
// page, or the page the reader came from.
func TestLangDeadEnds(t *testing.T) {
	ts := newLangSite(t, i18n.Es, i18n.Pl)
	links := regexp.MustCompile(`<a href="([^"]+)" hreflang="[a-z]+" lang="[a-z]+" rel="alternate"`)
	post := func(path, form string) string {
		resp, err := http.Post(ts.URL+path, "application/x-www-form-urlencoded", strings.NewReader(form))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return string(b)
	}
	get := func(path string) string { _, _, b := noFollow(t, ts.URL+path); return b }
	for _, c := range []struct {
		name, page string
		want       []string // the strip's links, then the footer's
	}{
		{"/es/no-such-page", get("/es/no-such-page"), []string{"/", "/pl"}},
		{"/pl/il/cook/check/13331030130000/nope", get("/pl/il/cook/check/13331030130000/nope"), []string{"/", "/es"}},
		{"/es/il/lake/nope", get("/es/il/lake/nope"), []string{"/il/lake", "/pl/il/lake"}},
		{"/es/il/cook/townships/nope.ics", get("/es/il/cook/townships/nope.ics"), []string{"/", "/pl"}},
		{"/pl/il/cook/check/13331120411001/report.pdf", get("/pl/il/cook/check/13331120411001/report.pdf"), []string{"/il/cook/check/13331120411001", "/es/il/cook/check/13331120411001"}},
		{"POST /es/notify (township)", post("/es/notify", "township=jefferson&email=not-an-address"), []string{"/il/cook/townships/jefferson", "/pl/il/cook/townships/jefferson"}},
		{"POST /pl/notify (home)", post("/pl/notify", "pin=13331030130000&reason=township-opens&email=not-an-address"), []string{"/il/cook/check/13331030130000/file", "/es/il/cook/check/13331030130000/file"}},
		{"POST /es/notify (Lake)", post("/es/notify", "township=antioch&reason=lake-township-opens&email=not-an-address"), []string{"/il/lake/townships/antioch", "/pl/il/lake/townships/antioch"}},
		{"POST /notify (no fields)", post("/notify", "email=not-an-address"), []string{"/es", "/pl"}},
		{"POST /es/notify (the golden unknown PIN)", post("/es/notify", "pin=99999999999999&email=not-an-address"), []string{"/", "/pl"}},
		// 404s that point somewhere switch to where they point.
		{"/es/il/cook/check/0207401105", get("/es/il/cook/check/0207401105"), []string{"/il/lake/check/0207401105", "/pl/il/lake/check/0207401105"}},
		{"/pl/il/lake/check/13331030130000", get("/pl/il/lake/check/13331030130000"), []string{"/il/cook/check/13331030130000", "/es/il/cook/check/13331030130000"}},
		{"/es/il/cook/townships/nope", get("/es/il/cook/townships/nope"), []string{"/il/cook/townships", "/pl/il/cook/townships"}},
	} {
		var got []string
		for _, m := range links.FindAllStringSubmatch(c.page, -1) {
			got = append(got, m[1])
		}
		want := append(slices.Clone(c.want), c.want...)
		if !slices.Equal(got, want) {
			t.Errorf("%s: language links %q, want %q", c.name, got, want)
		}
		for _, u := range c.want {
			if code, _, _ := noFollow(t, ts.URL+u); code != http.StatusOK {
				t.Errorf("%s: its language link %s answers %d", c.name, u, code)
			}
		}
	}
}

// TestFlowJSWords: what flow.js writes after a click ("Copied",
// "Downloaded") and the breadcrumb it takes out of the details panel reach
// it in the page's language on a translated page, by attributes flow.js
// reads; an English page has none of them (flow.js has the English words).
func TestFlowJSWords(t *testing.T) {
	ts := newLangSite(t, i18n.Es, i18n.Pl)
	js, err := staticFS.ReadFile("static/flow.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, read := range []string{"dataset.copied", "dataset.done", "dataset.again", "nav[data-breadcrumb]"} {
		if !strings.Contains(string(js), read) {
			t.Errorf("flow.js doesn't read %s", read)
		}
	}
	pin := "13331030130000"
	for _, c := range []struct {
		path string
		want []string
	}{
		{"/es/il/cook/check/" + pin + "/file", []string{`data-copied="Copiado"`}},
		{"/pl/il/cook/check/" + pin + "/file", []string{`data-copied="Skopiowano"`}},
		{"/es/il/cook/check/" + pin + "/packet", []string{`data-again="Descargar de nuevo"`, `data-done="Descargado"`}},
		{"/pl/il/cook/check/" + pin + "/packet", []string{`data-again="Pobierz ponownie"`, `data-done="Pobrano"`}},
		{"/es/il/cook/check/" + pin + "/details", []string{` data-breadcrumb `}},
		{"/pl/il/cook/check/" + pin + "/details", []string{` data-breadcrumb `}},
	} {
		_, _, page := noFollow(t, ts.URL+c.path)
		for _, w := range c.want {
			if !strings.Contains(page, w) {
				t.Errorf("%s lacks %s", c.path, w)
			}
		}
		code, _, en := noFollow(t, ts.URL+strings.TrimPrefix(strings.TrimPrefix(c.path, "/es"), "/pl"))
		if code != http.StatusOK || !strings.Contains(en, "data-copy") && !strings.Contains(en, "data-download") && !strings.Contains(en, `aria-label="Breadcrumb"`) {
			t.Errorf("the English %s: %d, or none of what the check is about", c.path, code)
		}
		for _, a := range []string{"data-copied", "data-done", "data-again", "data-breadcrumb"} {
			if strings.Contains(en, a) {
				t.Errorf("the English %s has %s", c.path, a)
			}
		}
	}
}

// TestEnglishLinks: on a translated page the evidence report's link and
// every link to another site say, in the page's language and in hreflang,
// that what they open is in English; an English page says nothing of it.
func TestEnglishLinks(t *testing.T) {
	ts := newLangSite(t, i18n.Es, i18n.Pl)
	external := regexp.MustCompile(`<a [^>]*href="https://[^"]*"[^>]*>`)
	for _, c := range []struct{ path, pdf, words string }{
		{"/es/il/cook/check/13331030130000/packet", "Descargar el informe (PDF, en inglés)", "(en inglés)"},
		{"/pl/il/lake/check/0207401105/file", "Pobierz raport (PDF w języku angielskim)", "(w języku angielskim)"},
	} {
		_, _, page := noFollow(t, ts.URL+c.path)
		if !strings.Contains(page, c.pdf) || !regexp.MustCompile(`<a href="[^"]*/report\.pdf[^"]*" [^>]*hreflang="en" [^>]*type="application/pdf"`).MatchString(page) {
			t.Errorf("%s: the PDF link doesn't say it is English", c.path)
		}
		links := external.FindAllString(page, -1)
		if len(links) == 0 {
			t.Fatalf("%s: no external link to check", c.path)
		}
		for _, a := range links {
			if !strings.Contains(a, `hreflang="en"`) {
				t.Errorf("%s: %s has no hreflang", c.path, a)
			}
		}
		if n := strings.Count(page, c.words); n < len(links) {
			t.Errorf("%s: %d external links but %q only %d times", c.path, len(links), c.words, n)
		}
	}
	// Every kind of page with links out: guides (their own link helpers),
	// methodology, About, a township, the details page, Lake's township.
	for _, p := range []string{"/es/il/cook/guides/appeal-forms", "/pl/il/cook/guides/evidence", "/es/methodology", "/pl/about",
		"/es/il/cook/townships/jefferson", "/pl/il/cook/check/13331030130000/details", "/es/il/cook/check/13331030130000/file", "/pl/il/lake/townships/antioch", "/es/il/cook/deadlines"} {
		_, _, page := noFollow(t, ts.URL+p)
		for _, a := range external.FindAllString(page, -1) {
			if !strings.Contains(a, `hreflang="en"`) {
				t.Errorf("%s: %s has no hreflang", p, a)
			}
		}
	}
	_, _, en := noFollow(t, ts.URL+"/il/cook/check/13331030130000/packet")
	if strings.Contains(en, "(in English)") || strings.Contains(en, `type="application/pdf"`) || regexp.MustCompile(`href="https://[^"]*"[^>]*hreflang`).MatchString(en) {
		t.Error("the English page marks its links as English")
	}
}

// TestHomeLineAndNote: each home page says, in each other language, that
// the page is in it too; a translated page's footer says how it was
// translated and links to the same page in English; English pages have no
// such note.
func TestHomeLineAndNote(t *testing.T) {
	ts := newLangSite(t, i18n.Es, i18n.Pl)
	line := regexp.MustCompile(`<a href="([^"]+)" hreflang="([a-z]+)" lang="([a-z]+)" class="[^"]*">([^<]+)</a>`)
	for _, c := range []struct {
		path string
		want []string
	}{
		{"/", []string{"/es es Esta página también está en español", "/pl pl Ta strona jest dostępna także po polsku"}},
		{"/es", []string{"/ en This page is also in English", "/pl pl Ta strona jest dostępna także po polsku"}},
		{"/pl", []string{"/ en This page is also in English", "/es es Esta página también está en español"}},
	} {
		_, _, page := noFollow(t, ts.URL+c.path)
		main, _, _ := strings.Cut(page, "</main>")
		var got []string
		for _, m := range line.FindAllStringSubmatch(main, -1) {
			if m[2] == m[3] {
				got = append(got, m[1]+" "+m[2]+" "+m[4])
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: the home line's links %q, want %q", c.path, got, c.want)
		}
	}
	for _, c := range []struct{ path, en string }{
		{"/es/il/cook/check/13331030130000/file?rec=no", "/il/cook/check/13331030130000/file?rec=no"},
		{"/pl/il/lake/townships/antioch", "/il/lake/townships/antioch"},
		{"/es/no-such-page", "/"},
	} {
		_, _, page := noFollow(t, ts.URL+c.path)
		_, note, _ := strings.Cut(page, `<p class="mt-4 max-w-measure text-sm text-stone-400">`)
		note, _, _ = strings.Cut(note, "</p>")
		if !strings.Contains(note, `<a href="`+c.en+`" hreflang="en" class=`) || !strings.Contains(note, "IA") && !strings.Contains(note, "AI") {
			t.Errorf("%s: no translation note linking to %s: %q", c.path, c.en, note)
		}
	}
	for _, p := range []string{"/", "/il/cook/townships", "/il/lake"} {
		_, _, page := noFollow(t, ts.URL+p)
		if strings.Contains(page, "translated from English") {
			t.Errorf("%s: the English page has the translation note", p)
		}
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
		"/es/il/cook/check/13331030130000/packet": "/es/il/cook/check/{pin}/packet",
		"/pl/il/lake/check/0207401105":            "/pl/il/lake/check/{pin}",
		"/es/il/cook/townships/lake":              "/es/il/cook/townships/lake",
		"/es/es/il/cook/check/13331030130000":     "/es/es/il/cook/check/{pin}",
		"/en/check/13331030130000":                "/en/check/13331030130000", // not a prefix: a 404 anyway, nothing masked wrongly
		"/es/static/app.css":                      "/es/static/app.css",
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
	if unlogged("/es/il/cook/townships") {
		t.Error("/es/il/cook/townships isn't logged")
	}
}
