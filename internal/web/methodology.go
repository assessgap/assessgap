package web

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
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

// loadMethodology builds the page's data from the embedded figures and
// today's rules. New calls it once: both are fixed at build time.
func loadMethodology() (views.Methodology, error) {
	m, err := buildMethodology(methodologyJSON, comps.DefaultParams(), comps.CurrentThresholds())
	if err != nil {
		return m, fmt.Errorf("methodology page: %w", err)
	}
	return m, nil
}

func buildMethodology(raw []byte, p comps.Params, t comps.Thresholds) (views.Methodology, error) {
	var f methodFigures
	if err := json.Unmarshal(raw, &f); err != nil {
		return views.Methodology{}, fmt.Errorf("methodology.json: %w", err)
	}
	m := views.Methodology{MinComps: p.MinComps, MaxComps: p.MaxComps, Repo: repoURL}

	// The page describes the default rule's terms only; an optional term
	// switched on must be described before it ships.
	if p.WBasement != 0 || p.WAir != 0 || p.WBsmtFin != 0 || p.WGarage != 0 || p.MaxMiles != 0 || p.SameTypeResd || p.SameBasement {
		return m, errors.New("the default rule uses a term the page doesn't describe")
	}
	for i, s := range p.Steps {
		st := views.MethodStep{N: i + 1, Class: "Same class", Size: "±" + pct0(s.SFTolerance),
			Age: fmt.Sprintf("±%d years", s.AgeTol), Widened: i > 0}
		if !s.SameClass {
			st.Class = "Same class group"
		}
		m.Steps = append(m.Steps, st)
	}
	for _, g := range comps.ClassGroups() {
		m.ClassGroups = append(m.ClassGroups, views.MethodClassGroup{Name: g.Name, Classes: strings.Join(g.Classes, ", ")})
	}
	w := func(x float64) string { return strconv.FormatFloat(x, 'g', -1, 64) }
	m.MilesWeight, m.MilesCap, m.SizeWeight = w(p.WMiles), w(p.CapMiles)+" mile", w(p.WSF)+" point"
	if p.CapMiles != 1 {
		m.MilesCap += "s"
	}
	if p.WSF != 1 {
		m.SizeWeight += "s"
	}
	m.Score = []views.MethodTerm{
		{What: "Distance between the two homes", Points: w(p.WMiles) + " per mile, counted up to " + m.MilesCap + " (a home with no location on record counts as " + m.MilesCap + ")"},
		{What: "Building size", Points: w(p.WSF) + " per 100% difference"},
		{What: "Age", Points: w(p.WAge) + " per " + w(p.AgeScale) + " years apart"},
		{What: "Bathrooms", Points: w(p.WBath) + " per bathroom of difference (a half bath counts as half)"},
		{What: "Lot size", Points: w(p.WLand) + " per 100% difference, at most " + w(p.WLand)},
		{What: "Number of stories (residence type)", Points: w(p.WTypeResd) + " if different"},
		{What: "Exterior wall", Points: w(p.WExtWall) + " if different"},
		{What: "Property class, within the same group", Points: w(p.WClass) + " if different"},
	}

	var err error
	m.InLine, m.LandTolerance = pct0(t.InLine), pct0(t.LandTolerance)
	if m.StrongShare, err = shareWords(t.StrongShare); err != nil {
		return m, err
	}
	if m.LowShare, err = shareWords(t.LowShare); err != nil {
		return m, err
	}
	m.MinComparable, m.MinEvidence, m.MaxEvidence, m.MinPeers = t.MinComparable, t.MinEvidence, t.MaxEvidence, t.MinPeers
	m.SFHigh = w(t.SFHigh) + " times"
	if math.Abs(t.SFLow*t.SFHigh-1) > 1e-9 {
		return m, errors.New("the building-size check is no longer symmetric; reword its rule")
	}

	if len(f.TuningYears) != 2 || len(f.AUC) != 2 || len(f.Groups) != 5 || len(f.Flags) == 0 {
		return m, errors.New("methodology.json: unexpected shape")
	}
	m.TuningYears = fmt.Sprintf("%d and %d", f.TuningYears[0], f.TuningYears[1])
	m.TuningYearsAbbr = fmt.Sprintf("%d–%02d", f.TuningYears[0], f.TuningYears[1]%100)
	m.TuningYearsCSV = fmt.Sprintf("%d,%d", f.TuningYears[0], f.TuningYears[1])
	m.HoldoutYear = f.HoldoutYear
	m.TuningAppeals, m.HoldoutAppeals = format.Num(float64(f.TuningPINs)), format.Num(float64(f.HoldoutPINs))
	for _, a := range f.AUC {
		v := views.MethodAUC{
			N: format.Num(float64(a.N)), Rank: fmt.Sprintf("%.3f", a.Rank), Per100: fmt.Sprintf("%.0f", 100*a.Rank),
			RankLow: fmt.Sprintf("%.3f", a.RankLow), RankHigh: fmt.Sprintf("%.3f", a.RankHigh), Latest: fmt.Sprintf("%.3f", a.Latest),
			Previous: fmt.Sprintf("%.3f", a.Previous), Gain: fmt.Sprintf("%+.3f", a.Latest-a.Previous),
			GainLow: fmt.Sprintf("%+.3f", a.GainLow), GainHigh: fmt.Sprintf("%+.3f", a.GainHigh),
			TuningN: format.Num(float64(a.TuningN)), TuningRank: fmt.Sprintf("%.3f", a.TuningRank),
		}
		switch a.Filer {
		case "pro se":
			m.ProSe = v
		case "attorney":
			m.Attorney = v
		default:
			return m, fmt.Errorf("methodology.json: filer %q", a.Filer)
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
	gap := []string{"At least " + m.InLine + " above the median", "At least " + m.InLine + " above the median",
		"Within " + m.InLine + " of the median", "More than " + m.InLine + " below the median", "More than " + m.InLine + " below the median"}
	share := []string{"higher than at least " + m.StrongShare + " of them", "higher than fewer than " + m.StrongShare + " of them", "",
		"higher than at least " + m.LowShare + " of them", "higher than fewer than " + m.LowShare + " of them"}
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
			ProSeN: format.Num(float64(g.ProSeN)), ProSeShare: pct1(float64(g.ProSeN) / float64(total) * 100),
			ProSeWin: pct1(g.ProSeWin), About: fmt.Sprintf("%.0f%%", g.ProSeWin),
			AttorneyN: format.Num(float64(g.AttorneyN)), AttorneyWin: pct1(g.AttorneyWin), TuningWin: pct1(g.TuningProSeWin),
		})
	}
	m.OfferedShare = pct1(100 * float64(f.Offered.OfferedN) / float64(f.Offered.ProSeN))
	m.OfferedN, m.OfferedOf = format.Num(float64(f.Offered.OfferedN)), format.Num(float64(f.Offered.ProSeN))

	m.FlagBase = [2]string{pct1(f.FlagBase[0]), pct1(f.FlagBase[1])}
	m.FlagMinN = flagMinN
	most, err := shareWords(t.MostShare)
	if err != nil {
		return m, err
	}
	for _, fl := range f.Flags {
		v := views.MethodFlag{Tuning: flagView(fl.Tuning), Holdout: flagView(fl.Holdout),
			Measured: fl.Tuning.Flagged >= flagMinN && fl.Holdout.Flagged >= flagMinN}
		switch fl.Key {
		case "bldg_sf":
			v.Name = "Building size"
			v.Rule = fmt.Sprintf("Building square footage more than %s the median of at least %d homes in the neighborhood "+
				"with the same rooms and bedrooms, or less than that median divided by %s", m.SFHigh, t.MinPeers, w(t.SFHigh))
		case "land":
			v.Name = "Land rate"
			v.Rule = "Land assessed value per square foot of land more than " + m.LandTolerance + " from the similar homes' median"
		case "beds":
			v.Name, v.Rule = "Bedrooms and rooms", "More bedrooms than rooms in total"
		case "fbath":
			v.Name, v.Rule = "Full bathrooms", "No full bathroom on record"
		case "yrblt":
			v.Name, v.Rule = "Year built", "Missing or implausible"
		case "baths":
			v.Name = "Bathrooms"
			v.Rule = fmt.Sprintf("At least %s more baths (a half bath counting half) than the median of at least %d homes in the neighborhood "+
				"with the same rooms and bedrooms", w(t.BathsAbove), t.MinPeers)
		case "bsmt_fin":
			v.Name = "Basement finish"
			v.Rule = fmt.Sprintf("A finished basement on record, where at least %s of at least %d similar homes with a basement have an unfinished one",
				most, t.MinPeers)
		case "air":
			v.Name = "Central air"
			v.Rule = fmt.Sprintf("Central air on record, where at least %s of at least %d similar homes have none", most, t.MinPeers)
		default:
			return m, fmt.Errorf("methodology.json: no description for check %q", fl.Key)
		}
		m.Flags = append(m.Flags, v)
	}

	s := f.Sources
	m.Sources = []views.MethodSource{
		{Path: s.HoldoutBacktest, What: fmt.Sprintf("Tax year %d: reduction rates by group, AUC, how often the guided check goes on to the filing steps", f.HoldoutYear)},
		{Path: s.TuningBacktest, What: "Tax years " + m.TuningYears + " (the tuning years): the same tables"},
		{Path: s.HoldoutAUC, What: fmt.Sprintf("Tax year %d: the AUC on that year's building records and on today's, with intervals", f.HoldoutYear)},
		{Path: s.PreviousAUC, What: fmt.Sprintf("Tax year %d: the current method against the previous one, on today's records", f.HoldoutYear)},
		{Path: s.FlagsTuning, What: "Please-verify checks, tax years " + m.TuningYears},
		{Path: s.FlagsHoldout, What: fmt.Sprintf("Please-verify checks, tax year %d", f.HoldoutYear)},
	}
	return m, nil
}

func flagView(r flagResult) views.MethodFlagResult {
	return views.MethodFlagResult{Flagged: format.Num(float64(r.Flagged)), FlaggedRate: pct1(r.FlaggedRate),
		OtherRate: pct1(r.OtherRate), Lift: fmt.Sprintf("%.2f", r.Lift)}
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
func shareWords(x float64) (string, error) {
	switch x {
	case 0.75:
		return "three quarters", nil
	case 0.25:
		return "a quarter", nil
	case 0.5:
		return "half", nil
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
