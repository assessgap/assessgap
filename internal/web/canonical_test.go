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
		{"/check/13331030130000/", 301, "/check/13331030130000"},
		{"/check/13331030130000/details/?from=%2Fcheck%2F13331030130000", 301, "/check/13331030130000/details?from=%2Fcheck%2F13331030130000"},
		{"/how-it-works/", 301, "/how-it-works"},
		{"/guides//", 301, "/guides"},
		{"/check/13-33-103-013-0000", 301, "/check/13331030130000"},
		{"/check/13-33-103-013-0000/packet/?rec=no&wrong=sqft", 301, "/check/13331030130000/packet?rec=no&wrong=sqft"},
		{"/check/13-33-103", 404, ""}, // dashes, but not a PIN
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
		"/%5C%5Cevil.example/", "/%09/evil.example/", "/check/13331030130000%23x/"} {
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
