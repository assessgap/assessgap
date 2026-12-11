package web

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name, in string
		n        int
		want     string
	}{
		{"short enough", "abc", 3, "abc"},
		{"ascii cut", "abcd", 3, "abc"},
		// "é" is 2 bytes (C3 A9); cutting at 2 would leave half of it.
		{"inside a 2-byte character", "aéb", 2, "a"},
		{"after a 2-byte character", "aéb", 3, "aé"},
		// "€" is 3 bytes; byte 3 is its last continuation byte.
		{"inside a 3-byte character", "a€", 3, "a"},
	}
	for _, tt := range tests {
		if got := truncate(tt.in, tt.n); got != tt.want {
			t.Errorf("%s: truncate(%q, %d) = %q, want %q", tt.name, tt.in, tt.n, got, tt.want)
		}
	}
}

func TestSearchHandler(t *testing.T) {
	ts := newTestServer(t)
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	tests := []struct {
		q        string
		find     string // the find= mode; "township" on the townships page
		htmx     bool
		status   int
		location string // redirect target, if any
		contains string
		lacks    string // must not appear in the body
	}{
		// A full-page search with one match redirects to the report.
		{"13-33-103-013-0000", "", false, http.StatusSeeOther, "/check/13331030130000", "", ""},
		// htmx gets the results fragment, never a redirect.
		{"13-33-103-013-0000", "", true, http.StatusOK, "", `href="/check/13331030130000"`, ""},
		// A home result also names its township and links to its page.
		{"13-33-103-013-0000", "", true, http.StatusOK, "", `href="/townships/jefferson"`, ""},
		// A full-page search with several matches lists them.
		{"2106 n laramie", "", false, http.StatusOK, "", "/check/13331120411002", ""},
		// On the townships page, a result opens the township, not the check (#51)...
		{"13-33-103-013-0000", "township", true, http.StatusOK, "", `href="/townships/jefferson"`, "/check/"},
		// ...and so does a plain submit, without JavaScript.
		{"13-33-103-013-0000", "township", false, http.StatusSeeOther, "/townships/jefferson", "", ""},
		{"2106 n laramie", "township", false, http.StatusOK, "", `href="/townships/jefferson"`, "/check/"},
		// The city or ZIP typed without a comma is dropped, so the one home
		// typed opens as with the comma (#179).
		{"2329 N Lockwood Ave Chicago", "", false, http.StatusSeeOther, "/check/13331030130000", "", ""},
		{"2329 N Lockwood Ave 60639", "", false, http.StatusSeeOther, "/check/13331030130000", "", ""},
		// A typo or another street type is only offered, never opened, even
		// as the one match: it may be someone else's home (#179).
		{"2329 N Lokwood", "", false, http.StatusOK, "", `href="/check/13331030130000"`, ""},
		{"2329 N Lockwood St", "", false, http.StatusOK, "", `href="/check/13331030130000"`, ""},
		{"2329 N Lokwood", "", true, http.StatusOK, "", `href="/check/13331030130000"`, ""},
		// "Illinois" here is a street, not the state: 1932 N Lockwood Ave is
		// the fixture's one home at 1932 N and must not open.
		{"1932 N Illinois", "", false, http.StatusOK, "", "", "/check/13331150140000"},
		{"1932 N Il", "", false, http.StatusOK, "", "", "/check/13331150140000"},
		// Without a house number nothing is guessed.
		{"Lockwood", "", false, http.StatusOK, "", "", "/check/13331030130000"},
	}
	for _, tt := range tests {
		v := url.Values{"q": {tt.q}}
		if tt.find != "" {
			v.Set("find", tt.find)
		}
		req, _ := http.NewRequest("GET", ts.URL+"/search?"+v.Encode(), nil)
		if tt.htmx {
			req.Header.Set("HX-Request", "true")
		}
		resp, err := noRedirect.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != tt.status {
			t.Errorf("%q: status %d, want %d", tt.q, resp.StatusCode, tt.status)
		}
		if loc := resp.Header.Get("Location"); loc != tt.location {
			t.Errorf("%q: Location %q, want %q", tt.q, loc, tt.location)
		}
		if !strings.Contains(string(body), tt.contains) {
			t.Errorf("%q %s: body lacks %q", tt.q, tt.find, tt.contains)
		}
		if tt.lacks != "" && strings.Contains(string(body), tt.lacks) {
			t.Errorf("%q %s: body has %q", tt.q, tt.find, tt.lacks)
		}
	}
}

// TestTownshipsSearchMode checks that the townships page's search carries
// find=township to /search, both in a plain submit and in htmx's request, and
// that the home page's doesn't (#51).
func TestTownshipsSearchMode(t *testing.T) {
	ts := newTestServer(t)
	for _, tt := range []struct {
		path string
		want bool
	}{{"/townships", true}, {"/", false}} {
		resp, err := http.Get(ts.URL + tt.path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		for _, s := range []string{`name="find" value="township"`, `hx-include="closest form"`} {
			if got := strings.Contains(string(body), s); got != tt.want {
				t.Errorf("%s: has %s = %v, want %v", tt.path, s, got, tt.want)
			}
		}
	}
}
