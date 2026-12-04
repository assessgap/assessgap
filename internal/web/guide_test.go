package web

import (
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/web/views"
)

// TestGuide pins the report's next steps where a mistake would send a
// homeowner the wrong way: the date to file by, the evidence date, the PDF
// only for homes that have one, and the email form only while the township
// isn't open. Hyde Park's 2026 window is November 9 – December 8, evidence
// due December 18; Jefferson's dates aren't posted. Update with bor.Schedule.
func TestGuide(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 15, 0, 0, 0, chicago) }
	above := views.ReportData{PIN: "1", PINFmt: "01-…", Verdict: "strong",
		Window: views.Window{TownshipURL: "/townships/hyde-park"}}
	below := above
	below.Verdict = "weak"
	condo := views.ReportData{PIN: "2", Unsupported: "Condominium units (class 299) are not supported yet.", IsCondo: true}
	tests := []struct {
		name     string
		v        views.ReportData
		township string
		now      time.Time
		has      []string // each in some step's title, text or link
		hasNot   []string // in none
		notify   bool     // some step carries the email form
	}{
		{"above, open: file by the close, evidence by its date", above, "Hyde Park", at(time.November, 24),
			[]string{"by December 8, 2026", "by December 18, 2026", "/check/1/report.pdf", bor.PortalURL, "Property Over-Assessed"},
			[]string{"pre-register"}, false},
		{"above, upcoming: both dates", above, "Hyde Park", at(time.November, 8),
			[]string{"November 9", "December 8, 2026", "December 18, 2026", "/check/1/report.pdf"}, nil, true},
		{"above, closed: no filing date to meet", above, "Hyde Park", at(time.December, 9),
			[]string{"closed on December 8, 2026"}, []string{bor.PortalURL, "File at the Board"}, true},
		{"above, not posted: pre-register", above, "Jefferson", at(time.November, 24),
			[]string{"pre-register", "/check/1/report.pdf"}, []string{"File at the Board"}, true},
		{"below, open: no PDF, no deadline push", below, "Hyde Park", at(time.November, 24),
			[]string{"#on-file", "If you decide to file"}, []string{"report.pdf", bor.PortalURL}, false},
		{"condo: no PDF, condo form", condo, "Jefferson", at(time.November, 24),
			[]string{"Board Rule 1"}, []string{"report.pdf", "#on-file"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := guide(tt.v, false, bor.StatusOf(tt.township, tt.now))
			var all strings.Builder
			notify := false
			for _, s := range g.Steps {
				all.WriteString(s.Title + "\n" + s.Text + "\n" + s.LinkURL + "\n")
				notify = notify || s.Notify != ""
			}
			text := all.String()
			for _, h := range tt.has {
				if !strings.Contains(text, h) {
					t.Errorf("steps lack %q:\n%s", h, text)
				}
			}
			for _, h := range tt.hasNot {
				if strings.Contains(text, h) {
					t.Errorf("steps have %q:\n%s", h, text)
				}
			}
			if notify != tt.notify {
				t.Errorf("email form = %v, want %v", notify, tt.notify)
			}
		})
	}

	// A bill missing the homeowner exemption leads the steps of a home
	// without an evidence report.
	below.Exemptions = &views.Exemptions{Years: "2022–2025", Missing: 2}
	g := guide(below, false, bor.StatusOf("Jefferson", at(time.November, 24)))
	if first := g.Steps[0]; first.LinkURL != "#exemptions" || !strings.Contains(first.Text, "2 tax bills") {
		t.Errorf("first step = %q (%s), want the 2 missing exemptions", first.Title, first.LinkURL)
	}
}
