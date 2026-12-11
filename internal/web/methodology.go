package web

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// methodologyJSON holds the backtest figures the /methodology page shows,
// generated from the committed outputs under docs/dev by
// "go run ./tools/methodfigs" (whose test fails if the two disagree).
//
//go:embed methodology.json
var methodologyJSON []byte

// repoURL is where the page sends readers to check the work.
const repoURL = "https://github.com/assessgap/assessgap"

// flagMinN is how many flagged self-filed appeals a please-verify check
// needs in each period before the page states its lift: at 100 the
// difference's 95% interval is still about ±10 points.
const flagMinN = 100

// methodFigures is the JSON written by tools/methodfigs (its Figures type).
type methodFigures struct {
	Sources struct {
		HoldoutBacktest string `json:"holdout_backtest"`
		TuningBacktest  string `json:"tuning_backtest"`
		HoldoutAUC      string `json:"holdout_auc"`
		PreviousAUC     string `json:"previous_auc"`
		FlagsTuning     string `json:"flags_tuning"`
		FlagsHoldout    string `json:"flags_holdout"`
	} `json:"sources"`
	TuningYears []int `json:"tuning_years"`
	HoldoutYear int   `json:"holdout_year"`
	TuningPINs  int   `json:"tuning_pin_years"`
	HoldoutPINs int   `json:"holdout_pin_years"`
	AUC         []struct {
		Filer      string  `json:"filer"`
		N          int     `json:"n"`
		Rank       float64 `json:"rank"`
		RankLow    float64 `json:"rank_ci_low"`
		RankHigh   float64 `json:"rank_ci_high"`
		Latest     float64 `json:"latest_records"`
		Previous   float64 `json:"previous"`
		GainLow    float64 `json:"gain_ci_low"`
		GainHigh   float64 `json:"gain_ci_high"`
		TuningN    int     `json:"tuning_n"`
		TuningRank float64 `json:"tuning_rank"`
	} `json:"auc"`
	Groups []struct {
		Label          string  `json:"label"`
		ProSeN         int     `json:"pro_se_n"`
		ProSeWin       float64 `json:"pro_se_win"`
		AttorneyN      int     `json:"attorney_n"`
		AttorneyWin    float64 `json:"attorney_win"`
		TuningProSeWin float64 `json:"tuning_pro_se_win"`
	} `json:"groups"`
	Offered struct {
		ProSeN   int `json:"pro_se_n"`
		OfferedN int `json:"offered_n"`
	} `json:"evidence_offered"`
	FlagBase [2]float64 `json:"flag_base_rate"`
	Flags    []struct {
		Key     string     `json:"key"`
		Tuning  flagResult `json:"tuning"`
		Holdout flagResult `json:"holdout"`
	} `json:"flags"`
}

type flagResult struct {
	Flagged     int     `json:"flagged"`
	FlaggedRate float64 `json:"flagged_rate"`
	OtherRate   float64 `json:"unflagged_rate"`
	Lift        float64 `json:"lift"`
}

// loadMethodology builds the page's data in English from the embedded
// figures and today's rules. New calls it once: both are fixed at build time.
func loadMethodology() (views.Methodology, error) {
	m, err := buildMethodology(methodologyJSON, comps.DefaultParams(), comps.CurrentThresholds())
	if err != nil {
		return m, fmt.Errorf("methodology page: %w", err)
	}
	return m, nil
}

// methods caches the page's data in each other language, built on first use
// from the same figures and rules as s.method (which New has checked).
var methods sync.Map // i18n.Lang → views.Methodology

// methodIn is the page's data in language l: s.method in English.
func (s *Server) methodIn(l i18n.Lang) views.Methodology {
	if l == i18n.En {
		return s.method
	}
	if m, ok := methods.Load(l); ok {
		return m.(views.Methodology)
	}
	m, err := buildMethodologyIn(l, methodologyJSON, comps.DefaultParams(), comps.CurrentThresholds())
	if err != nil {
		return s.method
	}
	methods.Store(l, m)
	return m
}

func buildMethodology(raw []byte, p comps.Params, t comps.Thresholds) (views.Methodology, error) {
	return buildMethodologyIn(i18n.En, raw, p, t)
}

