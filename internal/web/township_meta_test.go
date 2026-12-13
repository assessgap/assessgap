package web

import (
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/i18n"
)

// TestTownshipMeta pins what a search result or link preview says about a
// township's deadline (growth plan §5 item 2), in every state, from
// bor.Schedule: Hyde Park's 2026 window is November 9 – December 8, evidence
// due December 18; Lake's is December 1–30; Jefferson's isn't posted.
func TestTownshipMeta(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 15, 0, 0, 0, chicago) }
	tests := []struct {
		town        string
		now         time.Time
		title, lead string
	}{
		{"Hyde Park", at(time.November, 24),
			"Hyde Park Township (Cook Co.) appeal deadline: Dec 8, 2026",
			"Hyde Park Township, Cook County, is open for Board of Review appeals until December 8, 2026. Evidence is due December 18, 2026."},
		{"Hyde Park", at(time.November, 8),
			"Hyde Park Township (Cook Co.) appeals: Nov 9 to Dec 8, 2026",
			"Hyde Park Township, Cook County, opens for Board of Review appeals on November 9, 2026. The last day to file is December 8, 2026."},
		// Closed, evidence still ahead through its day (#187), then not.
		{"Hyde Park", at(time.December, 9),
			"Hyde Park Township (Cook County) appeals closed Dec 8, 2026",
			"Hyde Park Township, Cook County: the Board of Review's 2026 appeal window closed on December 8, 2026. If you filed before it closed, evidence is due by December 18, 2026."},
		{"Hyde Park", at(time.December, 18),
			"Hyde Park Township (Cook County) appeals closed Dec 8, 2026",
			"Hyde Park Township, Cook County: the Board of Review's 2026 appeal window closed on December 8, 2026. If you filed before it closed, evidence is due by December 18, 2026."},
		{"Hyde Park", at(time.December, 19),
			"Hyde Park Township (Cook County) appeals closed Dec 8, 2026",
			"Hyde Park Township, Cook County: the Board of Review's 2026 appeal window closed on December 8, 2026."},
		{"Jefferson", at(time.November, 24),
			"Jefferson Township (Cook County) appeal dates not posted yet",
			"The Cook County Board of Review hasn't posted Jefferson Township's 2026 appeal dates yet (checked " + longISODate(compiledDates.bor) + "). You can pre-register with the Board now."},
		// Only the Assessor is open (South Chicago's 2026 window runs to
		// December 15): its last day leads, with no day count.
		{"South Chicago", at(time.December, 8),
			"South Chicago Twp (Cook Co.) Assessor deadline Dec 15, 2026",
			"South Chicago Township, Cook County, is open for appeals at the Cook County Assessor until December 15, 2026. The Cook County Board of Review hasn't posted South Chicago Township's 2026 appeal dates yet (checked " + longISODate(compiledDates.bor) + "). You can pre-register with the Board now."},
	}
	for _, tt := range tests {
		title, desc, lead := townshipMeta(i18n.En, tt.town, tt.now, compiledDates)
		if title != tt.title || lead != tt.lead {
			t.Errorf("%s on %s:\n title %q\n  want %q\n lead %q\n  want %q", tt.town, tt.now.Format(time.DateOnly), title, tt.title, lead, tt.lead)
		}
		if !strings.Contains(desc, "Cook County") || strings.Contains(desc, "left") {
			t.Errorf("%s: description %q lacks Cook County, or counts days", tt.town, desc)
		}
	}

	leads := []struct {
		now  time.Time
		want string
	}{
		{at(time.December, 8), "As of December 8, 2026, open for Cook County Board of Review appeals: Barrington, Bremen, Calumet, Hyde Park, Lake, Lemont, Leyden, Proviso, Wheeling and Worth. The next last day to file is December 8, 2026."},
		{at(time.November, 7), "As of November 7, 2026, no Cook County township is open for Board of Review appeals. The next opens on November 9, 2026. The Board hasn't posted dates for 11 of the 38 yet."},
		{at(time.December, 31), "As of December 31, 2026, no Cook County township is open for Board of Review appeals. The Board hasn't posted dates for 11 of the 38 yet."},
	}
	for _, tt := range leads {
		if got := townshipsLead(i18n.En, tt.now); got != tt.want {
			t.Errorf("townshipsLead(%s) = %q; want %q", tt.now.Format(time.DateOnly), got, tt.want)
		}
	}
}
