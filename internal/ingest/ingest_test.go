package ingest_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/ingest"
	"github.com/assessgap/assessgap/internal/store"
)

func TestMain(m *testing.M) { os.Exit(fixture.Main(m)) }

func TestSelect(t *testing.T) {
	tests := []struct {
		name    string
		names   []string
		prefix  string
		wantErr bool
		where   string // of the one dataset selected
	}{
		{"prefix only", []string{"parcel_universe"}, "1328", false, "starts_with(pin, '1328')"},
		{"prefix joined to the year filter", []string{"sales"}, "1328", false, "(year >= '2018') AND (starts_with(pin, '1328'))"},
		{"unknown dataset", []string{"nope"}, "", true, ""},
		// The prefix is pasted into SoQL, so anything but digits is refused.
		{"non-digit prefix", nil, "13'; --", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ingest.Select(tt.names, tt.prefix)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && (len(got) != 1 || got[0].Where != tt.where) {
				t.Errorf("got %+v, want one dataset with Where %q", got, tt.where)
			}
		})
	}
}

// TestBuildSaleFilters checks build.sql keeps only arm's-length sales. The
// report lists a home's recorded sales, so a filtered-out sale must not appear.
// Document numbers are from the fixture (testdata/fixture/sales).
func TestBuildSaleFilters(t *testing.T) {
	db := fixture.Open(t)
	tests := []struct {
		name string
		doc  string
		kept bool
	}{
		{"multi-parcel sale", "2229310004", false},
		{"same sale within 365 days", "1912234080", false},
		{"under $10,000", "1901416085", false},
		{"non-qualifying deed type", "1803708185", false},
		{"clean sale", "2211801365", true},
	}
	for _, tt := range tests {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sale WHERE doc_no = ?`, tt.doc).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if kept := n > 0; kept != tt.kept {
			t.Errorf("%s (doc %s): kept = %v, want %v", tt.name, tt.doc, kept, tt.kept)
		}
	}
	// 1,510 raw sale rows in the fixture; 1,119 pass every filter.
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sale`).Scan(&n); err != nil || n != 1119 {
		t.Errorf("%d sales kept (%v), want 1119", n, err)
	}
}

// TestBuildLatestAddress: a parcel gets its newest address on file. Two
// fixture homes were renamed between the 2025 and 2026 address rows; no
// golden case is one of them.
func TestBuildLatestAddress(t *testing.T) {
	db := fixture.Open(t)
	tests := []struct{ pin, want string }{
		{"24291000231012", "12250 S DOGWOOD LN"},   // 2025: 12250 S RIDGELAND AVE
		{"24291000231056", "12240 S ARBOR TRL 10"}, // 2025: 12240 S RIDGELAND AVE
	}
	for _, tt := range tests {
		var got string
		if err := db.QueryRow(`SELECT address FROM parcel WHERE pin = ?`, tt.pin).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("parcel %s: address %q, want the 2026 row's %q", tt.pin, got, tt.want)
		}
	}
}

// TestBuildResCharYears: since the download keeps records from 2023, a PIN
// can have older records than the website's. res_char_year keeps one row per
// PIN and year (cards summed), and res_char takes the latest from 2025 on, so
// a PIN whose newest record is from 2024 gets no characteristics on the
// website instead of stale ones.
func TestBuildResCharYears(t *testing.T) {
	dir := t.TempDir()
	card := func(pin, year, card, sf string) []string {
		return []string{pin, year, card, "203", sf, "3000", "1920", "3", "1", "0", "6", "", "1", "1", "1", "1", "", "", "0", "", ""}
	}
	const both, old = "13331030130000", "13331030140000"
	writeRawRows(t, dir, map[string][][]string{
		"res_chars": {
			card(both, "2024.0", "1", "1000"),
			card(both, "2025.0", "1", "600"), card(both, "2025.0", "2", "500"),
			card(old, "2024.0", "1", "900"),
		},
	})
	db, err := store.Open(filepath.Join(dir, "cook.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	quiet := func(string, ...any) {}
	if err := ingest.Load(db, ingest.Datasets, dir, quiet); err != nil {
		t.Fatal(err)
	}
	if err := ingest.Build(context.Background(), db, quiet); err != nil {
		t.Fatal(err)
	}
	var byYear, website string
	if err := db.QueryRow(`SELECT group_concat(pin || ':' || year || ':' || bldg_sf || ':' || num_cards, ' ')
		FROM (SELECT * FROM res_char_year ORDER BY pin, year)`).Scan(&byYear); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT group_concat(pin || ':' || year || ':' || bldg_sf, ' ') FROM res_char`).Scan(&website); err != nil {
		t.Fatal(err)
	}
	if want := both + ":2024:1000.0:1 " + both + ":2025:1100.0:2 " + old + ":2024:900.0:1"; byYear != want {
		t.Errorf("res_char_year = %s, want %s", byYear, want)
	}
	if want := both + ":2025:1100.0"; website != want {
		t.Errorf("res_char = %s, want %s (no row for the PIN with only a 2024 record)", website, want)
	}
}

// TestBuildResCharYear: res_char_year keeps every downloaded year's records,
// and res_char is exactly its latest year from 2025 on for each PIN. The
// backtest reads the first and the website the second, so they must not
// drift apart.
func TestBuildResCharYear(t *testing.T) {
	db := fixture.Open(t)
	var onlyLatest, onlyResChar, years, multiYear int
	err := db.QueryRow(`
		WITH latest AS (
		  SELECT y.* FROM res_char_year y
		  JOIN (SELECT pin, MAX(year) m FROM res_char_year WHERE year >= 2025 GROUP BY pin) l ON l.pin = y.pin AND l.m = y.year
		)
		SELECT (SELECT COUNT(*) FROM (SELECT * FROM latest EXCEPT SELECT * FROM res_char)),
		       (SELECT COUNT(*) FROM (SELECT * FROM res_char EXCEPT SELECT * FROM latest)),
		       (SELECT COUNT(DISTINCT year) FROM res_char_year),
		       (SELECT COUNT(*) FROM (SELECT pin FROM res_char_year GROUP BY pin HAVING COUNT(*) > 1))`).
		Scan(&onlyLatest, &onlyResChar, &years, &multiYear)
	if err != nil {
		t.Fatal(err)
	}
	if onlyLatest != 0 || onlyResChar != 0 {
		t.Errorf("res_char differs from res_char_year's latest rows: %d rows only in res_char_year, %d only in res_char", onlyLatest, onlyResChar)
	}
	if years != 2 || multiYear == 0 {
		t.Errorf("res_char_year has %d years and %d PINs with more than one; want 2025 and 2026, and some PINs in both", years, multiYear)
	}
}
