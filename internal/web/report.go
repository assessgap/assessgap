package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/packet"
	"github.com/assessgap/assessgap/internal/web/views"
)

// toView formats a comps.Report for the report page in language l. The
// English figures and words are the ones the goldens hold.
func toView(l i18n.Lang, r *comps.Report, unit string) views.ReportData {
	v := views.ReportData{
		PIN: r.PIN, PINFmt: format.PIN(r.PIN), Address: homeAddress(l, r.Address, cookUnits(r.Class), unit),
		Year: r.Year, Unsupported: phraseText(l, r.UnsupportedPhrase), IsCondo: r.Class == "299",
		Mailed: r.AVStage != "certified", Disclaimer: disclaimer(l, r.Disclaimer), HasReport: packet.Available(r),
		// The engine's own sentence names the type ("We can't check condos
		// yet"), so it can be the heading (#108).
		UnsupportedNamesType: strings.HasPrefix(r.Unsupported, "We can't check "),
		TaxExempt:            taxExempt(r),
	}
	v.Location = location(l, r)
	v.Window = window(l, r.Township, time.Now())
	v.StageLabel = stageLabel(l, r)
	v.Exemptions = exemptionsView(l, r.Exemptions, false)
	if r.Subject == nil {
		return v
	}
	s, st := *r.Subject, r.Stats
	v.Verdict, v.Reasons = r.Verdict, phraseTexts(l, r.ReasonPhrases)
	for _, p := range r.ReasonPhrases {
		v.ReasonKeys = append(v.ReasonKeys, p.Key)
	}
	v.TooFew = st == nil || st.TooFewToCompare()
	v.Headline, v.HeadlineGap = headline(l, r)
	v.Badge, v.GroupRate = badge(l, r), groupRate(l, st)
	// The subject's rate unrounded, as its comparison row and the chart label print
	// it: st.SubjectBldgAVPerSF is already cut to the cent, so at a half cent
	// the headline printed one cent more than those two (the PDF had the same split).
	v.SubjectBldgAVPerSF, v.MedianBldgAVPerSF = perSF(l, s.BldgAVPerSF), perSF(l, st.MedianBldgAVPerSF)
	v.NumComps = st.NumComps
	if r.Search != nil {
		v.SearchDesc = phraseText(l, r.Search.DescriptionPhrase)
	}
	v.SubjectAV, v.UniformityAV = i18n.Money(l, s.AV), i18n.Money(l, st.UniformityAV)
	v.SubjectBldgAV, v.SubjectLandAV = i18n.Money(l, s.BldgAV), i18n.Money(l, s.LandAV)
	// Shown only when the reasons state it too (1% or more above the median).
	if st.StatesReduction() {
		v.Reduction = i18n.Money(l, st.PotentialAVReduction)
	}
	v.Subject = homeRow(l, comps.Comp{Home: s, Miles: 0}, false)
	v.Subject.Away = ""
	// The page lists and shades the evidence report's homes, not a second list
	// of homes assessed lower, so the details page, the PDF and File it's PINs
	// name the same homes (#140). A home with too few has no report, so none.
	var closest []comps.Comp
	if v.HasReport {
		closest = packet.Closest(r)
	}
	in := map[string]bool{}
	for _, c := range closest {
		in[c.PIN] = true
		// Only the engine's lower-assessed list carries differences, so
		// they're worked out here, as the PDF's page 2 does.
		row := homeRow(l, c, true)
		row.Differences = strings.Join(phraseTexts(l, comps.DifferencesPhrases(s, c)), " · ")
		if row.Differences == "" {
			row.Differences = i18n.T(l, "report.closest.no_differences")
		}
		v.Closest = append(v.Closest, row)
	}
	if len(closest) > 0 {
		v.ClosestLower = closestLower(l, r)
	}
	for _, c := range r.Comps {
		v.Comps = append(v.Comps, homeRow(l, c, in[c.PIN]))
	}
	for _, c := range r.OnFile {
		row := views.OnFileRow{Label: i18n.T(l, "engine.onfile.label."+c.Field), Recorded: phraseText(l, c.RecordedPhrase),
			Typical: phraseText(l, c.TypicalPhrase), Compared: phraseText(l, c.ComparedPhrase(s)), Verify: phraseTexts(l, c.VerifyPhrases)}
		if row.Recorded == "" {
			row.Recorded = i18n.T(l, "report.onfile.not_on_record")
		}
		if row.Typical == "" {
			row.Typical = "–"
		}
		if len(c.Verify) > 0 {
			v.Verify++
		}
		v.OnFile = append(v.OnFile, row)
	}
	if d, err := time.Parse(time.DateOnly, bor.CorrectionsCheckedOn); err == nil {
		v.CorrectionsChecked = i18n.LongDate(l, d)
	}
	for i, c := range bor.CorrectionRoutes {
		k := correctionKeys[i]
		v.Corrections = append(v.Corrections, views.Correction{Name: i18n.T(l, k+".name"), Text: i18n.T(l, k+".text"), URL: c.URL,
			LinkText: i18n.T(l, k+".link")})
	}
	for _, sa := range r.Sales {
		v.Sales = append(v.Sales, views.SaleRow{Date: saleMonth(l, sa.Date), Price: i18n.Money(l, sa.Price)})
	}
	// The chart measures the gap only when the home is assessed above similar
	// homes by more than "in line": the gap color marks that and nothing else.
	gap := !st.TooFewToCompare() && !comps.InLine(st.PctAboveMedian) && st.PctAboveMedian > 0
	v.Chart = newChart(l, s, r.Comps, closest, st.MedianBldgAVPerSF, st.PctAboveMedian, gap, wideChart)
	v.ChartNarrow = newChart(l, s, r.Comps, closest, st.MedianBldgAVPerSF, st.PctAboveMedian, gap, narrowChart)
	return v
}

