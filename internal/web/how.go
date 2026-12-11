package web

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/web/views"
)

// loadHow builds How it works' figures from the same rules and embedded
// backtest as /methodology, as numbers the page writes in its language.
func loadHow() (views.HowFigures, error) {
	h, err := buildHow(methodologyJSON, comps.DefaultParams(), comps.CurrentThresholds())
	if err != nil {
		return h, fmt.Errorf("how it works: %w", err)
	}
	return h, nil
}

func buildHow(raw []byte, p comps.Params, t comps.Thresholds) (views.HowFigures, error) {
	var f methodFigures
	if err := json.Unmarshal(raw, &f); err != nil {
		return views.HowFigures{}, fmt.Errorf("methodology.json: %w", err)
	}
	if len(p.Steps) == 0 || len(f.TuningYears) != 2 || len(f.Groups) != 5 {
		return views.HowFigures{}, errors.New("methodology.json: unexpected shape")
	}
	if views.ShareKey(t.StrongShare) == "" || views.ShareKey(t.LowShare) == "" {
		return views.HowFigures{}, fmt.Errorf("no words for a share of %v or %v", t.StrongShare, t.LowShare)
	}
	return views.HowFigures{
		SizeTol: p.Steps[0].SFTolerance, AgeTol: p.Steps[0].AgeTol,
		MaxComps: p.MaxComps, MinComparable: t.MinComparable,
		TuningYears: [2]int{f.TuningYears[0], f.TuningYears[1]}, TuningAppeals: f.TuningPINs,
		HoldoutYear: f.HoldoutYear, HoldoutAppeals: f.HoldoutPINs,
		InLine: t.InLine, StrongShare: t.StrongShare, LowShare: t.LowShare,
		AboveRate: f.Groups[0].ProSeWin / 100, BelowRate: f.Groups[4].ProSeWin / 100,
	}, nil
}
