package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const repoRoot = "../.."

// TestCommittedFiguresCurrent fails when internal/web/methodology.json, which
// the /methodology page shows, no longer matches the committed backtest
// outputs: a re-run committed without regenerating it, or a hand edit.
func TestCommittedFiguresCurrent(t *testing.T) {
	if err := run(repoRoot, true); err != nil {
		t.Fatal(err)
	}
}

// TestLoadReadsTheRightRows pins a figure from each table, read by hand from
// the outputs, so a parser that picks the wrong row or column fails here
// rather than regenerating a wrong JSON that then checks as current.
func TestLoadReadsTheRightRows(t *testing.T) {
	f, err := load(repoRoot, sources)
	if err != nil {
		t.Fatal(err)
	}
	g0, g4 := f.Groups[0], f.Groups[4]
	checks := []struct {
		name      string
		got, want float64
	}{
		{"holdout PIN-years", float64(f.HoldoutPINs), 219816},
		{"tuning PIN-years", float64(f.TuningPINs), 368881},
		{"group 0 pro se n", float64(g0.ProSeN), 13393},
		{"group 0 pro se win", g0.ProSeWin, 92.3},
		{"group 0 attorney win", g0.AttorneyWin, 82.3},
		{"group 0 tuning win", g0.TuningProSeWin, 93.0},
		{"group 4 pro se win", g4.ProSeWin, 24.2},
		{"group 4 tuning win", g4.TuningProSeWin, 19.5},
		{"group 4 attorney n", float64(g4.AttorneyN), 43913},
		{"offered", float64(f.Offered.OfferedN), 13365 + 13005},
		{"pro se appeals", float64(f.Offered.ProSeN), 13365 + 13005 + 41763},
		{"pro se AUC", f.AUC[0].Rank, 0.8188},
		{"pro se AUC low", f.AUC[0].RankLow, 0.8134},
		{"pro se AUC high", f.AUC[0].RankHigh, 0.8243},
		{"pro se n", float64(f.AUC[0].N), 68092},
		{"pro se AUC, today's records", f.AUC[0].Latest, 0.8166},
		{"pro se previous AUC", f.AUC[0].Previous, 0.7889},
		{"pro se gain low", f.AUC[0].GainLow, 0.0250},
		{"pro se gain high", f.AUC[0].GainHigh, 0.0304},
		{"pro se tuning AUC", f.AUC[0].TuningRank, 0.8344},
		{"attorney AUC", f.AUC[1].Rank, 0.7800},
		{"attorney AUC, today's records", f.AUC[1].Latest, 0.7773},
		{"attorney previous AUC", f.AUC[1].Previous, 0.7514},
		{"flag base tuning", f.FlagBase[0], 58.7},
		{"flag base holdout", f.FlagBase[1], 60.5},
		{"bldg_sf lift tuning", f.Flags[0].Tuning.Lift, 0.96},
		{"bldg_sf lift holdout", f.Flags[0].Holdout.Lift, 0.93},
		{"bldg_sf flagged holdout", float64(f.Flags[0].Holdout.Flagged), 1859},
		{"land lift tuning", f.Flags[4].Tuning.Lift, 0.55},
		{"land lift holdout", f.Flags[4].Holdout.Lift, 0.69},
		{"land flagged rate holdout", f.Flags[4].Holdout.FlaggedRate, 41.7},
		{"air flagged holdout", float64(f.Flags[7].Holdout.Flagged), 1645},
		{"air lift holdout", f.Flags[7].Holdout.Lift, 1.16},
		{"baths lift tuning", f.Flags[5].Tuning.Lift, 1.16},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if f.Flags[0].Key != "bldg_sf" || f.Flags[4].Key != "land" {
		t.Errorf("flag order %q … %q", f.Flags[0].Key, f.Flags[4].Key)
	}
}

// TestLoadRejectsDisagreement: the backtest and the holdout comparison must
// report the same AUC on the holdout year's records, and that comparison and
// 2026-11-26's the same on today's records, or nothing is written.
func TestLoadRejectsDisagreement(t *testing.T) {
	tests := []struct{ file, from, to string }{
		{sources.HoldoutAUC, "| shipped rule, 2025 records (honest baseline) | baseline | 0.8188", "| shipped rule, 2025 records (honest baseline) | baseline | 0.8189"},
		{sources.PreviousAUC, "| F1_w4_wsf1_bsmt0_k30_pctile_gap | 0.8166", "| F1_w4_wsf1_bsmt0_k30_pctile_gap | 0.8167"},
	}
	for _, tt := range tests {
		dir := t.TempDir()
		for _, p := range []string{sources.HoldoutBacktest, sources.TuningBacktest, sources.HoldoutAUC, sources.PreviousAUC, sources.FlagsTuning, sources.FlagsHoldout} {
			b, err := os.ReadFile(filepath.Join(repoRoot, p))
			if err != nil {
				t.Fatal(err)
			}
			if p == tt.file {
				if !strings.Contains(string(b), tt.from) {
					t.Fatalf("%s has no %q", p, tt.from)
				}
				b = []byte(strings.Replace(string(b), tt.from, tt.to, 1))
			}
			if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, p), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want := tt.to[len(tt.to)-6:]
		if _, err := load(dir, sources); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s changed to %s: err %v, want one naming %s", tt.file, want, err, want)
		}
	}
}
