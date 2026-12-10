package lakeingest

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/assessgap/assessgap/internal/store"
)

// TestBuildResCharYear: res_char_year, what the backtest compares each year
// on, takes the year's living area, stories and year built from that year's
// extract, and today's GIS record where the extract has no living area. The
// fixture's extract matches GIS, so two rows are changed before the build.
func TestBuildResCharYear(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "lake.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	quiet := func(string, ...any) {}
	if err := Load(db, filepath.Join("..", "..", "testdata", "lake", "fixture"), quiet); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`UPDATE raw_lake_extract SET liv_sq_ft = '1500', stories = '2 STORY', improve_year_built = '1990' WHERE pin = '02-07-401-002'`,
		`UPDATE raw_lake_extract SET liv_sq_ft = '', stories = '2 STORY', improve_year_built = '1990' WHERE pin = '02-07-401-005'`,
	} {
		if res, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		} else if n, _ := res.RowsAffected(); n != 1 {
			t.Fatalf("%s: %d rows", q, n)
		}
	}
	if err := Build(ctx, db, quiet); err != nil {
		t.Fatal(err)
	}
	type rec struct {
		sf    float64
		typ   string
		yrblt int
	}
	get := func(table, pin string) rec {
		t.Helper()
		var r rec
		var typ sql.NullString
		q := `SELECT bldg_sf, type_resd, yrblt FROM ` + table + ` WHERE pin = ?`
		if table == "res_char_year" {
			q += ` AND year = 2025`
		}
		if err := db.QueryRowContext(ctx, q, pin).Scan(&r.sf, &typ, &r.yrblt); err != nil {
			t.Fatal(err)
		}
		r.typ = typ.String
		return r
	}
	if got, want := get("res_char_year", "0207401002"), (rec{1500, "2 Story", 1990}); got != want {
		t.Errorf("the extract's record: %+v, want %+v", got, want)
	}
	// No living area in the extract: the whole record is today's.
	if got, want := get("res_char_year", "0207401005"), get("res_char", "0207401005"); got != want {
		t.Errorf("no living area in the extract: %+v, want today's %+v", got, want)
	}
	// What the site serves stays today's GIS record.
	if got := get("res_char", "0207401002"); got.sf == 1500 {
		t.Errorf("res_char took the extract's living area: %+v", got)
	}
}
