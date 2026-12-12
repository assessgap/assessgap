package web

import (
	"net/http"
	"strings"
	"testing"
)

// TestCanonicalURLs: each page has one URL (#73). Trailing slashes and PINs
// written with dashes redirect to the plain form with the query kept, and
// nothing redirects off the site.
func TestCanonicalURLs(t *testing.T) {
	ts := newTestServer(t)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	tests := []struct {
		path     string
		status   int
		location string
	}{
		{"/", 200, ""},
		{"/il/cook/check/13331030130000/", 301, "/il/cook/check/13331030130000"},
		{"/il/cook/check/13331030130000/details/?from=%2Fil%2Fcook%2Fcheck%2F13331030130000", 301, "/il/cook/check/13331030130000/details?from=%2Fil%2Fcook%2Fcheck%2F13331030130000"},
		// A pre-move URL with a dashed PIN and a trailing slash: one hop.
		{"/check/13-33-103-013-0000/packet/?rec=no", 301, "/il/cook/check/13331030130000/packet?rec=no"},
		{"/townships/worth/", 301, "/il/cook/townships/worth"},
		{"/il/cook", 302, "/"},
		{"/il", 404, ""},
		{"/il/nowhere/check/13331030130000", 404, ""},
		{"/how-it-works/", 301, "/how-it-works"},
		{"/il/cook/guides//", 301, "/il/cook/guides"},
		{"/il/cook/check/13-33-103-013-0000", 301, "/il/cook/check/13331030130000"},
		{"/il/cook/check/13-33-103-013-0000/packet/?rec=no&wrong=sqft", 301, "/il/cook/check/13331030130000/packet?rec=no&wrong=sqft"},
		{"/il/cook/check/13-33-103", 404, ""}, // dashes, but not a PIN
	}
	for _, tt := range tests {
		resp, err := client.Get(ts.URL + tt.path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tt.status || resp.Header.Get("Location") != tt.location {
			t.Errorf("%s: %d %q, want %d %q", tt.path, resp.StatusCode, resp.Header.Get("Location"), tt.status, tt.location)
		}
	}
	// "//host/" would become "//host", a link to another site, and so would
	// a backslash or a tab, which browsers read as a slash or drop.
	for _, p := range []string{"//evil.example/", "///evil.example//", `/\evil.example/`, "/%5Cevil.example/",
		"/%5C%5Cevil.example/", "/%09/evil.example/", "/il/cook/check/13331030130000%23x/"} {
		resp, err := client.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		// ServeMux's own cleaning ("//x/" → "/x/") stays on the site.
		if loc := resp.Header.Get("Location"); loc != "" && (!strings.HasPrefix(loc, "/") || strings.HasPrefix(loc, "//") ||
			strings.ContainsAny(loc, "\\\t\r\n#")) {
			t.Errorf("%q redirects off the site: %d %q", p, resp.StatusCode, loc)
		}
	}
}
