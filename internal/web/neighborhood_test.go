package web

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
)

// nbhdTestDB is a hand-built database: neighborhood 39010 has 50 self-filed
// appeals (the minimum for a page), 39020 has 49, and 39030 has plenty but
// only attorney filers. 39010's homes are 60% Oak Lawn, 30% with no
// municipality and 10% Alsip, in two ZIP codes; a condo (299) doesn't count.
func nbhdTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	stmts := []string{
		`CREATE TABLE parcel (pin TEXT, class TEXT, township_name TEXT, nbhd TEXT, municipality TEXT, zip TEXT)`,
		`CREATE TABLE nbhd_bor_stats (nbhd TEXT, pro_se INTEGER, n_appeals INTEGER, n_decrease INTEGER,
			avg_cut_pct REAL, first_year INTEGER, last_year INTEGER)`,
		`INSERT INTO nbhd_bor_stats VALUES
			('39010', 1, 50, 30, 0.10, 2023, 2025), ('39010', 0, 200, 80, 0.08, 2023, 2025),
			('39020', 1, 49, 40, 0.12, 2023, 2025),
			('39030', 0, 500, 300, 0.10, 2023, 2025)`,
	}
	add := func(n int, class, nbhd, muni, zip string) {
		for range n {
			stmts = append(stmts, `INSERT INTO parcel VALUES ('', '`+class+`', 'Worth', '`+nbhd+`', '`+muni+`', '`+zip+`')`)
		}
	}
	add(6, "203", "39010", "VILLAGE OF OAK LAWN", "60453")
	add(3, "203", "39010", "", "60453")
	add(1, "278", "39010", "VILLAGE OF ALSIP", "60803-1234")
	add(5, "299", "39010", "VILLAGE OF ALSIP", "60803")
	add(2, "203", "39020", "CITY OF CHICAGO", "60655")
	add(2, "203", "39030", "CITY OF CHICAGO", "60655")
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

// TestNbhdMinimumSample checks the page threshold: a neighborhood with 50
// self-filed appeals gets a page and a sitemap entry, one with 49 (or only
// attorney filings) gets neither and its URL is a 404.
func TestNbhdMinimumSample(t *testing.T) {
	nbhds, err := loadNbhdFacts(context.Background(), nbhdTestDB(t))
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{nbhds: nbhds}
	if got, want := s.nbhdPaths(), []string{"/il/cook/townships/worth/39010"}; !slices.Equal(got, want) {
		t.Errorf("neighborhood pages %q, want %q", got, want)
	}
	rec := httptest.NewRecorder()
	s.handleSitemap(rec, httptest.NewRequest("GET", "https://assessgap.com/sitemap.xml", nil))
	sm := rec.Body.String()
	if !strings.Contains(sm, "<loc>https://assessgap.com/il/cook/townships/worth/39010</loc>") || strings.Contains(sm, "39020") || strings.Contains(sm, "39030") {
		t.Errorf("sitemap neighborhoods wrong:\n%s", sm)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /il/cook/townships/{slug}/{nbhd}", s.handleNbhd)
	for path, want := range map[string]int{"/il/cook/townships/worth/39010": 200, "/il/cook/townships/worth/39020": 404, "/il/cook/townships/worth/39030": 404} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
	}
}

