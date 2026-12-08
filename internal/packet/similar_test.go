package packet

import (
	"fmt"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
)

// TestSpan pins where the subject sits among its most similar homes, and
// that only the first MostSimilar comps count: a home further down the
// similarity order never sets the range. Rates compare as printed, so a
// subject at $19.304 is "within" a top of $19.30, not above it.
func TestSpan(t *testing.T) {
	report := func(subject float64, rates ...float64) *comps.Report {
		s := comps.Home{PIN: "13331030130000", BldgAVPerSF: subject}
		r := &comps.Report{Subject: &s}
		for i, v := range rates {
			r.Comps = append(r.Comps, comps.Comp{Home: comps.Home{PIN: fmt.Sprintf("1333103%03d0000", i), BldgAVPerSF: v}})
		}
		return r
	}
	tests := []struct {
		name     string
		r        *comps.Report
		page2    string
		page1End string
	}{
		{"above, a 4th home ignored", report(20, 10, 12, 19, 25),
			"The 3 most similar homes have buildings assessed from $10.00 to $19.00 per square foot. At $20.00, the property is above that range, 5.3% above the highest of them.",
			"the property is above that range."},
		{"within", report(14, 10, 12, 19, 11, 15, 18),
			"The 3 most similar homes have buildings assessed from $10.00 to $19.00 per square foot. At $14.00, the property is within that range, not above it: 2 of the 3 are assessed lower per square foot.",
			"the property is within, not above, that range."},
		{"equal to the top, to the cent", report(19.304, 10, 19.30, 12),
			"The 3 most similar homes have buildings assessed from $10.00 to $19.30 per square foot. At $19.30, the property is within that range, not above it: 2 of the 3 are assessed lower per square foot.",
			"the property is within, not above, that range."},
		{"below", report(9, 10, 12, 19),
			"The 3 most similar homes have buildings assessed from $10.00 to $19.00 per square foot. At $9.00, the property is below that range, not above it.",
			"the property is below, not above, that range."},
	}
	for _, tc := range tests {
		s := spanOf(tc.r)
		if got := s.sentence(); got != tc.page2 {
			t.Errorf("%s: page 2\n got %q\nwant %q", tc.name, got, tc.page2)
		}
		if got := s.short(); len(got) < len(tc.page1End) || got[len(got)-len(tc.page1End):] != tc.page1End {
			t.Errorf("%s: page 1 %q, want it to end %q", tc.name, got, tc.page1End)
		}
	}
	if got := vsSubject(comps.Home{BldgAVPerSF: 19.304}, comps.Home{BldgAVPerSF: 19.30}); got != "Same" {
		t.Errorf("vsSubject at the same printed cent = %q, want Same", got)
	}
}