// correctionKeys are bor.CorrectionRoutes' catalog keys, in order.
var correctionKeys = []string{"report.correction.assessor", "report.correction.board", "report.correction.coe"}

// otherExemptionKeys are comps.OtherExemptions' catalog keys, in order.
var otherExemptionKeys = []string{"engine.exemptions.senior", "engine.exemptions.senior_freeze", "engine.exemptions.disability",
	"engine.exemptions.veterans", "engine.exemptions.returning"}

// disclaimer is the report's disclaimer in l: Cook's or Lake's.
func disclaimer(l i18n.Lang, en string) string {
	switch en {
	case comps.Disclaimer:
		return i18n.T(l, "engine.disclaimer")
	case comps.LakeDisclaimer:
		return i18n.T(l, "engine.lake_disclaimer")
	}
	return en
}

// saleMonth is a sale's month and year ("May 2024"), as format.Month writes
// it in English.
func saleMonth(l i18n.Lang, date string) string {
	if len(date) >= 7 {
		if t, err := time.Parse("2006-01", date[:7]); err == nil {
			return i18n.MonthYear(l, t)
		}
	}
	return date
}

// exemptionsView lays out the homeowner exemption on each tax bill. The words
// come from the engine, so the page, the CLI and the JSON say the same, except
// when the homeowner told the quick check it wasn't their main home on
// January 1 of the years without one (notMain): then those years say so, with
// no "you can apply" and no tax figure, as the guided check drops that route
// (#138).
func exemptionsView(l i18n.Lang, x *comps.Exemptions, notMain bool) *views.Exemptions {
	if x == nil {
		return nil
	}
	v := &views.Exemptions{
		Years:   fmt.Sprintf("%d–%d", x.FirstYear, x.LastYear),
		Missing: x.Missing(), CoEURL: x.URL, ExemptionsURL: comps.ExemptionsURL, Note: i18n.T(l, "engine.exemptions.note"),
		Source: i18n.T(l, "report.exemptions.source", i18n.A("source", x.Source), i18n.A("year", x.LatestYear)),
	}
	for _, y := range x.Years {
		row := views.ExemptionRow{Year: fmt.Sprint(y.Year), State: "none", Label: i18n.T(l, "report.exemptions.no_bill"),
			Note: phraseText(l, y.NotePhrase), TaxNote: phraseText(l, y.TaxNotePhrase)}
		switch {
		// The quick check's words for the same fact: a bill "shows no
		// homeowner exemption" (#164; "Not recorded" read as a records gap).
		case y.OnRecord && y.Homeowner:
			row.State, row.Label = "on", i18n.T(l, "report.exemptions.on")
		case y.OnRecord:
			row.State, row.Label = "off", i18n.T(l, "report.exemptions.off")
			if notMain {
				// The answer is said once: in the row for one year, under the
				// list for several. Its badge is plain, not the ink of a year
				// still to look into (2026-12-08 persona read).
				row.State = "answered"
				row.Note = i18n.T(l, "report.exemptions.answered", i18n.A("year", y.Year))
				if x.Missing() == 1 {
					row.Note += " " + i18n.T(l, "report.exemptions.not_main", i18n.A("year", y.Year))
				}
				row.TaxNote = ""
			}
		case y.Year <= x.LatestYear:
			v.NoBill = true
		default:
			// Not a year without a bill: the data doesn't reach it yet.
			row.Label = i18n.T(l, "report.exemptions.not_yet")
		}
		v.Rows = append(v.Rows, row)
	}
	v.NotMain = notMain && v.Missing > 0
	v.NotMainLine = notMain && v.Missing > 1
	for i := range comps.OtherExemptions {
		k := otherExemptionKeys[i]
		v.Others = append(v.Others, views.OtherExemption{Name: i18n.T(l, k+".name"), Who: i18n.T(l, k+".who")})
	}
	return v
}

