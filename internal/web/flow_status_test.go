package web

import (
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/i18n"
)

// TestStandStatus pins step 1's township status (launch gate 1) in every
// state, from bor.Schedule alone: Hyde Park's 2026 window is November 9 –
// December 8; Jefferson's dates aren't posted. A window that isn't open links
// the one email form, on File it; a township we don't know says nothing.
func TestStandStatus(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 15, 0, 0, 0, chicago) }
	condo := func(town string) *comps.Report {
		return &comps.Report{PIN: "2", Township: town, Class: "299", Unsupported: "We can't check condos yet."}
	}
	tests := []struct {
		town      string
		now       time.Time
		text, url string
	}{
		{"Hyde Park", at(time.November, 24), "Hyde Park Township is open for Board of Review appeals until December 8, 2026 (15 days left).", ""},
		{"Hyde Park", at(time.November, 8), "Hyde Park Township opens for Board of Review appeals on November 9, 2026 and closes on December 8, 2026.", "/il/cook/check/2/file"},
		{"Hyde Park", at(time.December, 9), "Hyde Park Township's 2026 Board of Review window closed on December 8, 2026.", "/il/cook/check/2/file"},
		{"Jefferson", at(time.November, 24), "The Board of Review hasn't posted Jefferson Township's dates yet.", "/il/cook/check/2/file"},
		{"Nowhere", at(time.November, 24), "", ""},
	}
	for _, tt := range tests {
		s := newFlow(i18n.En, condo(tt.town), tt.now, answers{}).stand()
		if s.Status.Text != tt.text || s.Status.LinkURL != tt.url {
			t.Errorf("%s on %s: status = %q → %q; want %q → %q", tt.town, tt.now.Format(time.DateOnly),
				s.Status.Text, s.Status.LinkURL, tt.text, tt.url)
		}
		if strings.Contains(s.Detail, "next on our list") {
			t.Errorf("%s: condo detail %q promises condo support", tt.town, s.Detail)
		}
	}
}
