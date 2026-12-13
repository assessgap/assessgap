package web

import (
	"regexp"
	"strings"
	"testing"
)

// TestExternalLinksNewTab holds every page to the site's link rule (#64,
// views/external.templ): a link to another site opens in a new tab, so a
// homeowner in the guided check keeps their place, and says so to the eye
// (↗) and to a screen reader; a link within the site stays in the tab.
func TestExternalLinksNewTab(t *testing.T) {
	ts := newTestServer(t)
	link := regexp.MustCompile(`(?s)<a ([^>]*)>(.*?)</a>`)
	href := regexp.MustCompile(`href="([^"]*)"`)
	pages := []string{"/", "/il/cook/townships", "/il/cook/townships/worth", "/il/cook/townships/worth/39082", "/how-it-works", "/methodology", "/about", "/terms", "/privacy"}
	pages = append(pages, guidePaths()...)
	// Every screen of the guided check, for a home with the full path and
	// every answer that adds a link, a home off it, and a condo.
	for _, pin := range []string{"24294030030000", "13331020180000", "13331120411001"} {
		for _, s := range []string{"", "/checks", "/packet", "/file", "/after", "/details"} {
			pages = append(pages, "/il/cook/check/"+pin+s+"?rec=no&wrong=sqft&home=yes")
		}
	}
	externals := 0
	for _, p := range pages {
		status, _, body := get(t, ts.URL+p)
		if status != 200 {
			t.Fatalf("%s: status %d", p, status)
		}
		for _, m := range link.FindAllStringSubmatch(string(body), -1) {
			attrs, text := m[1], m[2]
			h := href.FindStringSubmatch(attrs)
			if h == nil {
				continue
			}
			newTab := strings.Contains(attrs, `target="_blank"`)
			switch {
			case strings.HasPrefix(h[1], "http://") || strings.HasPrefix(h[1], "https://"):
				externals++
				// One Assessor domain: the old one redirects, and two sites both
				// calling themselves the Assessor read as a look-alike (#89).
				if strings.Contains(h[1], "cookcountyassessor.com") {
					t.Errorf("%s: link to the Assessor's old domain %s; use www.cookcountyassessoril.gov", p, h[1])
				}
				if !newTab || !strings.Contains(attrs, `rel="noopener"`) || !strings.Contains(text, "(opens in a new tab)") || !strings.Contains(text, "↗") {
					t.Errorf("%s: link to %s doesn't open in a new tab with ↗ and \"(opens in a new tab)\": <a %s>", p, h[1], attrs)
				}
			case newTab:
				t.Errorf("%s: link within the site %s opens a new tab", p, h[1])
			}
		}
	}
	if externals < 20 {
		t.Errorf("found %d links to other sites; the pages should have more", externals)
	}
}
