package web

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/golden"
)

// TestGoldenMethodology compares the /methodology page's data with
// testdata/golden/web/methodology.txt, so a change to the rules in comps or
// to the backtest figures shows up as a field diff.
func TestGoldenMethodology(t *testing.T) {
	m, err := loadMethodology()
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	got, err := golden.Flatten(b)
	if err != nil {
		t.Fatal(err)
	}
	header := "Methodology page data (web.buildMethodology): comps' rules and internal/web/methodology.json" +
		"\nRegenerate deliberately: go test ./internal/golden ./internal/web -run Golden -update"
	golden.CheckFields(t, "web/methodology.txt", "methodology", header, got)
}

// TestMethodologyPageShowsResults reads the embedded results file on its own
// and checks the served pages state each figure as it is there, so the pages
// can't quote a figure the results don't hold. (tools/methodfigs' test ties
// the file to the committed backtest outputs.)
func TestMethodologyPageShowsResults(t *testing.T) {
	var f methodFigures
	if err := json.Unmarshal(methodologyJSON, &f); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t)
	text := func(path string) string {
		status, _, body := get(t, ts.URL+path)
		if status != 200 {
			t.Fatalf("%s: status %d", path, status)
		}
		s := regexp.MustCompile(`(?s)<[^>]*>`).ReplaceAllString(string(body), " ")
		return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
	}
	page, how := text("/methodology"), text("/how-it-works")

	want := []string{format.Num(float64(f.HoldoutPINs)), format.Num(float64(f.TuningPINs)),
		format.Num(float64(f.Offered.OfferedN)) + " of " + format.Num(float64(f.Offered.ProSeN))}
	for _, a := range f.AUC {
		want = append(want, fmt.Sprintf("%.3f", a.Rank), fmt.Sprintf("%.3f", a.RankLow), fmt.Sprintf("%.3f", a.RankHigh),
			fmt.Sprintf("%.3f", a.Latest), fmt.Sprintf("%.3f", a.Previous), format.Num(float64(a.N)))
	}
	// Each table row's cells, in order, so a figure typed into one table
	// can't hide behind the same figure in the other.
	total := 0
	for _, g := range f.Groups {
		total += g.ProSeN
	}
	for _, g := range f.Groups {
		want = append(want,
			fmt.Sprintf("%s %.1f%% %.1f%%", format.Num(float64(g.ProSeN)), 100*float64(g.ProSeN)/float64(total), g.ProSeWin),
			fmt.Sprintf("%.1f%% %.1f%% of %s %.1f%%", g.ProSeWin, g.AttorneyWin, format.Num(float64(g.AttorneyN)), g.TuningProSeWin))
	}
	for _, fl := range f.Flags {
		for _, r := range []flagResult{fl.Tuning, fl.Holdout} {
			want = append(want, format.Num(float64(r.Flagged))+" flagged")
			if fl.Tuning.Flagged >= flagMinN && fl.Holdout.Flagged >= flagMinN {
				want = append(want, fmt.Sprintf("%.2f", r.Lift), fmt.Sprintf("%.1f%%", r.FlaggedRate))
			}
		}
	}
	for _, w := range want {
		if !strings.Contains(page, w) {
			t.Errorf("/methodology doesn't state %q from methodology.json", w)
		}
	}
	// The lifts of the two common checks, read by hand from the 2026-11-30
	// tables, in the sentence form the page uses.
	for _, w := range []string{"Lift 0.96 in 2023–24", "0.93 in 2025", "Lift 0.55 in 2023–24", "0.69 in 2025"} {
		if !strings.Contains(page, w) {
			t.Errorf("/methodology doesn't say %q", w)
		}
	}
	first, last := f.Groups[0], f.Groups[len(f.Groups)-1]
	for _, w := range []string{format.Num(float64(f.HoldoutPINs)), fmt.Sprintf("about %.0f%%", first.ProSeWin), fmt.Sprintf("about %.0f%%", last.ProSeWin)} {
		if !strings.Contains(how, w) {
			t.Errorf("/how-it-works doesn't state %q from methodology.json", w)
		}
	}
}

// TestMethodologyCommandsOnOwnLines: copying a "Check it yourself" block
// into a terminal runs each command, not one long broken one (#107).
func TestMethodologyCommandsOnOwnLines(t *testing.T) {
	ts := newTestServer(t)
	_, _, body := get(t, ts.URL+"/methodology")
	blocks := regexp.MustCompile(`(?s)<code>([^<]*go run[^<]*)</code>`).FindAllStringSubmatch(string(body), -1)
	if len(blocks) < 2 {
		t.Fatalf("found %d command blocks, want 2", len(blocks))
	}
	for _, b := range blocks {
		for i, line := range strings.Split(b[1], "\n") {
			if !strings.HasPrefix(line, "go run ") || strings.Count(line, "go run") != 1 {
				t.Errorf("command block line %d is %q, want one command starting at the line's start", i+1, line)
			}
		}
	}
}

// TestBuildMethodologyRejects: the page refuses to describe rules it wasn't
// written for, rather than showing old figures under new thresholds.
func TestBuildMethodologyRejects(t *testing.T) {
	tests := []struct {
		name   string
		change func(*comps.Params, *comps.Thresholds)
		want   string
	}{
		{"top group at half", func(_ *comps.Params, th *comps.Thresholds) { th.StrongShare = 0.5 }, "rerun the backtest"},
		{"in line at 2%", func(_ *comps.Params, th *comps.Thresholds) { th.InLine = 0.02 }, "rerun the backtest"},
		{"basement penalty", func(p *comps.Params, _ *comps.Thresholds) { p.WBasement = 0.5 }, "doesn't describe"},
		{"distance limit", func(p *comps.Params, _ *comps.Thresholds) { p.MaxMiles = 0.5 }, "doesn't describe"},
		{"lopsided size check", func(_ *comps.Params, th *comps.Thresholds) { th.SFLow = 0.5 }, "symmetric"},
	}
	for _, tt := range tests {
		p, th := comps.DefaultParams(), comps.CurrentThresholds()
		tt.change(&p, &th)
		_, err := buildMethodology(methodologyJSON, p, th)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err %v, want one containing %q", tt.name, err, tt.want)
		}
	}
	if _, err := buildMethodology(methodologyJSON, comps.DefaultParams(), comps.CurrentThresholds()); err != nil {
		t.Errorf("today's rules: %v", err)
	}
}
