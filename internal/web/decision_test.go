package web

import (
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
)

// TestDecisionDates pins the Board's posted decision and re-review closing
// dates on township pages and step 5 (growth plan §5 item 5), from
// ResultsDates_26.pdf (Rev. 12/2/2026): Evanston (group 1) decided October 26,
// 2026, re-review closing October 28; Lake View (group 2) December 2 and 4;
// Hyde Park (group 4, closed December 8) has none posted; Lake is still open.
func TestDecisionDates(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.December, 10, 15, 0, 0, 0, chicago)
	tests := []struct {
		town               string
		decision, rereview string
		sentence           string
	}{
		{"Evanston", "October 26, 2026", "October 28, 2026",
			"For the 2026 session, the Board posted October 26, 2026 as Evanston Township's decision date and October 28, 2026 as its re-review closing date."},
		{"Lake View", "December 2, 2026", "December 4, 2026",
			"For the 2026 session, the Board posted December 2, 2026 as Lake View Township's decision date and December 4, 2026 as its re-review closing date."},
		{"Hyde Park", "", "",
			"The Board hasn't posted a decision date for Hyde Park Township's 2026 session yet. It decides 8–16 weeks after a township closes."},
		{"Lake", "", "", ""},
	}
	for _, tt := range tests {
		w := townshipWindow(i18n.En, tt.town, now)
		if w.Decision != tt.decision || w.ReReviewClose != tt.rereview {
			t.Errorf("%s: window decision %q, re-review %q; want %q, %q", tt.town, w.Decision, w.ReReviewClose, tt.decision, tt.rereview)
		}
		if got := decisionSentence(i18n.En, bor.StatusOf(tt.town, now)); got != tt.sentence {
			t.Errorf("%s: decisionSentence = %q; want %q", tt.town, got, tt.sentence)
		}
	}
}
