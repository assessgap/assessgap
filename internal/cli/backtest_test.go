package cli

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/store"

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

// TestRecordYear: a tax year is scored on its own records when published,
// else the latest earlier year's, else the earliest published (2023 and 2024
// on 2025's: the Assessor publishes from 2025 on).
func TestRecordYear(t *testing.T) {
	tests := []struct {
		published []int
		taxYear   int
		want      int
	}{
		{[]int{2025, 2026}, 2023, 2025},
		{[]int{2025, 2026}, 2025, 2025},
		{[]int{2025, 2026}, 2026, 2026},
		{[]int{2025, 2026}, 2027, 2026},
		{[]int{2025, 2027}, 2026, 2025},
	}
	for _, tt := range tests {
		if got := recordYear(tt.published, tt.taxYear); got != tt.want {
			t.Errorf("recordYear(%v, %d) = %d, want %d", tt.published, tt.taxYear, got, tt.want)
		}
	}
}

// TestCheckRecords: the check the backtest runs before closing a record
// year's connection passes only on that connection with that year's TEMP
// table. A plain connection (what database/sql would reopen) fails it.
func TestCheckRecords(t *testing.T) {
	path := fixture.Path(t)
	rdb, err := store.OpenRecords(path, 2025)
	if err != nil {
		t.Fatal(err)
	}
	defer rdb.Close()
	if err := store.CheckRecords(rdb, 2025); err != nil {
		t.Errorf("2025 records: %v", err)
	}
	if err := store.CheckRecords(rdb, 2026); err == nil {
		t.Error("2025 records passed as 2026's")
	}
	plain, err := store.OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	if err := store.CheckRecords(plain, 2025); err == nil {
		t.Error("a connection without the TEMP table passed")
	}
}

// TestBacktestRecords runs the backtest on the fixture with each tax year's
// own records and with the latest. PIN 13332030270000 has 1,615 sq ft on its
// 2025 record and 1,791 on its 2026 one, so its 2025 appeal's gap must move
// with the records: a backtest that quietly read today's records for 2025
// would repeat the leak 2026-12-02 measured.
func TestBacktestRecords(t *testing.T) {
	db := fixture.Path(t)
	const pin = "13332030270000"
	tests := []struct {
		records  string
		header   string
		gapField string
	}{
		{"appeal", "characteristics: 2025 records for tax years 2025\n", "-0.4795"},
		{"latest", "characteristics: the latest records (res_char) for tax years 2025\n", "-0.7448"},
	}
	for _, tt := range tests {
		t.Run(tt.records, func(t *testing.T) {
			tsv := filepath.Join(t.TempDir(), "b.tsv")
			code, out, stderr := run(t, db, "backtest", "-years", "2025", "-records", tt.records, "-tsv", tsv)
			if code != 0 || !strings.Contains(out, tt.header) {
				t.Fatalf("exit %d, stderr %q; want exit 0 and %q in\n%s", code, stderr, tt.header, out)
			}
			b, err := os.ReadFile(tsv)
			if err != nil {
				t.Fatal(err)
			}
			var row []string
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, pin+"\t2025\t") {
					row = strings.Split(line, "\t")
				}
			}
			if row == nil {
				t.Fatalf("no 2025 row for %s", pin)
			}
			if gap := row[5]; gap != tt.gapField {
				t.Errorf("%s gap = %s, want %s", pin, gap, tt.gapField)
			}
		})
	}
}
