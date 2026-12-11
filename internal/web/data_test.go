package web

import (
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// TestBoardData pins /data's roll-ups from hand-made rows: the county lead
// sums every row (with or without a township), class groups follow the check's
// scope, a group under 50 appeals shows its count but no rate, and the CSVs
// carry the caveat, blank the reductions under the floor and never a PIN.
func TestBoardData(t *testing.T) {
	row := func(town, nbhd, class string, year int, proSe bool, appeals, reduced int) boardRow {
		return boardRow{township: town, nbhd: nbhd, class: class, key: boardKey{year, proSe}, n: boardCount{appeals, reduced}}
	}
	d, err := buildBoardData([]boardRow{
		row("Lake", "72011", "203", 2025, true, 100, 60),
		row("Lake", "72011", "203", 2025, false, 200, 90),
		row("Lake", "72012", "211", 2025, true, 30, 20),
		row("Worth", "37010", "295", 2024, true, 80, 40),
		row("", "", "241", 2023, false, 70, 7),
	})
	if err != nil {
		t.Fatal(err)
	}
	p := d.page
	want := "In Cook County's open data on Board of Review decisions for tax years 2023–2025, 57% of the 210 appeals that owners filed on their own for homes other than condos got a reduction."
	if p.Lead != want {
		t.Errorf("lead = %q\nwant %q", p.Lead, want)
	}
	if got := p.ByYear[2]; got != (views.DataRow{Label: "2025", Self: views.DataCell{Appeals: "130", Reduced: "62%"}, Attorney: views.DataCell{Appeals: "200", Reduced: "45%"}}) {
		t.Errorf("2025 = %+v", got)
	}
	y := p.ByClass[0] // latest first
	if y.Year != "2025" || len(y.Rows) != 3 || y.Rows[1].Label != groupFlats || y.Rows[1].Self != (views.DataCell{Appeals: "30"}) {
		t.Errorf("2025 by class = %+v; want 2–6 flats with 30 appeals and no rate", y)
	}
	if p.TownshipCount != 2 || p.NbhdCount != 3 {
		t.Errorf("counts = %d townships, %d neighborhoods; want 2, 3", p.TownshipCount, p.NbhdCount)
	}
	// The guides' sentence: the latest year's self-filed appeals, year named.
	if want := "In tax year 2025, 62% of the 130 Board of Review appeals that Cook County owners filed on their own for homes other than condos got a reduction."; d.outcome(i18n.En) != want {
		t.Errorf("outcome = %q\nwant %q", d.outcome(i18n.En), want)
	}

	nb := string(d.csv[csvNbhds])
	for _, s := range []string{
		"# " + views.PastResults + " " + views.DataCaveat + "\n",
		"township,neighborhood,tax_year,filed_by,appeals,reduced,reduction_rate_pct\n",
		"Lake,72011,2025,self,100,60,60.0\n",
		"Lake,72011,2025,attorney,200,90,45.0\n",
		"Lake,72012,2025,self,30,,\n",
		"Worth,37010,2024,self,80,40,50.0\n",
	} {
		if !strings.Contains(nb, s) {
			t.Errorf("neighborhood CSV lacks %q:\n%s", s, nb)
		}
	}
	if tw := string(d.csv[csvTownships]); !strings.Contains(tw, "Lake,2025,self,130,80,61.5\n") || strings.Contains(tw, ",2023,") {
		t.Errorf("township CSV: want Lake's 2025 self-filed row and no row without a township:\n%s", tw)
	}
	if !strings.Contains(string(d.csv[csvClasses]), "241,2023,attorney,70,7,10.0\n") {
		t.Errorf("class CSV lacks the township-less class 241 row:\n%s", d.csv[csvClasses])
	}
}
