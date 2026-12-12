package web

import (
	"context"
	"database/sql"
	"html"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// optionNames are the rows of a results fragment as a screen reader names
// them: each check link's text without what is aria-hidden, by PIN.
func optionNames(body string) map[string]string {
	hidden := regexp.MustCompile(`<span aria-hidden="true"[^>]*>[^<]*</span>`)
	tags := regexp.MustCompile(`<[^>]+>`)
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`(?s)<a href="/il/cook/check/(\d{14})"[^>]*>(.*?)</a>`).FindAllStringSubmatch(body, -1) {
		text := tags.ReplaceAllString(hidden.ReplaceAllString(m[2], ""), " ")
		out[m[1]] = strings.Join(strings.Fields(html.UnescapeString(text)), " ")
	}
	return out
}

// searchFragment is /search's htmx answer for q: the list of results.
func searchFragment(t *testing.T, base, q string) string {
	t.Helper()
	req, err := http.NewRequest("GET", base+"/search?"+url.Values{"q": {q}}.Encode(), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("HX-Request", "true")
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

// TestSearchRowsTellHomesApart: the owner's case, three parcels at one
// address with no unit (here the fixture's three industrial parcels at
// 1967 N Lockwood Ave). Each row is one link to its check, named in order
// address, type, PIN, and no two read the same; the township's dates are
// one line under the list, not a link per row.
func TestSearchRowsTellHomesApart(t *testing.T) {
	ts := newTestServer(t)
	body := searchFragment(t, ts.URL, "1967 N Lockwood Ave")
	names := optionNames(body)
	want := map[string]string{
		"13331160100000": "1967 N Lockwood Ave , Chicago , Industrial , 13-33-116-010-0000",
		"13331160110000": "1967 N Lockwood Ave , Chicago , Industrial , 13-33-116-011-0000",
		"13331160120000": "1967 N Lockwood Ave , Chicago , Industrial , 13-33-116-012-0000",
	}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("1967 N Lockwood Ave rows:\n got %q\nwant %q", names, want)
	}
	if n := strings.Count(body, `href="/il/cook/townships/jefferson"`); n != 1 || !strings.Contains(body, "Jefferson Township appeal dates") {
		t.Errorf("want one line for Jefferson Township's dates under the list, got %d links", n)
	}

	// A condo building: a unit from the owner's mailing address, the unit's
	// size and bedrooms, and the Assessor's parking spaces named as such.
	names = optionNames(searchFragment(t, ts.URL, "424 S Austin Blvd"))
	for pin, want := range map[string]string{
		"16171310251002": "424 S Austin Blvd, Unit 1N , Oak Park , Condo , 1,600 sq ft , 3 bedrooms , 16-17-131-025-1002",
		"16171310251001": "424 S Austin Blvd , Oak Park , Condo , 16-17-131-025-1001",
		"16171310251005": "424 S Austin Blvd , Oak Park , Parking space , 16-17-131-025-1005",
	} {
		if names[pin] != want {
			t.Errorf("%s: %q, want %q", pin, names[pin], want)
		}
	}

	// Homes first: the house at 244 Flournoy St before the vacant lot
	// beside it, though the lot's PIN sorts first.
	body = searchFragment(t, ts.URL, "244 Flournoy St")
	house, lot := strings.Index(body, "/il/cook/check/16173020170000"), strings.Index(body, "/il/cook/check/16173020160000")
	if house < 0 || lot < 0 || house > lot {
		t.Errorf("244 Flournoy St: house at %d, lot at %d; want the house first", house, lot)
	}
	if got := optionNames(body)["16173020170000"]; got != "244 Flournoy St , Oak Park , House , 1,246 sq ft , Built 1915 , 16-17-302-017-0000" {
		t.Errorf("244 Flournoy St house row: %q", got)
	}
}

// TestMatchFactsOldDatabase: a database synced before parcel.unit and
// condo_char shipped gives no unit and no condo facts, and no error, so the
// site runs on it until the next sync. Made-up PIN.
func TestMatchFactsOldDatabase(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`
		CREATE TABLE parcel (pin TEXT, class TEXT, township_name TEXT, address TEXT, city TEXT);
		CREATE TABLE res_char (pin TEXT, bldg_sf REAL, yrblt INTEGER);
		INSERT INTO parcel VALUES ('99000000010000', '203', 'Calumet', '100 MAIN ST', 'TESTON');
		INSERT INTO res_char VALUES ('99000000010000', 1250, 1925);`); err != nil {
		t.Fatal(err)
	}
	s := &Server{Cook: db}
	if s.search, err = loadSearchData(context.Background(), db); err != nil || s.search != (searchData{}) {
		t.Fatalf("loadSearchData = %+v, %v; want neither", s.search, err)
	}
	facts, err := s.matchFacts(context.Background(), []string{"99000000010000"})
	if err != nil {
		t.Fatal(err)
	}
	if f := facts["99000000010000"]; f != (matchFact{township: "Calumet", bldgSF: 1250, yrblt: 1925}) {
		t.Errorf("facts = %+v", f)
	}
}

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
		{"13-33-103-013-0000", "", false, http.StatusSeeOther, "/il/cook/check/13331030130000", "", ""},
		// htmx gets the results fragment, never a redirect.
		{"13-33-103-013-0000", "", true, http.StatusOK, "", `href="/il/cook/check/13331030130000"`, ""},
		// A home result also names its township and links to its page.
		{"13-33-103-013-0000", "", true, http.StatusOK, "", `href="/il/cook/townships/jefferson"`, ""},
		// A full-page search with several matches lists them.
		{"2106 n laramie", "", false, http.StatusOK, "", "/il/cook/check/13331120411002", ""},
		// On the townships page, a result opens the township, not the check (#51)...
		{"13-33-103-013-0000", "township", true, http.StatusOK, "", `href="/il/cook/townships/jefferson"`, "/il/cook/check/"},
		// ...and so does a plain submit, without JavaScript.
		{"13-33-103-013-0000", "township", false, http.StatusSeeOther, "/il/cook/townships/jefferson", "", ""},
		{"2106 n laramie", "township", false, http.StatusOK, "", `href="/il/cook/townships/jefferson"`, "/il/cook/check/"},
		// The city or ZIP typed without a comma is dropped, so the one home
		// typed opens as with the comma (#179).
		{"2329 N Lockwood Ave Chicago", "", false, http.StatusSeeOther, "/il/cook/check/13331030130000", "", ""},
		{"2329 N Lockwood Ave 60639", "", false, http.StatusSeeOther, "/il/cook/check/13331030130000", "", ""},
		// A typo or another street type is only offered, never opened, even
		// as the one match: it may be someone else's home (#179).
		{"2329 N Lokwood", "", false, http.StatusOK, "", `href="/il/cook/check/13331030130000"`, ""},
		{"2329 N Lockwood St", "", false, http.StatusOK, "", `href="/il/cook/check/13331030130000"`, ""},
		{"2329 N Lokwood", "", true, http.StatusOK, "", `href="/il/cook/check/13331030130000"`, ""},
		// "Illinois" here is a street, not the state: 1932 N Lockwood Ave is
		// the fixture's one home at 1932 N and must not open.
		{"1932 N Illinois", "", false, http.StatusOK, "", "", "/il/cook/check/13331150140000"},
		{"1932 N Il", "", false, http.StatusOK, "", "", "/il/cook/check/13331150140000"},
		// Without a house number nothing is guessed.
		{"Lockwood", "", false, http.StatusOK, "", "", "/il/cook/check/13331030130000"},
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
	}{{"/il/cook/townships", true}, {"/", false}} {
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
