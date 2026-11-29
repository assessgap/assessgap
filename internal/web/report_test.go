package web

import (
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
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
	v := toView(r)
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
		ch := newChart(s, cs, nil, 25, 0, false, tt.l)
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
		if v := toView(r); v.Chart.Gap != tt.gap || v.ChartNarrow.Gap != tt.gap {
			t.Errorf("%+.2f%% above the median: chart gap %v (narrow %v), want %v", 100*tt.pct, v.Chart.Gap, v.ChartNarrow.Gap, tt.gap)
		}
	}
}

// TestSmallSample: the "treat these rates as rough" caveat shows when the
// neighborhood has fewer than 20 self-filed appeals, or none. Every fixture
// neighborhood has 76 or more.
func TestSmallSample(t *testing.T) {
	tests := []struct {
		name  string
		stats []comps.NbhdStat
		small bool
	}{
		{"19 self-filed", []comps.NbhdStat{{ProSe: true, Appeals: 19}, {Appeals: 400}}, true},
		{"20 self-filed", []comps.NbhdStat{{ProSe: true, Appeals: 20}}, false},
		{"attorney appeals only", []comps.NbhdStat{{Appeals: 400}}, true},
	}
	for _, tt := range tests {
		v := toView(&comps.Report{PIN: "S", Year: 2026, NbhdAppeals: tt.stats})
		if v.SmallSample != tt.small {
			t.Errorf("%s: SmallSample = %v, want %v", tt.name, v.SmallSample, tt.small)
		}
	}
}