func homeRow(l i18n.Lang, c comps.Comp, inReport bool) views.HomeRow {
	h := c.Home
	yr := ""
	if h.YearBuilt > 0 {
		yr = fmt.Sprint(h.YearBuilt)
	}
	land := ""
	if h.LandSF > 0 {
		land = i18n.Num(l, h.LandSF)
	}
	f := h.FeaturePhrases()
	return views.HomeRow{
		Address: homeAddress(l, h.Address, cookUnits(h.Class), ""), PIN: h.PIN, PINFmt: format.PIN(h.PIN),
		Away: miles(l, c.Miles), Class: h.Class, Stories: phraseText(l, f.Stories), Construction: phraseText(l, f.Construction),
		SqFt: i18n.Num(l, h.BldgSF), YearBuilt: yr, Beds: fmt.Sprint(h.Beds), Baths: decimalSep(l, format.Baths(h.Baths())),
		Basement: phraseText(l, f.Basement), Air: phraseText(l, f.Air), Fireplaces: phraseText(l, f.Fireplaces),
		Garage: phraseText(l, f.Garage), LandSqFt: land, BldgAV: i18n.Money(l, h.BldgAV), LandAV: i18n.Money(l, h.LandAV),
		AV: i18n.Money(l, h.AV), PerSF: i18n.PerSF(l, h.BldgAVPerSF), InReport: inReport,
	}
}

// miles is a similar home's distance, as format.Miles writes it in English:
// "<0.1 mi", "0.4 mi", or "" when unknown.
func miles(l i18n.Lang, mi float64) string {
	switch {
	case mi < 0:
		return ""
	case mi < 0.1:
		return i18n.T(l, "report.miles.under")
	}
	return i18n.T(l, "report.miles", i18n.A("mi", decimalSep(l, strconv.FormatFloat(mi, 'f', 1, 64))))
}

// headline states the comparison as a fact, with no verdict: step 1's
// sentence (headlineParts), and its gap for the gap color.
func headline(l i18n.Lang, r *comps.Report) (string, string) {
	pre, gap, post := headlineParts(l, r.Stats)
	return pre + gap + post, gap
}

// taxExempt: the county lists the property as tax-exempt (class EX), so no
// surface offers it filing steps or a signup for its type (#192).
func taxExempt(r *comps.Report) bool { return r.Unsupported != "" && r.Class == "EX" }

// badge is the short fact shown above the headline, in l.
func badge(l i18n.Lang, r *comps.Report) string {
	if r.Stats == nil || r.Stats.TooFewToCompare() {
		return i18n.T(l, "report.badge.too_few")
	}
	below := comps.CountBelow(*r.Subject, r.Comps)
	if below == 0 {
		// "0 of 30 … are assessed lower" reads as a puzzle; say none outright,
		// as closestLower does (#204).
		return i18n.T(l, "flow.badge.lower_none", i18n.A("n", r.Stats.NumComps))
	}
	return i18n.TN(l, "flow.badge.lower", r.Stats.NumComps, i18n.A("below", below))
}

func location(l i18n.Lang, r *comps.Report) string {
	var parts []string
	if r.City != "" {
		parts = append(parts, format.TitleCase(r.City))
	}
	if r.Township != "" {
		parts = append(parts, i18n.T(l, "report.township", i18n.A("township", r.Township)))
	}
	return strings.Join(parts, " · ")
}

// stageLabel explains which assessed value we used.
func stageLabel(l i18n.Lang, r *comps.Report) string {
	if r.AVStage == "certified" {
		return i18n.T(l, "report.stage.certified", i18n.A("year", r.Year))
	}
	return i18n.T(l, "report.stage.mailed", i18n.A("year", r.Year))
}

// Chart layouts. The wide one is shown from the sm breakpoint up; the narrow
// one is drawn at phone scale so dots and labels stay legible.
var (
	wideChart   = views.ChartLayout{W: 1000, H: 178, Left: 40, Right: 960, Base: 136, Top: 58, DotR: 6, RowGap: 13, Font: 20, Ticks: 5}
	narrowChart = views.ChartLayout{W: 360, H: 186, Left: 16, Right: 344, Base: 140, Top: 50, DotR: 5, RowGap: 11, Font: 12, Ticks: 3}
)

