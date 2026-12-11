package views

import (
	"context"
	"strconv"
	"time"

	"github.com/assessgap/assessgap/internal/i18n"
)

// HowFigures are the rules and backtest figures How it works quotes, as
// numbers, so the page writes them in its own language. Package web builds
// them from the same rules and methodology.json as /methodology.
type HowFigures struct {
	SizeTol        float64 // the first search step's size range: 0.25 is ±25%
	AgeTol         int     // its age range in years
	MaxComps       int
	MinComparable  int
	TuningYears    [2]int
	TuningAppeals  int
	HoldoutYear    int
	HoldoutAppeals int
	InLine         float64 // 0.01: the band around the median
	StrongShare    float64 // 0.75: "higher than at least three quarters of them"
	LowShare       float64
	AboveRate      float64 // 0.922: self-filed reduction rate, the top group
	BelowRate      float64 // the bottom group's
}

// ShareKey is the catalog key that words a share of the similar homes, or
// "" for one the page has no words for.
func ShareKey(x float64) string {
	switch x {
	case 0.75:
		return "pages.how.share.three_quarters"
	case 0.25:
		return "pages.how.share.a_quarter"
	case 0.5:
		return "pages.how.share.half"
	}
	return ""
}

// howTestedArgs are the backtest paragraph's slots.
func howTestedArgs(ctx context.Context, h HowFigures) []i18n.Arg {
	l := lang(ctx)
	return []i18n.Arg{
		i18n.A("tuning_appeals", i18n.Num(l, float64(h.TuningAppeals))),
		i18n.A("tuning_years", T(ctx, "pages.how.years", i18n.A("first", strconv.Itoa(h.TuningYears[0])), i18n.A("second", strconv.Itoa(h.TuningYears[1])))),
		i18n.A("holdout_appeals", i18n.Num(l, float64(h.HoldoutAppeals))),
		i18n.A("holdout_year", strconv.Itoa(h.HoldoutYear)),
		i18n.A("in_line", i18n.Pct(l, h.InLine)),
		i18n.A("strong_share", T(ctx, ShareKey(h.StrongShare))),
		i18n.A("low_share", T(ctx, ShareKey(h.LowShare))),
		i18n.A("above_rate", i18n.Pct(l, h.AboveRate)),
		i18n.A("below_rate", i18n.Pct(l, h.BelowRate)),
		i18n.A("past", T(ctx, "frame.past_results")),
	}
}

// termsUpdated and privacyUpdated are when those pages last changed.
var (
	termsUpdated   = time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	privacyUpdated = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
)