// buildMethodologyIn is the page's data with its words and figures in
// language l. English figures are formatted exactly as before.
func buildMethodologyIn(l i18n.Lang, raw []byte, p comps.Params, t comps.Thresholds) (views.Methodology, error) {
	var f methodFigures
	if err := json.Unmarshal(raw, &f); err != nil {
		return views.Methodology{}, fmt.Errorf("methodology.json: %w", err)
	}
	m := views.Methodology{MinComps: p.MinComps, MaxComps: p.MaxComps, Repo: repoURL}
	tr := func(key string, args ...i18n.Arg) string { return i18n.T(l, key, args...) }
	a := i18n.A
	num := func(n int) string { return i18n.Num(l, float64(n)) }
	pct := func(x float64) string { return pct0In(l, x) }
	pct1 := func(x float64) string { return pct1In(l, x) }
	dec := func(x float64, places int) string { return decIn(l, x, places) }
	signed := func(x float64) string { return signedIn(l, x) }

	// The page describes the default rule's terms only; an optional term
	// switched on must be described before it ships.
	if p.WBasement != 0 || p.WAir != 0 || p.WBsmtFin != 0 || p.WGarage != 0 || p.MaxMiles != 0 || p.SameTypeResd || p.SameBasement {
		return m, errors.New("the default rule uses a term the page doesn't describe")
	}
	for i, s := range p.Steps {
		st := views.MethodStep{N: i + 1, Class: tr("method.step.same_class"), Size: "±" + pct(s.SFTolerance),
			Age: tr(i18n.N(l, "method.step.age", s.AgeTol), a("n", s.AgeTol)), Widened: i > 0}
		if !s.SameClass {
			st.Class = tr("method.step.same_group")
		}
		m.Steps = append(m.Steps, st)
	}
	for _, g := range comps.ClassGroups() {
		name := g.Name
		key := "method.class_group." + strings.ReplaceAll(g.Name, "-", "_")
		if n := tr(key); n != key {
			name = n
		}
		m.ClassGroups = append(m.ClassGroups, views.MethodClassGroup{Name: name, Classes: strings.Join(g.Classes, ", ")})
	}
	w := func(x float64) string { return floatIn(l, x) }
	// counted is a number of miles or points, in the plural form its
	// number takes (a fraction takes the "other" form).
	counted := func(key string, x float64) string {
		form := i18n.N(l, key, 2)
		if x == math.Trunc(x) {
			form = i18n.N(l, key, int(x))
		}
		return tr(form, a("n", w(x)))
	}
	m.MilesWeight, m.MilesCap, m.SizeWeight = w(p.WMiles), counted("method.miles", p.CapMiles), counted("method.points", p.WSF)
	term := func(what, points string, args ...i18n.Arg) views.MethodTerm {
		return views.MethodTerm{What: tr(what), Points: tr(points, args...)}
	}
	m.Score = []views.MethodTerm{
		term("method.score.distance", "method.score.distance_points", a("w", w(p.WMiles)), a("cap", m.MilesCap)),
		term("method.score.size", "method.score.size_points", a("w", w(p.WSF))),
		term("method.score.age", "method.score.age_points", a("w", w(p.WAge)), a("scale", w(p.AgeScale))),
		term("method.score.baths", "method.score.baths_points", a("w", w(p.WBath))),
		term("method.score.lot", "method.score.lot_points", a("w", w(p.WLand))),
		term("method.score.stories", "method.score.stories_points", a("w", w(p.WTypeResd))),
		term("method.score.wall", "method.score.wall_points", a("w", w(p.WExtWall))),
		term("method.score.class", "method.score.class_points", a("w", w(p.WClass))),
	}

	var err error
	m.InLine, m.LandTolerance = pct(t.InLine), pct(t.LandTolerance)
	if m.StrongShare, err = shareWords(l, t.StrongShare); err != nil {
		return m, err
	}
	if m.LowShare, err = shareWords(l, t.LowShare); err != nil {
		return m, err
	}
	m.MinComparable, m.MinEvidence, m.MaxEvidence, m.MinPeers = t.MinComparable, t.MinEvidence, t.MaxEvidence, t.MinPeers
	m.SFHigh = tr("method.times", a("n", w(t.SFHigh)))
	if math.Abs(t.SFLow*t.SFHigh-1) > 1e-9 {
		return m, errors.New("the building-size check is no longer symmetric; reword its rule")
	}

	if len(f.TuningYears) != 2 || len(f.AUC) != 2 || len(f.Groups) != 5 || len(f.Flags) == 0 {
		return m, errors.New("methodology.json: unexpected shape")
	}
	m.TuningYears = tr("method.years_and", a("a", f.TuningYears[0]), a("b", f.TuningYears[1]))
	m.TuningYearsAbbr = fmt.Sprintf("%d–%02d", f.TuningYears[0], f.TuningYears[1]%100)
	m.TuningYearsCSV = fmt.Sprintf("%d,%d", f.TuningYears[0], f.TuningYears[1])
	m.HoldoutYear = f.HoldoutYear
	m.TuningAppeals, m.HoldoutAppeals = num(f.TuningPINs), num(f.HoldoutPINs)
	for _, x := range f.AUC {
		v := views.MethodAUC{
			N: num(x.N), Rank: dec(x.Rank, 3), Per100: dec(100*x.Rank, 0),
			RankLow: dec(x.RankLow, 3), RankHigh: dec(x.RankHigh, 3), Latest: dec(x.Latest, 3),
			Previous: dec(x.Previous, 3), Gain: signed(x.Latest - x.Previous),
			GainLow: signed(x.GainLow), GainHigh: signed(x.GainHigh),
			TuningN: num(x.TuningN), TuningRank: dec(x.TuningRank, 3),
		}
		switch x.Filer {
		case "pro se":
			m.ProSe = v
		case "attorney":
			m.Attorney = v
		default:
			return m, fmt.Errorf("methodology.json: filer %q", x.Filer)
		}
	}

	// The groups are in comps.Group order; their labels are the backtest's,
	// which must describe the thresholds the reports use today.
	in, strong, low := pctSigned(t.InLine), fraction(t.StrongShare), fraction(t.LowShare)
	labels := []string{
		">= " + in + ", >= " + strong + " lower", ">= " + in + ", < " + strong + " lower",
		"in line (±" + pct0(t.InLine) + ")",
		"< -" + pct0(t.InLine) + ", >= " + low + " lower", "< -" + pct0(t.InLine) + ", < " + low + " lower",
	}
	above := tr("method.group.above", a("pct", m.InLine))
	within := tr("method.group.within", a("pct", m.InLine))
	below := tr("method.group.below", a("pct", m.InLine))
	gap := []string{above, above, within, below, below}
	share := []string{tr("method.group.share_least", a("share", m.StrongShare)), tr("method.group.share_fewer", a("share", m.StrongShare)), "",
		tr("method.group.share_least", a("share", m.LowShare)), tr("method.group.share_fewer", a("share", m.LowShare))}
	total := 0
	for _, g := range f.Groups {
		total += g.ProSeN
	}
	for i, g := range f.Groups {
		if g.Label != labels[i] {
			return m, fmt.Errorf("methodology.json group %d is %q, but today's thresholds make it %q: rerun the backtest", i, g.Label, labels[i])
		}
		m.Groups = append(m.Groups, views.MethodGroup{
			Gap: gap[i], Share: share[i],
			ProSeN: num(g.ProSeN), ProSeShare: pct1(float64(g.ProSeN) / float64(total) * 100),
			ProSeWin: pct1(g.ProSeWin), About: percentIn(l, dec(g.ProSeWin, 0)),
			AttorneyN: num(g.AttorneyN), AttorneyWin: pct1(g.AttorneyWin), TuningWin: pct1(g.TuningProSeWin),
		})
	}
	m.OfferedShare = pct1(100 * float64(f.Offered.OfferedN) / float64(f.Offered.ProSeN))
	m.OfferedN, m.OfferedOf = num(f.Offered.OfferedN), num(f.Offered.ProSeN)

	m.FlagBase = [2]string{pct1(f.FlagBase[0]), pct1(f.FlagBase[1])}
	m.FlagMinN = flagMinN
	most, err := shareWords(l, t.MostShare)
	if err != nil {
		return m, err
	}
	peers := a("peers", t.MinPeers)
	for _, fl := range f.Flags {
		v := views.MethodFlag{Tuning: flagView(l, fl.Tuning), Holdout: flagView(l, fl.Holdout),
			Measured: fl.Tuning.Flagged >= flagMinN && fl.Holdout.Flagged >= flagMinN}
		var args []i18n.Arg
		switch fl.Key {
		case "bldg_sf":
			args = []i18n.Arg{a("times", m.SFHigh), peers, a("factor", w(t.SFHigh))}
		case "land":
			args = []i18n.Arg{a("tolerance", m.LandTolerance)}
		case "beds", "fbath", "yrblt":
		case "baths":
			args = []i18n.Arg{a("n", w(t.BathsAbove)), peers}
		case "bsmt_fin", "air":
			args = []i18n.Arg{a("most", most), peers}
		default:
			return m, fmt.Errorf("methodology.json: no description for check %q", fl.Key)
		}
		v.Name, v.Rule = tr("method.flag."+fl.Key+".name"), tr("method.flag."+fl.Key+".rule", args...)
		m.Flags = append(m.Flags, v)
	}

	s := f.Sources
	year, years := a("year", f.HoldoutYear), a("years", m.TuningYears)
	m.Sources = []views.MethodSource{
		{Path: s.HoldoutBacktest, What: tr("method.source.holdout_backtest", year)},
		{Path: s.TuningBacktest, What: tr("method.source.tuning_backtest", years)},
		{Path: s.HoldoutAUC, What: tr("method.source.holdout_auc", year)},
		{Path: s.PreviousAUC, What: tr("method.source.previous_auc", year)},
		{Path: s.FlagsTuning, What: tr("method.source.flags_tuning", years)},
		{Path: s.FlagsHoldout, What: tr("method.source.flags_holdout", year)},
	}
	return m, nil
}

