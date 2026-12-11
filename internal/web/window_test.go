package web

import (
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
)

// TestWindow pins the report banner's dates and link in each state, using
// Hyde Park's 2026 window (November 9 – December 8; evidence due later) and
// Jefferson, whose dates aren't posted. The report calls window with
// time.Now(), so the goldens blank it, and the date a homeowner files by
// would otherwise have no test. Update the dates with bor.Schedule, as in
// bor's TestStatusOf.
func TestWindow(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 15, 0, 0, 0, chicago) }
	tests := []struct {
		name     string
		township string
		now      time.Time
		state    string
		dates    []string // each in the text
		notDates []string // never in the text
		link     string
	}{
		{"open: file by the last day, not the evidence date", "Hyde Park", at(time.November, 24), "open",
			[]string{"December 8", "15 days left"}, []string{"December 18"}, bor.PortalURL},
		{"upcoming: opening and closing days", "Hyde Park", at(time.November, 8), "upcoming",
			[]string{"November 9", "December 8"}, nil, bor.DatesURL},
		{"closed: the day it closed", "Hyde Park", at(time.December, 9), "closed",
			[]string{"December 8"}, []string{"November 9"}, bor.DatesURL},
		{"dates not posted", "Jefferson", at(time.November, 24), "unscheduled",
			nil, nil, bor.PortalURL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := window(i18n.En, tt.township, tt.now)
			if w.State != tt.state || w.LinkURL != tt.link {
				t.Errorf("window = %s, link %s; want %s, link %s", w.State, w.LinkURL, tt.state, tt.link)
			}
			for _, d := range tt.dates {
				if !strings.Contains(w.Text, d) {
					t.Errorf("text lacks %q: %s", d, w.Text)
				}
			}
			for _, d := range tt.notDates {
				if strings.Contains(w.Text, d) {
					t.Errorf("text has %q: %s", d, w.Text)
				}
			}
		})
	}
}

// TestAssessorSentence pins the guided check's Assessor line: said only while
// the township's Assessor window is open, with its last day. Bloom's 2026
// window is November 3 – December 17; Rich's closed December 4. Update with
// assessor.Windows.
func TestAssessorSentence(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 15, 0, 0, 0, chicago) }
	tests := []struct {
		township string
		now      time.Time
		want     string
	}{
		{"Bloom", at(time.December, 6), "Bloom Township is open for appeals at the Cook County Assessor, a separate office from the Board of Review, until December 17, 2026 (12 days left)."},
		{"Bloom", at(time.December, 18), ""},
		{"Bloom", at(time.November, 2), ""},
		{"Rich", at(time.December, 6), ""},
	}
	for _, tt := range tests {
		if got := assessorSentence(i18n.En, tt.township, tt.now); got != tt.want {
			t.Errorf("assessorSentence(%s, %s) = %q; want %q", tt.township, tt.now.Format(time.DateOnly), got, tt.want)
		}
	}
}