// chartRows dots can stack at one x; beyond that they overlap in the top row.
const chartRows = 5

// newChart draws the strip chart, labeled in lg. With gap set, a measuring
// bracket spans the median to the home, labeled with pct (the share above or
// below the median, as the headline states it) and the difference per square
// foot.
func newChart(lg i18n.Lang, s comps.Home, cs []comps.Comp, in []comps.Comp, median, pct float64, gap bool, l views.ChartLayout) views.Chart {
	lo, hi := s.BldgAVPerSF, s.BldgAVPerSF
	for _, c := range cs {
		lo, hi = math.Min(lo, c.BldgAVPerSF), math.Max(hi, c.BldgAVPerSF)
	}
	pad := (hi - lo) * 0.08
	if pad == 0 {
		pad = 1
	}
	lo, hi = math.Max(0, lo-pad), hi+pad
	x := func(v float64) float64 { return l.Left + (v-lo)/(hi-lo)*(l.Right-l.Left) }
	rowY := func(row int) float64 { return l.Base - l.DotR*2 - float64(row)*l.RowGap }

	isIn := map[string]bool{}
	for _, e := range in {
		isIn[e.PIN] = true
	}
	ch := views.Chart{
		L:          l,
		SubjectX:   x(s.BldgAVPerSF),
		MedianX:    x(median),
		SubjectLbl: i18n.T(lg, "flow.chart.your_home", i18n.A("rate", perSF(lg, s.BldgAVPerSF))),
		MedLbl:     i18n.T(lg, "flow.chart.median", i18n.A("rate", perSF(lg, median))),
		MedAnchor:  "middle",
	}
	switch mx := ch.MedianX; {
	case mx < l.Left+(l.Right-l.Left)*0.2:
		ch.MedAnchor = "start"
	case mx > l.Left+(l.Right-l.Left)*0.8:
		ch.MedAnchor = "end"
	}
	ch.MedLblX, ch.MedLblY = ch.MedianX, l.Top-l.Font*0.6
	// Stack dots that would overlap into rows so each stays visible. The
	// home's marker (1.9 dots' radius, on the axis) covers the bottom row
	// within about 2.6 dots' radius of it, so a dot there goes up a row (#210).
	minDX := l.DotR * 2.3
	for _, c := range cs {
		d := views.Dot{X: x(c.BldgAVPerSF), InReport: isIn[c.PIN], Title: dotTitle(lg, c)}
		row := 0
		if math.Abs(d.X-ch.SubjectX) < l.DotR*2.6 {
			row = 1
		}
		for ; row < chartRows-1; row++ {
			if !occupied(ch.Dots, d.X, rowY(row), minDX) {
				break
			}
		}
		d.Y = rowY(row)
		ch.Dots = append(ch.Dots, d)
	}
	// After the dots: the median label keeps clear of them.
	if gap {
		placeGap(lg, &ch, s.BldgAVPerSF-median, pct)
	}
	step := niceStep((hi - lo) / float64(l.Ticks))
	for t := math.Ceil(lo/step) * step; t <= hi; t += step {
		ch.Ticks = append(ch.Ticks, views.Tick{X: x(t), Label: perSFShort(lg, t)})
	}
	return ch
}

// placeGap adds the bracket and its label above the plot, and moves the
// median label clear of them (placeMedianLabel). Label widths are estimated
// from the font size, which is close enough for these short labels.
func placeGap(lg i18n.Lang, ch *views.Chart, diff, pct float64) {
	l := ch.L
	sign := "+"
	if pct < 0 {
		sign = "−"
	}
	ch.Gap = true
	ch.GapLbl = i18n.T(lg, "flow.chart.gap", i18n.A("sign", sign), i18n.A("pct", i18n.Pct(lg, math.Abs(pct))),
		i18n.A("rate", i18n.PerSF(lg, math.Abs(diff))))
	width := func(s string) float64 { return float64(len([]rune(s))) * l.Font * 0.55 }
	lo, hi := math.Min(ch.MedianX, ch.SubjectX), math.Max(ch.MedianX, ch.SubjectX)
	gw := width(ch.GapLbl)
	ch.GapLblX = math.Min(math.Max((lo+hi)/2, l.Left+gw/2), l.Right-gw/2)
	ch.MedLblX, ch.MedLblY, ch.MedAnchor = placeMedianLabel(l, ch.MedianX, ch.SubjectX, ch.GapLblX-gw/2, ch.GapLblX+gw/2, width(ch.MedLbl), ch.Dots)
}

