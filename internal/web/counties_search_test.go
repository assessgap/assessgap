package web

import (
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/core/fixture"
	"github.com/assessgap/assessgap/core/store"
	"github.com/assessgap/assessgap/internal/appdb"
	"github.com/assessgap/assessgap/internal/i18n"
)

// newCountiesSite serves Cook's fixture and Lake's (lake, or the Lake
// fixture when ""), Lake public or not, in production mode.
func newCountiesSite(t *testing.T, lake string, public bool, langs ...i18n.Lang) *httptest.Server {
	t.Helper()
	app, err := appdb.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	site, err := New(fixture.Open(t), app, false, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	site.EnableLangs(langs)
	if lake == "" {
		lake = fixture.LakePath(t)
	}
	db, err := store.OpenReadOnlySmall(lake)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := site.EnableLake(db); err != nil {
		t.Fatal(err)
	}
	if public {
		if err := site.PublishLake(); err != nil {
			t.Fatal(err)
		}
	}
	<-site.Ready()
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)
	return ts
}

// htmxGet fetches the search dropdown's fragment, as the search box does.
func htmxGet(t *testing.T, url string) string {
	t.Helper()
	req, err := http.NewRequest("GET", url, nil)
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
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

// TestSearchLakeNotPublic: with Lake on but not public (the default), the
// site-wide search is Cook's alone, as before: a Lake address finds
// nothing, a Lake PIN gets the "not a full Cook County PIN" answer with a
// link to Lake's check, and the frame names Cook alone.
func TestSearchLakeNotPublic(t *testing.T) {
	ts := newCountiesSite(t, "", false)
	if body := htmxGet(t, ts.URL+"/search?q=599+Valley+View"); strings.Contains(body, "/il/lake/check/") || strings.Contains(body, "Lake County") {
		t.Errorf("a Lake address is in Cook's search while Lake isn't public:\n%s", body)
	}
	code, loc, body := noFollow(t, ts.URL+"/search?q=0207401105")
	if code != http.StatusOK || !strings.Contains(body, "That looks like a Lake County PIN") || !strings.Contains(body, `href="/il/lake/check/0207401105"`) {
		t.Errorf("/search?q=<Lake PIN>: %d %q, want the short-PIN answer linking Lake's check", code, loc)
	}
	_, _, home := noFollow(t, ts.URL+"/")
	if !strings.Contains(home, "<title>Free Cook County property tax appeal check · AssessGap</title>") ||
		!strings.Contains(home, "affiliated with the Cook County Assessor, the Board of Review or") {
		t.Error("home page: not Cook's own title and disclaimer")
	}
}

// TestSearchCounties: with Lake public, one search finds homes in both
// counties. A PIN goes straight to its county's check; each row names its
// city and county; and the frame names both counties.
func TestSearchCounties(t *testing.T) {
	ts := newCountiesSite(t, "", true, i18n.Es)
	for q, want := range map[string]string{
		"0207401105":         "/il/lake/check/0207401105",
		"02-07-401-105":      "/il/lake/check/0207401105",
		"13331030130000":     "/il/cook/check/13331030130000",
		"599 Valley View Ct": "/il/lake/check/0207401105",
	} {
		if code, loc, _ := noFollow(t, ts.URL+"/search?q="+strings.ReplaceAll(q, " ", "+")); code != http.StatusSeeOther || loc != want {
			t.Errorf("/search?q=%s: %d %q, want 303 %s", q, code, loc, want)
		}
	}
	// In Spanish too, the redirect keeps the language.
	if code, loc, _ := noFollow(t, ts.URL+"/es/search?q=0207401105"); code != http.StatusSeeOther || loc != "/es/il/lake/check/0207401105" {
		t.Errorf("/es/search?q=<Lake PIN>: %d %q", code, loc)
	}
	lake := htmxGet(t, ts.URL+"/search?q=599+Valley")
	if !strings.Contains(lake, `href="/il/lake/check/0207401105"`) || !strings.Contains(lake, "Antioch, Lake County") {
		t.Errorf("Lake rows: no link to the Lake check or no \"Antioch, Lake County\":\n%s", lake)
	}
	cook := htmxGet(t, ts.URL+"/search?q=2329+N+Lockwood")
	if !strings.Contains(cook, `href="/il/cook/check/13331030130000"`) || !strings.Contains(cook, "Chicago, Cook County") {
		t.Errorf("Cook rows: no link to the Cook check or no \"Chicago, Cook County\":\n%s", cook)
	}
	if es := htmxGet(t, ts.URL+"/es/search?q=599+Valley"); !strings.Contains(es, "Antioch, Condado de Lake") {
		t.Errorf("Spanish rows don't name the county in Spanish:\n%s", es)
	}
	// 10 digits that are no Lake home: no Cook "…0000" home either.
	_, _, body := noFollow(t, ts.URL+"/search?q=1333103013")
	if strings.Contains(body, "/il/cook/check/13331030130000") || !strings.Contains(body, "No Lake County home has that PIN") {
		t.Error("/search?q=<10 digits, no Lake home>: want no Cook home and the two-county answer")
	}
	_, _, home := noFollow(t, ts.URL+"/")
	for _, want := range []string{"<title>Free Cook County and Lake County property tax appeal check</title>",
		"affiliated with the Cook County Assessor, Lake County, either county's Board of Review", "Houses in Cook and Lake counties"} {
		if !strings.Contains(home, want) {
			t.Errorf("home page with Lake public: no %q", want)
		}
	}
}

// TestSearchSameAddressTwoCounties: the same street address in Cook and in
// Lake (Barrington and Palatine straddle the line) is a row in each, named
// by its city and county, and a full search doesn't open either.
func TestSearchSameAddressTwoCounties(t *testing.T) {
	// A copy of the Lake fixture with a Lake home at the Cook golden home's address.
	src, err := os.ReadFile(fixture.LakePath(t))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "lake.db")
	if err := os.WriteFile(path, src, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	// A golden Lake home (testdata/golden/lake), moved to the address.
	if _, err := db.Exec(`UPDATE parcel SET address = '2329 N LOCKWOOD AVE', city = 'PALATINE' WHERE pin = '1404104011'`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	ts := newCountiesSite(t, path, true)
	code, loc, body := noFollow(t, ts.URL+"/search?q=2329+N+Lockwood+Ave")
	if code != http.StatusOK {
		t.Fatalf("two homes at one address: %d %q, want the list", code, loc)
	}
	cook := strings.Index(body, `href="/il/cook/check/13331030130000"`)
	lake := strings.Index(body, `href="/il/lake/check/1404104011"`)
	if cook < 0 || lake < 0 || !strings.Contains(body, "Chicago, Cook County") || !strings.Contains(body, "Palatine, Lake County") {
		t.Fatalf("want a row in each county with its city and county:\n%s", body)
	}
	if lake < cook {
		t.Error("Lake's row before Cook's at the same address")
	}
}

// TestSearchCountiesHomesFirst: across counties, as within one, a home is
// listed before other property at the address typed: a Lake house before
// Cook's non-home (an industrial parcel) at the same street address.
func TestSearchCountiesHomesFirst(t *testing.T) {
	var addr string
	if err := fixture.Open(t).QueryRow(`SELECT address FROM parcel WHERE class = '593' AND address <> '' ORDER BY pin LIMIT 1`).Scan(&addr); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(fixture.LakePath(t))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "lake.db")
	if err := os.WriteFile(path, src, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE parcel SET address = ?, city = 'PALATINE' WHERE pin = '1404104011'`, addr); err != nil {
		t.Fatal(err)
	}
	db.Close()
	ts := newCountiesSite(t, path, true)
	body := htmxGet(t, ts.URL+"/search?q="+strings.ReplaceAll(addr, " ", "+"))
	lake, cook := strings.Index(body, "Lake County"), strings.Index(body, "Cook County")
	if lake < 0 || cook < 0 || lake > cook {
		t.Errorf("want the Lake house (at %d) before Cook's industrial parcel (at %d):\n%s", lake, cook, body)
	}
}

// TestSearchTownshipCookOnly: the townships page's search finds Cook's
// townships only, so even with Lake public its words name Cook alone.
func TestSearchTownshipCookOnly(t *testing.T) {
	ts := newCountiesSite(t, "", true)
	body := htmxGet(t, ts.URL+"/search?find=township&q=99999+Zzqx")
	if !strings.Contains(body, "No Cook County address starts with") || strings.Contains(body, "Lake") {
		t.Errorf("township search with Lake public: want Cook's own words:\n%s", body)
	}
}
