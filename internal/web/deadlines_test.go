package web

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/i18n"
)

// TestDeadlinesPage pins /deadlines' order on December 6, 2026: what's open
// or coming, by the next date that matters (a window's last day, a deadline's
// day), an open window's days left counted as the township pages count them
// (today included), and the past newest first. Update with assessor.Windows
// and bor.Schedule.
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
		row("Assessor appeal window", "Open · 2 days left", "Hanover"),
		row("Board of Review filing window, group 4", "Open · 3 days left", "Barrington", "Bremen", "Calumet", "Hyde Park", "Lemont"),
		row("Assessor appeal window", "Open · 10 days left", "South Chicago"),
		row("Assessor appeal window", "Open · 12 days left", "Bloom"),
		row("Board of Review evidence deadline, group 4", "Due in 12 days", "Barrington", "Bremen", "Calumet", "Hyde Park", "Lemont"),
		row("Board of Review filing window, group 5", "Open · 25 days left", "Lake", "Leyden", "Proviso", "Wheeling", "Worth"),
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

// TestDeadlinesCalendarLinksNamed: each township's calendar file link on
// /deadlines says, for screen readers, that it's a calendar file, so it
// doesn't share its name with the township page's link (#188).
func TestDeadlinesCalendarLinksNamed(t *testing.T) {
	ts := newTestServer(t)
	_, _, b := get(t, ts.URL+"/il/cook/deadlines")
	links := regexp.MustCompile(`<a href="/il/cook/townships/[a-z-]+\.ics"[^>]*>(.*?)</a>`).FindAllStringSubmatch(string(b), -1)
	if len(links) != 38 {
		t.Fatalf("%d calendar links, want 38", len(links))
	}
	for _, l := range links {
		if !strings.Contains(l[1], `<span class="sr-only">`) {
			t.Errorf("calendar link %q has no screen-reader name", l[1])
		}
	}
}

// TestDeadlinesDaysMatchTownship: /deadlines and the township page give one
// window the same days left (#188), on its last day and the days before it.
// Group 4 (Hyde Park) closes December 8, 2026, its evidence is due December
// 18; group 5 (Worth) closes December 30.
func TestDeadlinesDaysMatchTownship(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		day                  int
		township, what, want string
		page                 string // the township page's count
	}{
		{7, "Hyde Park", "Board of Review filing window, group 4", "Open · 2 days left", "2 days left"},
		{8, "Hyde Park", "Board of Review filing window, group 4", "Open · last day", "last day"},
		{17, "Hyde Park", "Board of Review evidence deadline, group 4", "Due tomorrow", ""},
		{10, "Worth", "Board of Review filing window, group 5", "Open · 21 days left", "21 days left"},
	}
	for _, tt := range tests {
		now := time.Date(2026, 12, tt.day, 22, 0, 0, 0, chicago) // already the next day in UTC
		var got string
		for _, r := range deadlinesPage(i18n.En, now, compiledDates).Current {
			if r.What == tt.what {
				got = r.Status
			}
		}
		page := townshipWindow(i18n.En, tt.township, now).DaysLeft
		if got != tt.want || page != tt.page {
			t.Errorf("December %d: /deadlines %q, township page %q; want %q, %q", tt.day, got, page, tt.want, tt.page)
		}
	}
}