// placeMedianLabel places the median's label, mw wide, given the median and
// home lines' x and the gap label's span (gapLo to gapHi) above the bracket.
// It returns the label's x, baseline y and text-anchor. In order of
// preference: beside the median line on the side away from the home, at the
// gap label's height; under the bracket between the two lines, if it fits
// clear of the home's line; under the bracket away from the home; past the
// home's line. Under the bracket, a spot that covers none of dots wins. A
// label that fits nowhere goes between the lines, as before. When the gap is
// small, the second fails and the third keeps the home's dashed line from
// running through the label (#210).
func placeMedianLabel(l views.ChartLayout, medianX, subjectX, gapLo, gapHi, mw float64, dots []views.Dot) (x, y float64, anchor string) {
	pad := l.Font * 0.5
	above, under := l.Top-l.Font*0.6, l.Top+l.Font*1.2
	// dir is the home's side of the median: +1 right, −1 left.
	dir, toward, away := 1.0, "start", "end"
	if subjectX < medianX {
		dir, toward, away = -1, "end", "start"
	}
	// span is the left and right edges of the label at x with anchor a.
	span := func(x float64, a string) (float64, float64) {
		if a == "end" {
			return x - mw, x
		}
		return x, x + mw
	}
	inside := func(x float64, a string) bool {
		lo, hi := span(x, a)
		return lo >= 0 && hi <= l.W
	}
	awayX := medianX - dir*pad
	lo, hi := span(awayX, away)
	clearOfGap := hi <= gapLo-pad
	if dir < 0 {
		clearOfGap = lo >= gapHi+pad
	}
	if inside(awayX, away) && clearOfGap {
		return awayX, above, away
	}
	betweenX := medianX + dir*pad
	bl, bh := span(betweenX, toward)
	pastX := subjectX + dir*pad
	type spot struct {
		x  float64
		a  string
		ok bool
	}
	spots := []spot{
		{betweenX, toward, inside(betweenX, toward) && bl >= min(medianX, subjectX)+pad && bh <= max(medianX, subjectX)-pad},
		{awayX, away, inside(awayX, away)},
		{pastX, toward, inside(pastX, toward)},
	}
	// Under the bracket the label is among the top rows of dots on the wide
	// layout (its text runs from about 0.75 font above the baseline to 0.25
	// below): the first spot that covers no dot, else the first that fits.
	coversDot := func(s spot) bool {
		sl, sh := span(s.x, s.a)
		for _, d := range dots {
			if d.Y+l.DotR > under-l.Font*0.75 && d.Y-l.DotR < under+l.Font*0.25 && d.X+l.DotR > sl && d.X-l.DotR < sh {
				return true
			}
		}
		return false
	}
	for _, s := range spots {
		if s.ok && !coversDot(s) {
			return s.x, under, s.a
		}
	}
	for _, s := range spots {
		if s.ok {
			return s.x, under, s.a
		}
	}
	return betweenX, under, toward
}

// dotTitle is a chart dot's tooltip: the address and the PIN, since two
// homes can share an address (#90), and the rate.
func dotTitle(lg i18n.Lang, c comps.Comp) string {
	pin, rate := i18n.A("pin", format.PIN(c.PIN)), i18n.A("rate", perSF(lg, c.BldgAVPerSF))
	if a := homeAddress(lg, c.Address, cookUnits(c.Class), ""); a != "" {
		return i18n.T(lg, "flow.chart.dot_address", i18n.A("address", a), pin, rate)
	}
	return i18n.T(lg, "flow.chart.dot_pin", pin, rate)
}

func occupied(ds []views.Dot, x, y, minDX float64) bool {
	for _, d := range ds {
		if d.Y == y && math.Abs(d.X-x) < minDX {
			return true
		}
	}
	return false
}

func niceStep(raw float64) float64 {
	if raw <= 0 {
		return 1
	}
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if raw <= m*mag {
			return m * mag
		}
	}
	return 10 * mag
}

// ---- formatting

// perSF is a rate with its unit, for the headline and the chart labels.
func perSF(l i18n.Lang, v float64) string {
	return i18n.T(l, "report.per_sq_ft_short", i18n.A("rate", i18n.PerSF(l, v)))
}

// perSFShort is a chart tick: whole dollars, or one decimal.
func perSFShort(l i18n.Lang, v float64) string {
	if l != i18n.En {
		if v == math.Trunc(v) {
			return i18n.Money(l, v)
		}
		return dollarsIn(l, i18n.Decimal(l, v, 1))
	}
	if v == math.Trunc(v) {
		return fmt.Sprintf("$%.0f", v)
	}
	return fmt.Sprintf("$%.1f", v)
}
