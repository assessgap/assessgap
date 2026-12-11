package web

import (
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/i18n"
)

// TestDeadlinesPage pins /deadlines' order on December 6, 2026: what's open
// or coming, by the next date that matters (a window's last day, a deadline's
// day), with one day count, and the past newest first. Update with
// assessor.Windows and bor.Schedule.
func TestDeadlinesPage(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	v := deadlinesPage(i18n.En, time.Date(2026, 12, 6, 15, 0, 0, 0, chicago), compiledDates)
	row := func(what, status string, towns ...string) string {
		return what + " | " + status + " | " + strings.Join(towns, ", ")
	}
	var got []string
	for _, r := range v.Current {
		var ts []string
		for _, t := range r.Townships {
			ts = append(ts, t.Name)
		}
		got = append(got, row(r.What, r.Status, ts...))
	}
	want := []string{
		row("Assessor appeal window", "Open · last day tomorrow", "Hanover"),
		row("Board of Review filing window, group 4", "Open · last day in 2 days", "Barrington", "Bremen", "Calumet", "Hyde Park", "Lemont"),
		row("Assessor appeal window", "Open · last day in 9 days", "South Chicago"),
		row("Assessor appeal window", "Open · last day in 11 days", "Bloom"),
		row("Board of Review evidence deadline, group 4", "Due in 12 days", "Barrington", "Bremen", "Calumet", "Hyde Park", "Lemont"),
		row("Board of Review filing window, group 5", "Open · last day in 24 days", "Lake", "Leyden", "Proviso", "Wheeling", "Worth"),
		row("Board of Review evidence deadline, group 5", "Due in 34 days", "Lake", "Leyden", "Proviso", "Wheeling", "Worth"),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("current rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// 38 Assessor windows and 5 groups × (window + evidence), less the 7 above.
	if len(v.Past) != 38+10-7 {
		t.Errorf("%d past rows, want %d", len(v.Past), 38+10-7)
	}
	if p := v.Past[0]; p.What != "Assessor appeal window" || p.Townships[0].Name != "Rich" || p.Dates != "October 21 – December 4, 2026" {
		t.Errorf("newest past row = %+v; want Rich's Assessor window", p)
	}
	if len(v.BORNotPosted) != 11 || v.NextAssessorYear != "2027" || v.CityYear != "2027" {
		t.Errorf("not posted %d, next year %s, city %s; want 11, 2027, 2027", len(v.BORNotPosted), v.NextAssessorYear, v.CityYear)
	}
}