func flagView(l i18n.Lang, r flagResult) views.MethodFlagResult {
	return views.MethodFlagResult{Flagged: i18n.Num(l, float64(r.Flagged)), FlaggedRate: pct1In(l, r.FlaggedRate),
		OtherRate: pct1In(l, r.OtherRate), Lift: decIn(l, r.Lift, 2)}
}

// The page's figures in language l. English keeps the formats the page has
// always used (fmt's rounding), so its bytes don't move; other languages
// write the decimal separator and percent sign their way.

// decIn is x to places decimals: "0.819", Polish "0,819".
func decIn(l i18n.Lang, x float64, places int) string {
	if l == i18n.En {
		return fmt.Sprintf("%.*f", places, x)
	}
	return i18n.Decimal(l, x, places)
}

// signedIn is x to 3 decimals with its sign: "+0.028".
func signedIn(l i18n.Lang, x float64) string {
	if l == i18n.En {
		return fmt.Sprintf("%+.3f", x)
	}
	s := i18n.Decimal(l, math.Abs(x), 3)
	if x < 0 && strings.Trim(s, "0.,") != "" {
		return "-" + s
	}
	return "+" + s
}

// floatIn is a rule's number as Go writes it shortest ("0.5", "4"), with
// the language's decimal separator.
func floatIn(l i18n.Lang, x float64) string {
	s := strconv.FormatFloat(x, 'g', -1, 64)
	if l == i18n.Pl {
		s = strings.ReplaceAll(s, ".", ",")
	}
	return s
}

