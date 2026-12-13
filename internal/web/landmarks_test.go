package web

import (
	"regexp"
	"strings"
	"testing"
)

// TestLandmarks checks the markup screen readers navigate by (#79) on every
// kind of page: each <section> is named (aria-labelledby pointing at an
// element on the page, or aria-label), no <summary> holds a heading, and
// every <nav> holds a link.
func TestLandmarks(t *testing.T) {
	ts := newTestServer(t)
	pages := []string{"/", "/il/cook/townships", "/il/cook/townships/hyde-park", "/il/cook/townships/jefferson", "/il/cook/townships/jefferson/71280",
		"/how-it-works", "/methodology", "/il/cook/guides",
		"/il/cook/guides/written-statement", "/il/cook/guides/appeal-on-your-own", "/il/cook/data", "/il/cook/deadlines", "/about", "/no-such-page"}
	for _, pin := range []string{"13331030130000", "13331020180000", "13331120411001", "24294030030000"} {
		for _, s := range []string{"", "/checks", "/packet", "/file", "/after", "/details"} {
			pages = append(pages, "/il/cook/check/"+pin+s)
		}
	}
	section := regexp.MustCompile(`<section\b[^>]*>`)
	labelledby := regexp.MustCompile(`aria-labelledby="([^"]+)"`)
	summary := regexp.MustCompile(`(?s)<summary\b.*?</summary>`)
	nav := regexp.MustCompile(`(?s)<nav\b.*?</nav>`)
	for _, p := range pages {
		_, _, b := get(t, ts.URL+p)
		body := string(b)
		for _, tag := range section.FindAllString(body, -1) {
			if m := labelledby.FindStringSubmatch(tag); m != nil {
				if !strings.Contains(body, `id="`+m[1]+`"`) {
					t.Errorf("%s: %s points at no element", p, tag)
				}
			} else if !strings.Contains(tag, "aria-label=") {
				t.Errorf("%s: unnamed %s", p, tag)
			}
		}
		for _, s := range summary.FindAllString(body, -1) {
			if regexp.MustCompile(`<h[1-6]\b`).MatchString(s) {
				t.Errorf("%s: a heading inside <summary>: %.120s", p, s)
			}
		}
		seen := map[string]bool{}
		for _, m := range regexp.MustCompile(`\sid="([^"]+)"`).FindAllStringSubmatch(body, -1) {
			if seen[m[1]] {
				t.Errorf("%s: id %q twice", p, m[1])
			}
			seen[m[1]] = true
		}
		for _, n := range nav.FindAllString(body, -1) {
			if !strings.Contains(n, "<a ") {
				t.Errorf("%s: a <nav> with no links: %.120s", p, n)
			}
		}
	}
}
