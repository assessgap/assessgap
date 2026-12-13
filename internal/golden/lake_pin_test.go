package golden_test

import (
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// noRedirect returns the first response, so a redirect shows as its status.
var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// fetch GETs u without following redirects; htmx, if set, is the element
// htmx fills ("search-results", the dropdown, or "page-results", /search's list).
func fetch(t *testing.T, u, htmx string) (int, string, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		t.Fatal(err)
	}
	if htmx != "" {
		req.Header.Set("HX-Request", "true")
		req.Header.Set("HX-Target", htmx)
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var b strings.Builder
	if _, err := io.Copy(&b, resp.Body); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header.Get("Location"), html.UnescapeString(b.String())
}

// TestShortPINNeverCook: a 10-digit PIN typed into Cook's search, or put in
// a /check/ path, is never read as a Cook parcel ("…0000"), so a Lake owner
// can't land on a stranger's Cook home. 1333103013 is the start of a Cook
// fixture home (13331030130000), the case that used to redirect to it;
// 0207401105 is a Lake fixture home.
//
// Lake off: "not a Cook County PIN", nothing about Lake. Lake on: a Lake
// home's PIN gets "That looks like a Lake County PIN" and a link to its Lake
// check (from the townships search, its township's page); any other 10
// digits get the Cook message. A 14-digit PIN still goes to its Cook home.
func TestShortPINNeverCook(t *testing.T) {
	const cookHome = "/il/cook/check/13331030130000"
	for _, on := range []bool{false, true} {
		ts := lakeSite(t, on)
		search := func(q string, extra url.Values) string {
			v := url.Values{"q": {q}}
			for k, vs := range extra {
				v[k] = vs
			}
			return ts.URL + "/search?" + v.Encode()
		}
		for _, q := range []string{"1333103013", "13-33-103-013", "13 33 103 013", "0207401105", "02-07-401-105"} {
			for _, htmx := range []string{"", "search-results", "page-results"} {
				code, loc, body := fetch(t, search(q, nil), htmx)
				if code != http.StatusOK || loc != "" || strings.Contains(body, cookHome) || strings.Contains(body, "/il/cook/check/02074011050000") {
					t.Errorf("Lake %v, htmx %q: /search?q=%s answers %d %q, or links a Cook home", on, htmx, q, code, loc)
				}
				lake := on && strings.HasPrefix(q, "02")
				if got := strings.Contains(body, "That looks like a Lake County PIN") && strings.Contains(body, `href="/il/lake/check/0207401105"`); got != lake {
					t.Errorf("Lake %v, htmx %q: /search?q=%s offers the Lake check: %v, want %v", on, htmx, q, got, lake)
				}
				if !lake && (!strings.Contains(body, "That isn't a full Cook County PIN.") || strings.Contains(body, "/il/lake")) {
					t.Errorf("Lake %v, htmx %q: /search?q=%s lacks the Cook message, or mentions Lake", on, htmx, q)
				}
			}
		}
		// From the townships search, a Lake home's township page; the start
		// of a Cook PIN goes to no Cook township either.
		_, _, body := fetch(t, search("0207401105", url.Values{"find": {"township"}}), "")
		if want := `href="/il/lake/townships/antioch"`; strings.Contains(body, want) != on {
			t.Errorf("Lake %v: the townships search for a Lake PIN links its Lake township: %v", on, !on)
		}
		code, loc, body := fetch(t, search("1333103013", url.Values{"find": {"township"}}), "")
		if code != http.StatusOK || loc != "" || !strings.Contains(body, "That isn't a full Cook County PIN.") {
			t.Errorf("Lake %v: the townships search for 1333103013 answers %d %q without the Cook message", on, code, loc)
		}
		// An address search is Cook's alone and never links to Lake.
		if _, _, body := fetch(t, search("2329 N Lockwood", nil), "page-results"); !strings.Contains(body, "/il/cook/check/13331030130000") || strings.Contains(body, "/il/lake") {
			t.Errorf("Lake %v: the address search changed or links to Lake", on)
		}
		for _, p := range []string{"/il/cook/check/1333103013", "/il/cook/check/13-33-103-013", "/il/cook/check/0207401105", "/il/cook/check/1333103013/file"} {
			code, _, body := fetch(t, ts.URL+p, "")
			if code != http.StatusNotFound || !strings.Contains(body, "That isn't a full Cook County PIN") {
				t.Errorf("Lake %v: %s answers %d without the Cook message", on, p, code)
			}
			if lake := on && strings.Contains(p, "0207401105"); strings.Contains(body, `href="/il/lake/check/0207401105"`) != lake {
				t.Errorf("Lake %v: %s links the Lake check: %v, want %v", on, p, !lake, lake)
			}
		}
		// 14 digits are Cook's, as before.
		if code, loc, _ := fetch(t, search("13331030130000", nil), ""); code != http.StatusSeeOther || loc != cookHome {
			t.Errorf("Lake %v: a 14-digit Cook PIN answers %d %q, want 303 to %s", on, code, loc, cookHome)
		}
	}
}