// percentIn puts the percent sign after the number s as l writes it
// (Spanish with a no-break space, as i18n.Pct does).
func percentIn(l i18n.Lang, s string) string {
	if l == i18n.Es {
		return s + " %"
	}
	return s + "%"
}

// pct0In is pct0 in language l.
func pct0In(l i18n.Lang, x float64) string {
	if l == i18n.En {
		return pct0(x)
	}
	return percentIn(l, floatIn(l, math.Round(100*x*1e4)/1e4))
}

// pct1In is pct1 in language l.
func pct1In(l i18n.Lang, x float64) string {
	if l == i18n.En {
		return pct1(x)
	}
	return percentIn(l, i18n.Decimal(l, x, 1))
}

// pct0 is a fraction as a whole percent: 0.25 → "25%".
// Rounded to 4 places first, so 0.35 can't print as 35.00000000000001%.
func pct0(x float64) string {
	return strconv.FormatFloat(math.Round(100*x*1e4)/1e4, 'f', -1, 64) + "%"
}

// pctSigned is pct0 with a plus sign, as the backtest labels write it.
func pctSigned(x float64) string { return "+" + pct0(x) }

// pct1 is a percent, already ×100, to one decimal: 92.2 → "92.2%".
func pct1(x float64) string { return fmt.Sprintf("%.1f%%", x) }

// shareWords and fraction name the group cut points as words and as the
// backtest labels write them.
func shareWords(l i18n.Lang, x float64) (string, error) {
	switch x {
	case 0.75:
		return i18n.T(l, "method.share.three_quarters"), nil
	case 0.25:
		return i18n.T(l, "method.share.a_quarter"), nil
	case 0.5:
		return i18n.T(l, "method.share.half"), nil
	}
	return "", fmt.Errorf("no words for a share of %v", x)
}

func fraction(x float64) string {
	switch x {
	case 0.75:
		return "3/4"
	case 0.25:
		return "1/4"
	case 0.5:
		return "1/2"
	}
	return strconv.FormatFloat(x, 'g', -1, 64)
}
