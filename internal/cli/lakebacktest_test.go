package cli

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/store"
)

// TestReconstructPreBoard pins the rebuilt pre-Board roll the 2023 backtest
// scores on (no extract is published for 2023). The fixture's 2024 is the
// same case: final values only, and three docket lines, to which a TEMP copy
// of bor_appeal adds the lines that can't be rebuilt. A docket home goes
// back to the value the Board heard, land as final; one that can't be
// rebuilt has no value, so it isn't scored on its final one; every other
// home keeps its final value; other years and the file are untouched.
func TestReconstructPreBoard(t *testing.T) {
	ctx := context.Background()
	db, err := store.OpenEval(fixture.LakePath(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		`CREATE TEMP TABLE bor_appeal AS SELECT * FROM main.bor_appeal`,
		// Two lines that disagree on the value heard.
		`INSERT INTO temp.bor_appeal (pin, tax_year, case_no, appeal_type, av_before, av_after) VALUES
		   ('0207401005', 2024, 'x1', 'C', 100000, 95000), ('0207401005', 2024, 'x2', 'C', 101000, 95000)`,
		// A value at or below the final land: the Board's change was on land.
		`INSERT INTO temp.bor_appeal (pin, tax_year, case_no, appeal_type, av_before, av_after) VALUES ('0207401006', 2024, 'x3', 'B', 5000, 4000)`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	notes, err := reconstructPreBoard(ctx, db, 2024)
	if err != nil {
		t.Fatal(err)
	}
	if want := "with 3 homes on the docket set back to the value the Board heard (land as final); 2 docket homes couldn't be rebuilt"; len(notes) != 1 || !strings.Contains(notes[0], want) {
		t.Errorf("notes %q, want one saying %q (and no comparison: the fixture has no real 2024 roll)", notes, want)
	}
	type row struct {
		mailed, bldg, land sql.NullFloat64
		board              float64
	}
	get := func(schema, pin string, year int) row {
		t.Helper()
		var r row
		if err := db.QueryRowContext(ctx, `SELECT mailed, mailed_bldg, mailed_land, board FROM `+schema+`.assessment WHERE pin = ? AND year = ?`, pin, year).
			Scan(&r.mailed, &r.bldg, &r.land, &r.board); err != nil {
			t.Fatal(err)
		}
		return r
	}
	f := func(v float64) sql.NullFloat64 { return sql.NullFloat64{Float64: v, Valid: true} }
	// On the 2024 docket: heard at 130,679, lowered to 119,655 (final land 7,863).
	if got, want := get("temp", "0207401103", 2024), (row{f(130679), f(122816), f(7863), 119655}); got != want {
		t.Errorf("docket home: rebuilt %+v, want %+v", got, want)
	}
	for _, pin := range []string{"0207401005", "0207401006"} {
		if got := get("temp", pin, 2024); got.mailed.Valid || got.bldg.Valid || got.land.Valid {
			t.Errorf("%s can't be rebuilt, but has %+v", pin, got)
		}
	}
	// Not on the docket: the final value is the roll.
	if got := get("temp", "0207401007", 2024); !got.mailed.Valid || got.mailed.Float64 != got.board || got.bldg.Float64+got.land.Float64 != got.mailed.Float64 {
		t.Errorf("home not on the docket: rebuilt %+v, want its final value", got)
	}
	// Another year's roll is as built: 2025's from the extract.
	if got, want := get("temp", "0207401103", 2025), get("main", "0207401103", 2025); got != want || !got.mailed.Valid {
		t.Errorf("2025 changed: %+v, want %+v", got, want)
	}
	if got := get("main", "0207401103", 2024); got.mailed.Valid {
		t.Errorf("main.assessment changed: %+v", got)
	}
}
