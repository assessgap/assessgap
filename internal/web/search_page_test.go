package web

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// TestSearchPage: /search is a page, not a second dropdown (#55). Typing
// fills its own list (no dropdown element, the box targets the list), short
// queries get a hint, and digits get a PIN's words.
func TestSearchPage(t *testing.T) {
	ts := newTestServer(t)
	page := func(q string, header map[string]string) string {
		t.Helper()
		req, err := http.NewRequest("GET", ts.URL+"/search?"+url.Values{"q": {q}}.Encode(), nil)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range header {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	several := page("232", nil)
	if strings.Contains(several, `id="search-results"`) || !strings.Contains(several, `hx-target="#page-results"`) ||
		!strings.Contains(several, `id="page-results"`) {
		t.Errorf("/search?q=232: want the box to fill the page's own list and no dropdown")
	}
	for q, want := range map[string]string{
		"21":             "Type at least 3 characters",
		"":               "Type at least 3 characters",
		"1617302099":     "We check Cook County homes, whose PINs have 14 digits. Type all 14 from your tax bill.",
		"---":            "No Cook County address starts with “---”. Start with the house number",
		"99999999999999": "No home in our data has the PIN “99999999999999”",
		"9999999":        "a PIN has 14 digits, and this has 7",
		// No house number: told to start with one; with one: the spelling (#179).
		"Nowhere Lane":   "No Cook County address starts with “Nowhere Lane”. Start with the house number",
		"9999 N Nowhere": "No Cook County address starts with “9999 N Nowhere”. Check the street",
	} {
		if got := page(q, nil); !strings.Contains(got, want) {
			t.Errorf("/search?q=%s: lacks %q", q, want)
		}
	}
	// The dropdown elsewhere stays shut for a short query.
	if got := page("21", map[string]string{"HX-Request": "true", "HX-Target": "search-results"}); strings.TrimSpace(got) != "" {
		t.Errorf("dropdown for a 2-character query: %q, want nothing", got)
	}
	if got := page("21", map[string]string{"HX-Request": "true", "HX-Target": "page-results"}); !strings.Contains(got, "Type at least 3 characters") {
		t.Errorf("/search's own list for a 2-character query: %q", got)
	}
}

// TestSearchBoxMarkup: each search box has one empty status line for
// site.js to fill, and no live region around its results, which would be
// read row by row after each keystroke (#194). Only /search with nothing
// searched yet focuses the box on load; the home page doesn't (#197).
func TestSearchBoxMarkup(t *testing.T) {
	ts := newTestServer(t)
	input := regexp.MustCompile(`<input[^>]* id="q"[^>]*>`)
	status := regexp.MustCompile(`<p role="status" class="sr-only" data-search-status></p>`)
	for _, tt := range []struct {
		path      string
		autofocus bool
	}{
		{"/", false},
		{"/il/cook/townships", false}, // the township search
		{"/search?q=", true},
		{"/search?q=2329", false}, // /search's own list, filled
	} {
		resp, err := http.Get(ts.URL + tt.path)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		body := string(b)
		box := input.FindString(body)
		if box == "" {
			t.Errorf("%s: no search box", tt.path)
			continue
		}
		if got := strings.Contains(box, "autofocus"); got != tt.autofocus {
			t.Errorf("%s: box autofocus = %v, want %v", tt.path, got, tt.autofocus)
		}
		if n := len(status.FindAllString(body, -1)); n != 1 {
			t.Errorf("%s: %d empty search status lines, want 1", tt.path, n)
		}
		if strings.Contains(body, "aria-live") {
			t.Errorf("%s: has a live region; the results must be outside one", tt.path)
		}
	}
	// site.js says the list's first paragraph: a miss must be one too.
	req, err := http.NewRequest("GET", ts.URL+"/search?q=9999+N+Nowhere", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-Target", "search-results")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`<p>No Cook County address starts with “9999 N Nowhere”`).Match(b) {
		t.Errorf("dropdown miss isn't a paragraph: %s", b)
	}
}
