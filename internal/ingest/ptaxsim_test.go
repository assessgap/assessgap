package ingest_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/ingest"
	"github.com/assessgap/assessgap/internal/refresh"
	"github.com/assessgap/assessgap/internal/store"
)

// TestBuildExemptions pins the fixture's exemption table to what PTAXSIM
// 2025.0.0 has for the fixture's PINs (testdata/fixture/ptaxsim_*): a build
// that drops rows or years would show "no exemption recorded" for a year we
// failed to load.
func TestBuildExemptions(t *testing.T) {
	db := fixture.Open(t)
	var rows, first, last, years int
	if err := db.QueryRow(`SELECT COUNT(*), MIN(year), MAX(year), COUNT(DISTINCT year) FROM exemption`).
		Scan(&rows, &first, &last, &years); err != nil {
		t.Fatal(err)
	}
	// 16,972 class 2xx PIN-years, 2021–2025, in ptaxsim_pin/page-00000.csv.
	if rows != 16972 || first != 2021 || last != 2025 || years != 5 {
		t.Errorf("exemption: %d rows for %d–%d (%d years), want 16972 for 2021–2025 (5)", rows, first, last, years)
	}
	snap, err := refresh.Take(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	want := refresh.Coverage{Rows: 16972, First: 2021, Last: 2025, SourceRows: 16972, SourceFirst: 2021, SourceLast: 2025}
	if snap.Exemptions != want {
		t.Errorf("coverage = %+v, want %+v", snap.Exemptions, want)
	}

	// One PIN, by hand from ptaxsim_pin: no homeowner exemption in 2021–2023,
	// $10,000 of EAV in 2024 and 2025; tax code 71080's 2023 rate is 6.999%.
	got := map[int]float64{}
	r, err := db.Query(`SELECT year, homeowner FROM exemption WHERE pin = '13331030130000'`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for r.Next() {
		var y int
		var h float64
		if err := r.Scan(&y, &h); err != nil {
			t.Fatal(err)
		}
		got[y] = h
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got[2021] != 0 || got[2023] != 0 || got[2024] != 10000 || got[2025] != 10000 {
		t.Errorf("13331030130000 homeowner by year = %v", got)
	}
	var rate, eq, typical float64
	if err := db.QueryRow(`SELECT r.rate, y.equalizer, y.homeowner_typical FROM tax_rate r JOIN tax_year y USING (year)
		WHERE r.year = 2023 AND r.tax_code = '71080'`).Scan(&rate, &eq, &typical); err != nil {
		t.Fatal(err)
	}
	if rate != 6.999 || eq != 3.0163 || typical != 10000 {
		t.Errorf("2023, tax code 71080: rate %v, equalizer %v, typical exemption %v; want 6.999, 3.0163, 10000", rate, eq, typical)
	}
}

// ptaxsimDDL is the shape of the PTAXSIM tables ImportPTAXSIM reads, with a
// sensitive column to prove it isn't copied.
var ptaxsimDDL = []string{
	`CREATE TABLE metadata (db_version, created_at, source_url_database, data_year_max)`,
	`CREATE TABLE pin (year, pin, class, tax_code_num, av_clerk, exe_homeowner, exe_senior)`,
	`CREATE TABLE tax_code (year, agency_num, agency_rate, tax_code_num, tax_code_rate)`,
	`CREATE TABLE eq_factor (year, eq_factor_tentative, eq_factor_final)`,
	`INSERT INTO metadata VALUES ('9.9.9', '2030-01-02', 'https://example.test/p.db.bz2', 2022)`,
	`INSERT INTO pin VALUES
		(2020, 'A', '203', '1', 100, 10000, 0),  -- before the first year
		(2021, 'A', '203', '1', 100, 10000, 0),
		(2022, 'A', '203', '1', 100, 0, 8000),
		(2022, 'B', '299', '1', 50, 5000, 0),
		(2022, 'C', '590', '1', 900, 0, 0)       -- commercial: no homeowner exemption`,
	`INSERT INTO tax_code VALUES (2021, 'x', 1, '1', 7), (2021, 'y', 6, '1', 7), (2022, 'x', 8, '1', 8)`,
	`INSERT INTO eq_factor VALUES (2021, 2.9, 3.0), (2022, 2.8, 2.9)`,
}

func newPTAXSIM(t *testing.T, extra ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ptaxsim.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, s := range append(ptaxsimDDL, extra...) {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	return path
}

func TestImportPTAXSIM(t *testing.T) {
	ctx := context.Background()
	quiet := func(string, ...any) {}
	db, err := store.Open(filepath.Join(t.TempDir(), "cook.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := ingest.ImportPTAXSIM(ctx, db, newPTAXSIM(t), "2030-01-05", quiet); err != nil {
		t.Fatal(err)
	}
	var pins string
	if err := db.QueryRow(`SELECT group_concat(pin || year, ' ') FROM (SELECT * FROM raw_ptaxsim_pin ORDER BY pin, year)`).Scan(&pins); err != nil {
		t.Fatal(err)
	}
	if pins != "A2021 A2022 B2022" {
		t.Errorf("copied %q, want class 2xx rows from 2021 on: A2021 A2022 B2022", pins)
	}
	var cols string
	if err := db.QueryRow(`SELECT group_concat(name, ',') FROM pragma_table_info('raw_ptaxsim_pin')`).Scan(&cols); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(cols, "senior") {
		t.Errorf("raw_ptaxsim_pin has a sensitive column: %s", cols)
	}
	var src string
	if err := db.QueryRow(`SELECT db_version || '|' || created_at || '|' || downloaded || '|' || first_year || '|' || last_year || '|' || pin_rows
		FROM raw_ptaxsim_source`).Scan(&src); err != nil {
		t.Fatal(err)
	}
	if src != "9.9.9|2030-01-02|2030-01-05|2021|2022|3" {
		t.Errorf("source row %q", src)
	}
	var codes int
	if err := db.QueryRow(`SELECT COUNT(*) FROM raw_ptaxsim_tax_code`).Scan(&codes); err != nil || codes != 2 {
		t.Errorf("%d tax code rows (%v), want 2: one per year and code, not per district", codes, err)
	}

	// PTAXSIM's metadata says 2023 is in, but its pin table stops at 2022.
	err = ingest.ImportPTAXSIM(ctx, db, newPTAXSIM(t, `UPDATE metadata SET data_year_max = 2023`), "2030-01-05", quiet)
	if err == nil || !strings.Contains(err.Error(), "cover 2021–2022, want 2021–2023") {
		t.Errorf("err = %v, want the year range refused", err)
	}
}
