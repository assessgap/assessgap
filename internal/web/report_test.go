package web

import (
	"math"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// TestSubjectRateOneRounding: a subject rate on a half cent must print the
// same in the headline, its comparison row and the chart. 19,305 / 1,000 sq ft =
// $19.305, which %.2f prints as $19.30 (binary 19.305 is just below the half);
// Stats carries it already at the cent, half away from zero: $19.31.
func TestSubjectRateOneRounding(t *testing.T) {
	s := comps.Home{PIN: "13331030130000", Class: "203", AV: 25305, BldgAV: 19305, LandAV: 6000,
		BldgAVPerSF: 19.305, BldgSF: 1000, NumCards: 1, HasSplit: true}
	r := &comps.Report{PIN: s.PIN, Year: 2026, AVStage: "mailed", Class: "203", Subject: &s,
		Stats: &comps.Stats{NumComps: 3, SubjectBldgAVPerSF: 19.31, MedianBldgAVPerSF: 18, PctAboveMedian: 0.0725}}
	for i := range 3 {
		r.Comps = append(r.Comps, comps.Comp{Home: comps.Home{PIN: string(rune('a' + i)), BldgSF: 1000, BldgAVPerSF: 18}})
	}
	v := toView(i18n.En, r, "")
	if v.SubjectBldgAVPerSF != "$19.30/sq ft" || v.Subject.PerSF != "$19.30" || v.Chart.SubjectLbl != "Your home $19.30/sq ft" {
		t.Errorf("subject rate: headline %q, row %q, chart %q; want $19.30 in all three",
			v.SubjectBldgAVPerSF, v.Subject.PerSF, v.Chart.SubjectLbl)
	}
}

// TestChartIdenticalValues covers the degenerate chart where every home has
// the same AV per sq ft: the range is padded to $24–$26 instead of dividing
// by zero, and 20 dots at one x stack into at most chartRows rows.
func TestChartIdenticalValues(t *testing.T) {
	s := comps.Home{PIN: "S", BldgAVPerSF: 25}
	var cs []comps.Comp
	for i := range 20 {
		cs = append(cs, comps.Comp{Home: comps.Home{PIN: string(rune('a' + i)), BldgAVPerSF: 25}})
	}
	tests := []struct {
		name  string
		l     views.ChartLayout
		x     float64 // Left + (25−24)/(26−24) × (Right − Left)
		ticks int     // $0.50 steps wide, $1 narrow
	}{
		{"wide", wideChart, 500, 5},
		{"narrow", narrowChart, 180, 3},
	}
	for _, tt := range tests {
		ch := newChart(i18n.En, s, cs, nil, 25, 0, false, tt.l)
		if ch.SubjectX != tt.x || ch.MedianX != tt.x || len(ch.Dots) != 20 || len(ch.Ticks) != tt.ticks {
			t.Errorf("%s: subject x %v, median x %v, %d dots, %d ticks; want x %v, 20 dots, %d ticks",
				tt.name, ch.SubjectX, ch.MedianX, len(ch.Dots), len(ch.Ticks), tt.x, tt.ticks)
		}
		for _, d := range ch.Dots {
			if d.X != tt.x || d.Y < tt.l.Top || d.Y > tt.l.Base {
				t.Errorf("%s: dot at (%v, %v), want x %v inside the plot", tt.name, d.X, d.Y, tt.x)
			}
		}
	}
}

// TestPlaceMedianLabel: the median's label stays clear of the gap label and
// of the home's dashed line (#210). Narrow layout: font 12, so pad 6, the
// label above the bracket at y 50 − 7.2 = 42.8 and under it at 50 + 14.4 =
// 64.4; "Median $64.52/sq ft" is 19 runes × 6.6 = 125.4 wide. Wide layout:
// font 20, pad 10, under the bracket at 58 + 24 = 82, its text from y 67 to
// 87, which dot rows 3 (y 85) and 4 (y 72), radius 6, reach; the label is
// 19 × 11 = 209 wide.
func TestPlaceMedianLabel(t *testing.T) {
	rows34 := []views.Dot{{X: 200, Y: 85}, {X: 450, Y: 72}}
	tests := []struct {
		name                          string
		l                             views.ChartLayout
		mw                            float64
		dots                          []views.Dot
		median, subject, gapLo, gapHi float64
		wantX, wantY                  float64
		wantAnchor                    string
	}{
		// Small gap, wide: away from the home under the bracket, 81 to 290.
		{"wide layout, small gap", wideChart, 209, nil, 300, 380, 240, 440, 290, 82, "end"},
		// A row-3 dot at x 194 to 206 under that spot: past the home's
		// line instead, 390 to 599.
		{"wide layout, a dot under the label", wideChart, 209, rows34[:1], 300, 380, 240, 440, 390, 82, "start"},
		// A row-4 dot at 444 to 456 there too: no clear spot, so the
		// first that fits.
		{"wide layout, dots under every spot", wideChart, 209, rows34, 300, 380, 240, 440, 290, 82, "end"},
		// Cook 13331030130000: room left of the median, clear of the gap
		// label (ends at 136.6, before 162.7 − 6).
		{"wide gap, room away from the home", narrowChart, 125.4, nil, 142.6, 321.4, 162.7, 301.3, 136.6, 42.8, "end"},
		// Median near the left edge (54 − 125.4 < 0): between the lines,
		// 66 to 191.4, clear of the home's line at 300.
		{"wide gap, no room away", narrowChart, 125.4, nil, 60, 300, 110.7, 249.3, 66, 64.4, "start"},
		// Lake 0207401105 ($4.53 gap): the gap label (146.2 to 284.8) blocks
		// the left above the bracket, and between the lines (203.5 to 328.9)
		// would cross the home's line at 233.5; so under the bracket, left.
		{"small gap", narrowChart, 125.4, nil, 197.5, 233.5, 146.2, 284.8, 191.5, 64.4, "end"},
		{"small gap, home left of the median", narrowChart, 125.4, nil, 200, 170, 115.7, 254.3, 206, 64.4, "start"},
		// No room left of the median at all: past the home's line, 76 to 201.4.
		{"small gap at the left edge", narrowChart, 125.4, nil, 40, 70, 16, 154.6, 76, 64.4, "start"},
	}
	for _, tt := range tests {
		x, y, a := placeMedianLabel(tt.l, tt.median, tt.subject, tt.gapLo, tt.gapHi, tt.mw, tt.dots)
		if math.Abs(x-tt.wantX) > 0.01 || math.Abs(y-tt.wantY) > 0.01 || a != tt.wantAnchor {
			t.Errorf("%s: label at (%.1f, %.1f) %s, want (%.1f, %.1f) %s", tt.name, x, y, a, tt.wantX, tt.wantY, tt.wantAnchor)
		}
	}
}

// TestChartDotClearOfHome: a similar home at about the home's rate is drawn
// a row up, not under the home's marker on the axis (#210). Narrow layout,
// $20–$30 padded by $0.80: x = 16 + (v − 19.2) / 11.6 × 328; rows at
// y 140 − 10 = 130 and 130 − 11 = 119.
func TestChartDotClearOfHome(t *testing.T) {
	s := comps.Home{PIN: "S", BldgAVPerSF: 25}
	cs := []comps.Comp{
		{Home: comps.Home{PIN: "a", BldgAVPerSF: 25.1}}, // 0.9 from the home's x
		{Home: comps.Home{PIN: "b", BldgAVPerSF: 20}},
		{Home: comps.Home{PIN: "c", BldgAVPerSF: 30}},
	}
	ch := newChart(i18n.En, s, cs, nil, 25, 0, false, narrowChart)
	want := []float64{119, 130, 130}
	for i, d := range ch.Dots {
		if d.Y != want[i] {
			t.Errorf("dot %s: y %v, want %v", cs[i].PIN, d.Y, want[i])
		}
	}
}

// TestChartGapOnlyAboveInLine: the chart's measuring bracket marks a gap
// only when the home is above the median by more than the ±1% the page
// calls "about the same". The web goldens leave the chart out.
func TestChartGapOnlyAboveInLine(t *testing.T) {
	tests := []struct {
		pct float64
		gap bool
	}{
		{0.0725, true},
		{0.0101, true},
		{0.0084, false}, // in line: the headline says about the same
		{-0.05, false},  // below the median
	}
	for _, tt := range tests {
		s := comps.Home{PIN: "S", BldgSF: 1000, BldgAVPerSF: 18 * (1 + tt.pct)}
		r := &comps.Report{PIN: s.PIN, Year: 2026, Class: "203", Subject: &s,
			Stats: &comps.Stats{NumComps: 3, MedianBldgAVPerSF: 18, PctAboveMedian: tt.pct}}
		for i := range 3 {
			r.Comps = append(r.Comps, comps.Comp{Home: comps.Home{PIN: string(rune('a' + i)), BldgSF: 1000, BldgAVPerSF: 18}})
		}
		if v := toView(i18n.En, r, ""); v.Chart.Gap != tt.gap || v.ChartNarrow.Gap != tt.gap {
			t.Errorf("%+.2f%% above the median: chart gap %v (narrow %v), want %v", 100*tt.pct, v.Chart.Gap, v.ChartNarrow.Gap, tt.gap)
		}
	}
}
