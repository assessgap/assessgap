package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// TestAnswersOnlyInURL holds the guided check to its promise that the
// answers live only in the URL (#92): no /check/ page sets a cookie or loads
// a script that writes browser storage. htmx wrote the path and query
// (answers included) to sessionStorage as it loaded, so it isn't loaded
// there; the scripts that are must not touch cookies or storage at all.
func TestAnswersOnlyInURL(t *testing.T) {
	ts := newTestServer(t)
	script := regexp.MustCompile(`<script[^>]*\ssrc="([^"?]+)`)
	const q = "?rec=no&wrong=sqft&home=yes"
	var pages []string
	// Above (the full path), below, too few, and a condo; every screen, and
	// the no-report page.
	for _, pin := range []string{"24294030030000", "13331020180000", "13332280060000", "13331120411001"} {
		for _, s := range []string{"", "/checks", "/packet", "/file", "/after", "/details"} {
			pages = append(pages, "/il/cook/check/"+pin+s+q)
		}
	}
	// The no-report page, and 404s under /check (a typed URL keeps its query).
	pages = append(pages, "/il/cook/check/13331120411001/report.pdf"+q, "/il/cook/check/99999999999999"+q, "/il/cook/check"+q, "/il/cook/check/13331030130000/nope"+q)
	scripts := map[string]bool{}
	for _, p := range pages {
		_, h, body := get(t, ts.URL+p)
		if c := h.Get("Set-Cookie"); c != "" {
			t.Errorf("%s sets a cookie: %s", p, c)
		}
		if strings.Contains(string(body), "htmx") {
			t.Errorf("%s loads htmx, which stores the URL with the answers in sessionStorage", p)
		}
		for _, m := range script.FindAllStringSubmatch(string(body), -1) {
			scripts[m[1]] = true
		}
	}
	if !scripts["/static/flow.js"] {
		t.Errorf("no guided-check page loads flow.js (scripts: %v); this test reads the scripts the pages load", scripts)
	}
	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		t.Fatal(err)
	}
	for src := range scripts {
		b, err := fs.ReadFile(static, strings.TrimPrefix(src, "/static/"))
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		for _, bad := range []string{"sessionStorage", "localStorage", "document.cookie", "indexedDB"} {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s, loaded on a /check/ page, uses %s", src, bad)
			}
		}
	}
	// Other pages keep htmx for their forms (search, the township signup).
	if _, _, body := get(t, ts.URL+"/il/cook/townships/worth"); !strings.Contains(string(body), "/static/htmx.min.js") {
		t.Errorf("a township page no longer loads htmx")
	}
}