// TestNbhdPlaces checks the names a page uses: municipalities and ZIP codes
// from the parcel records, each with at least a tenth of the checked homes
// (condos don't count), most first, and the homes with no municipality.
func TestNbhdPlaces(t *testing.T) {
	nbhds, err := loadNbhdFacts(context.Background(), nbhdTestDB(t))
	if err != nil {
		t.Fatal(err)
	}
	f := nbhds["39010"]
	v := nbhdView(i18n.En, *f, time.Date(2026, 12, 5, 18, 0, 0, 0, time.UTC))
	var munis, zips []string
	for _, m := range v.Munis {
		munis = append(munis, m.Name+" "+m.Homes+" "+m.Share)
	}
	for _, z := range v.Zips {
		zips = append(zips, z.Name+" "+z.Homes+" "+z.Share)
	}
	if want := []string{"Oak Lawn 6 60%", "Alsip 1 10%"}; !slices.Equal(munis, want) {
		t.Errorf("municipalities %q, want %q", munis, want)
	}
	if want := []string{"60453 9 90%", "60803 1 10%"}; !slices.Equal(zips, want) {
		t.Errorf("ZIP codes %q, want %q", zips, want)
	}
	if v.NoMuni.Homes != "3" || v.Place != "Oak Lawn and Alsip (ZIP 60453, 60803)" || v.Township != "Worth" || v.ProSe.Reduced != "60%" || v.Attorney.Appeals != "200" {
		t.Errorf("39010: %+v", v)
	}
	// 39010's homes are 30% without a municipality, so its ZIP codes are named
	// too. Chicago is one municipality, so its neighborhoods are told apart by ZIP.
	if got := placeLabel(i18n.En, *nbhds["39020"]); got != "Chicago (ZIP 60655)" {
		t.Errorf("a Chicago neighborhood's label %q, want %q", got, "Chicago (ZIP 60655)")
	}
}

// TestNbhdPreregisterLink: a neighborhood page whose township has no posted
// dates says to pre-register and links the Board's portal (#191). Jefferson
// isn't in bor.Schedule, so this holds on any date.
func TestNbhdPreregisterLink(t *testing.T) {
	ts := newTestServer(t)
	_, _, body := get(t, ts.URL+"/il/cook/townships/jefferson/71280")
	if !strings.Contains(string(body), `href="`+bor.PortalURL+`"`) {
		t.Errorf("Jefferson's neighborhood page doesn't link %s", bor.PortalURL)
	}
}

// TestNbhdRoutes checks the fixture's neighborhood pages: one canonical URL
// under the neighborhood's own township, the title written for the place, and
// the township page linking it.
func TestNbhdRoutes(t *testing.T) {
	ts := newTestServer(t)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	tests := []struct {
		path     string
		status   int
		location string
	}{
		{"/il/cook/townships/worth/39082", 200, ""},
		{"/il/cook/townships/oak-park/27080", 200, ""},
		{"/il/cook/townships/jefferson/71280", 200, ""},
		{"/il/cook/townships/oak-park/39082", 301, "/il/cook/townships/worth/39082"},
		{"/il/cook/townships/Worth/39082", 301, "/il/cook/townships/worth/39082"},
		{"/il/cook/townships/worth/39999", 404, ""},
		{"/il/cook/townships/springfield/39082", 404, ""},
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
	_, _, body := get(t, ts.URL+"/il/cook/townships/worth/39082")
	title := regexp.MustCompile(`<title>([^<]*)</title>`).FindStringSubmatch(string(body))
	if want := "Alsip property tax appeals, neighborhood 39082 · AssessGap"; len(title) < 2 || title[1] != want {
		t.Errorf("title %q, want %q", title, want)
	}
	if !strings.Contains(string(body), `rel="canonical" href="`+ts.URL+`/il/cook/townships/worth/39082"`) {
		t.Error("neighborhood page has no canonical URL")
	}
	_, _, body = get(t, ts.URL+"/il/cook/townships/worth")
	if !strings.Contains(string(body), `href="/il/cook/townships/worth/39082"`) {
		t.Error("the township page doesn't link its neighborhood page")
	}
	resp, err := http.Get(ts.URL + "/sitemap.xml")
	if err != nil {
		t.Fatal(err)
	}
	sm, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, p := range []string{"/il/cook/townships/worth/39082", "/il/cook/townships/oak-park/27080", "/il/cook/townships/jefferson/71280"} {
		if !strings.Contains(string(sm), "<loc>"+ts.URL+p+"</loc>") {
			t.Errorf("sitemap lacks %s", p)
		}
	}
}
