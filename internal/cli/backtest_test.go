package cli

import (
	"context"
	"database/sql"
	"reflect"
	"testing"

	_ "modernc.org/sqlite"
)

// TestLoadAppeals pins the rows the backtest scores, which docs/methodology.md
// quotes: one per PIN and tax year, in-scope classes only, Decrease or No
// Change only; a year with any Decrease is a win, pro se if any filing was,
// and the cut is the share of the value before the appeal.
func TestLoadAppeals(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // one in-memory database
	if _, err := db.Exec(`CREATE TABLE bor_appeal (pin TEXT, tax_year INTEGER, class TEXT, result TEXT, pro_se INTEGER, av_before REAL, av_after REAL);
		INSERT INTO bor_appeal VALUES
			('01', 2024, '203', 'Decrease',  0, 20000, 15000), -- won, cut 25%
			('02', 2024, '2050', 'No Change', 1, 30000, 30000), -- class read from its first 3 characters
			('03', 2024, '203', 'No Change', 1, 10000, 10000), -- two filings, one PIN-year:
			('03', 2024, '203', 'Decrease',  0, 10000,  9000), --   won, pro se, cut 10%
			('04', 2024, '203', 'Decrease',  0,     0,     0), -- won, no value before: no cut
			('05', 2024, '299', 'Decrease',  0, 20000, 10000), -- condo: out of scope
			('06', 2024, '203', 'Withdrawn', 0, 20000, 20000), -- no clear result
			('07', 2023, '203', 'Decrease',  0, 20000, 10000), -- year not asked for
			('01', 2025, '203', 'No Change', 0, 15000, 15000)  -- same PIN, another year`); err != nil {
		t.Fatal(err)
	}
	got, err := loadAppeals(context.Background(), db, []string{"2024", "2025"})
	if err != nil {
		t.Fatal(err)
	}
	cut := func(v float64) sql.NullFloat64 { return sql.NullFloat64{Float64: v, Valid: true} }
	want := []appeal{
		{pin: "01", year: 2024, won: true, cut: cut(0.25)},
		{pin: "02", year: 2024, pro: true},
		{pin: "03", year: 2024, won: true, pro: true, cut: cut(0.1)},
		{pin: "04", year: 2024, won: true},
		{pin: "01", year: 2025},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("loadAppeals =\n%+v\nwant\n%+v", got, want)
	}
}
