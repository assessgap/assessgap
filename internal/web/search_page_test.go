package web

import (
	"io"
	"net/http"
	"net/url"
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
