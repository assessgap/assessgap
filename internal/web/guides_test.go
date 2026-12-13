package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/web/views"
)

// TestGuides checks every guide page: it's served at its slug, its title and
// description are its own (two pages with one title compete in search), it
// has one h1 and breadcrumb data, and FAQPage data only when it lists questions.
func TestGuides(t *testing.T) {
	ts := newTestServer(t)
	title := regexp.MustCompile(`<title>([^<]*)</title>`)
	desc := regexp.MustCompile(`<meta name="description" content="([^"]*)"`)
	titles, descs := map[string]string{}, map[string]string{}
	pointers := 0
	if len(views.Guides) < 7 {
		t.Fatalf("%d guides, want the 7 topics", len(views.Guides))
	}
	for _, g := range append([]views.Guide{{Slug: ""}}, views.Guides...) {
		path := "/il/cook/guides"
		if g.Slug != "" {
			path += "/" + g.Slug
		}
		status, _, b := get(t, ts.URL+path)
		body := string(b)
		if status != 200 {
			t.Errorf("%s: status %d", path, status)
			continue
		}
		tt, dd := title.FindStringSubmatch(body), desc.FindStringSubmatch(body)
		if tt == nil || dd == nil || dd[1] == "" {
			t.Errorf("%s: no title or description", path)
			continue
		}
		if other, dup := titles[tt[1]]; dup {
			t.Errorf("%s and %s share the title %q", path, other, tt[1])
		}
		if other, dup := descs[dd[1]]; dup {
			t.Errorf("%s and %s share the description", path, other)
		}
		titles[tt[1]], descs[dd[1]] = path, path
		if n := strings.Count(body, "<h1"); n != 1 {
			t.Errorf("%s: %d h1 elements", path, n)
		}
		if !strings.Contains(body, `"@type":"BreadcrumbList"`) {
			t.Errorf("%s: no BreadcrumbList data", path)
		}
		if faq := strings.Contains(body, `"@type":"FAQPage"`); faq != (len(g.FAQ) > 0) {
			t.Errorf("%s: FAQPage data %v with %d questions", path, faq, len(g.FAQ))
		}
		if !strings.Contains(body, `id="check"`) {
			t.Errorf("%s: no Check your home search", path)
		}
		// An answer that points to a section links to one that is on the page.
		for _, q := range g.FAQ {
			if q.See == "" {
				continue
			}
			pointers++
			if !strings.Contains(body, `href="`+q.See+`"`) || !strings.Contains(body, `id="`+strings.TrimPrefix(q.See, "#")+`"`) {
				t.Errorf("%s: %q points to %s, which isn't a link to a section on the page", path, q.Q, q.See)
			}
		}
	}
	// The two guides whose answers repeated their sections now point to them
	// (#208): 4 on board-of-review-vs-assessor, 1 on after-you-file.
	if pointers != 5 {
		t.Errorf("%d answers point to a section, want 5", pointers)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for path, want := range map[string]int{"/il/cook/guides/no-such-guide": 404, "/il/cook/guides/": 301} {
		resp, err := client.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("%s: status %d, want %d", path, resp.StatusCode, want)
		}
	}
}

// TestSitemapGuides checks that the guides are in the sitemap under their
// canonical URLs.
func TestSitemapGuides(t *testing.T) {
	rec := httptest.NewRecorder()
	(&Server{}).handleSitemap(rec, httptest.NewRequest("GET", "https://assessgap.com/sitemap.xml", nil))
	for _, p := range []string{"/il/cook/guides", "/il/cook/guides/written-statement", "/il/cook/guides/appeal-forms", "/il/cook/guides/missing-exemption"} {
		if !strings.Contains(rec.Body.String(), "<loc>https://assessgap.com"+p+"</loc>") {
			t.Errorf("sitemap lacks %s", p)
		}
	}
}
