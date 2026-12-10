package lakeingest

import (
	"testing"

	"github.com/assessgap/assessgap/internal/pdftext"
)

// row lays text out at the given positions on one line, a glyph every 4 units.
func row(line float64, cells map[float64]string) []pdftext.Glyph {
	var out []pdftext.Glyph
	for x, s := range cells {
		for i, r := range s {
			out = append(out, pdftext.Glyph{Line: line, Pos: x + 4*float64(i), R: string(r)})
		}
	}
	return out
}

// The book's layout, as the 2025 book prints it (heading starts).
var testHead = map[float64]string{38: "Twp", 80: "PIN", 152: "Case", 187: "Appellant", 383: "Agent", 494: "Appeal",
	526: "Pre-BOR AV", 582: "Change", 637: "Post-BOR AV", 690: "Land Use Code"}

func TestParseDocket(t *testing.T) {
	page := row(44, testHead)
	// An agent at the column's edge; an owner's long name running into the
	// empty agent cell; a reduction in parentheses; a line without a PIN.
	page = append(page, row(54, map[float64]string{38: "T01AVO", 80: "0409210021", 152: "25008446", 187: "OWNER ONE",
		383: "FIRM", 494: "C", 526: "139,717", 582: "-", 637: "139,717", 690: "40"})...)
	page = append(page, row(64, map[float64]string{38: "T01AVO", 80: "0409303087", 152: "25008191", 188: "A VERY LONG OWNER NAME OF A FAMILY TRUST DATED 1999",
		494: "C", 526: "38,027", 582: "( 18,111)", 637: "19,916", 690: "40"})...)
	page = append(page, row(74, map[float64]string{38: "T01AVO", 80: "PARCEL", 152: "25008192", 494: "C", 526: "1", 582: "-", 637: "1", 690: "40"})...)
	lines, st, err := parseDocketPages([][]pdftext.Glyph{page}, 2025)
	if err != nil {
		t.Fatal(err)
	}
	if st.Lines != 2 || st.Dropped != 1 || st.Mismatched != 0 {
		t.Fatalf("stats %+v", st)
	}
	want := []DocketLine{
		{2025, "T01AVO", "0409210021", "25008446", "C", true, 139717, 0, 139717, "40"},
		{2025, "T01AVO", "0409303087", "25008191", "C", false, 38027, -18111, 19916, "40"},
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("line %d = %+v, want %+v", i, lines[i], w)
		}
	}
}
