package comps

import (
	"fmt"
	"sort"

	"github.com/dustin/go-humanize"
)

// The engine's thresholds. The surfaces use them through InLine,
// AboveMedian, Stats.TooFewToCompare and Stats.StatesReduction, never as
// literals. The quoted rates are groupRates, below.
const (
	// possibleGap: within ±1% of the median is "in line" on every surface; from
	// +1% the reports state the value at the median rate, and the guided check
	// may go on to the filing steps.
	possibleGap = 0.01
	// minComparable: with fewer similar homes, every surface says there are too
	// few to compare, and there is no evidence report.
	minComparable = 3
	// minEvidence and maxEvidence: how many lower-assessed homes a stronger
	// tier needs, and how many the reports list.
	minEvidence = 3
	maxEvidence = 6
)

// TooFewToCompare reports whether there are too few similar homes to state a
// median. Every surface then says so instead of comparing.
func (st Stats) TooFewToCompare() bool { return st.NumComps < minComparable }

// StatesReduction reports whether the reports state how much lower the value
// at the median rate is: 1% or more above the median, by at least $1. Below
// that, every surface states the value at the median rate without a
// difference.
func (st Stats) StatesReduction() bool {
	return AboveMedian(st.PctAboveMedian) && st.PotentialAVReduction >= 1
}

// Shares of similar homes whose building is assessed lower per sq ft than
// the subject's (strictly, so a home assessed the same as its neighbors gains
// nothing). A home's rank among its comps separated Board of Review outcomes
// better than its gap from the median (docs/dev/2026-11-26-tune.md).
const (
	strongShare = 0.75
	lowShare    = 0.25
)

// ShareLower is the share of comps assessed lower per sq ft than the subject.
func (st Stats) ShareLower() float64 {
	if st.NumComps == 0 {
		return 0
	}
	return float64(st.CompsLower) / float64(st.NumComps)
}

// Group places a comparison in one of the five groups the reports quote
// backtest rates for. The gap from the median comes first, because every
// surface states it, so a quoted rate never describes a home as above the
// median when the report says it is in line or below. Within the above- and
// below-median groups the share assessed lower splits further:
//
//	0: at least 1% above the median, higher than at least three quarters
//	1: at least 1% above the median, higher than fewer than three quarters
//	2: within 1% of the median
//	3: more than 1% below the median, higher than at least a quarter
//	4: more than 1% below the median, higher than fewer than a quarter
func Group(st Stats) int {
	gap, share := st.PctAboveMedian, st.ShareLower()
	switch {
	case AboveMedian(gap) && share >= strongShare:
		return 0
	case AboveMedian(gap):
		return 1
	case InLine(gap):
		return 2
	case share >= lowShare:
		return 3
	default:
		return 4
	}
}

// GroupRate is the 2025 reduction rate, in percent, that the reasons quote
// for st's Group, for surfaces that word the group their own way.
func GroupRate(st Stats) int { return groupRates[Group(st)] }

// RankScore orders homes by their percentile among their comps, the gap
// breaking ties (it moves the score by under one percentile step). It is the
// score the 2026-11-26 tuning validated, for the backtest's AUC.
func RankScore(st Stats) float64 {
	return st.SubjectPercentile + 0.0005*max(-1, min(1, st.PctAboveMedian))
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// computeStats compares the subject's building AV per sq ft with the comps'.
// The Assessor values land separately at a neighborhood rate per land sq ft,
// so the uniformity figure applies the comps' median building rate to the
// subject's building and adds back the subject's own land AV.
func computeStats(subject Home, comps []Comp) Stats {
	vals := make([]float64, len(comps))
	var land []float64
	below, equal := 0, 0
	for i, c := range comps {
		vals[i] = c.BldgAVPerSF
		switch {
		case c.BldgAVPerSF < subject.BldgAVPerSF:
			below++
		case c.BldgAVPerSF == subject.BldgAVPerSF:
			equal++
		}
		if r := c.LandAVPerSF(); r > 0 {
			land = append(land, r)
		}
	}
	st := Stats{NumComps: len(comps), SubjectBldgAVPerSF: round(subject.BldgAVPerSF, 2), CompsLower: below}
	if r := subject.LandAVPerSF(); r > 0 && len(land) > 0 {
		st.SubjectLandAVPerSF, st.MedianLandAVPerSF = round(r, 2), round(median(land), 2)
	}
	if len(comps) == 0 {
		return st
	}
	med := median(vals)
	st.MedianBldgAVPerSF = round(med, 2)
	st.PctAboveMedian = round(subject.BldgAVPerSF/med-1, 4)
	st.SubjectPercentile = round(100*(float64(below)+0.5*float64(equal))/float64(len(comps)), 1)
	// From the median as shown (to the cent), so the figure is exactly the sum
	// the report prints: median × sq ft + land AV.
	st.UniformityAV = round(st.MedianBldgAVPerSF*subject.BldgSF+subject.LandAV, 0)
	st.PotentialAVReduction = max(0, round(subject.AV-st.UniformityAV, 0))
	return st
}

// ComputeStats is computeStats for callers outside the package (tools/tune).
func ComputeStats(subject Home, comps []Comp) Stats { return computeStats(subject, comps) }

// DataFlags returns the "worth double-checking" items a report for tax year
// year shows, in its order: the record checks, land, then the checks against
// peers (appended last, so earlier flags keep their places).
func DataFlags(subject Home, pool []Home, comps []Comp, year int) []Flag {
	flags := append(characteristicFlags(subject, pool, year), landFlag(subject, comps, computeStats(subject, comps))...)
	return append(flags, peerFlags(subject, pool, comps)...)
}

// evidenceComps picks the most similar comps whose building is assessed lower
// per sqft than the subject's: the ones a homeowner would cite. comps must be
// sorted nearest first.
func evidenceComps(sc Scheme, subject Home, comps []Comp) []Comp {
	var out []Comp
	for _, c := range comps {
		if c.BldgAVPerSF < subject.BldgAVPerSF {
			c.Differences = differences(sc, subject, c)
			out = append(out, c)
			if len(out) == maxEvidence {
				break
			}
		}
	}
	return out
}

// landTolerance is how far the subject's land rate may sit from the comps'
// median before we ask the owner to check it. Land rates are usually one
// flat rate per neighborhood, so any real difference stands out.
const landTolerance = 0.01

// landFlag asks the owner to check the land assessment when its rate per land
// sq ft differs from similar homes'. It states the figures only.
// The comparison uses unrounded rates: at land rates under $1, rounding to
// cents alone could cross 1%.
func landFlag(s Home, comps []Comp, st Stats) []Flag {
	var rates []float64
	for _, c := range comps {
		if r := c.LandAVPerSF(); r > 0 {
			rates = append(rates, r)
		}
	}
	subj := s.LandAVPerSF()
	if subj <= 0 || len(rates) == 0 || abs64(subj/median(rates)-1) <= landTolerance {
		return nil
	}
	// At land rates under about $1, two rates more than 1% apart can round to
	// the same cents; show a third decimal then, so the figures differ as stated.
	subjS, medS := perSF(st.SubjectLandAVPerSF), perSF(st.MedianLandAVPerSF)
	subjA, medA := arg("rate", KindPerSF, st.SubjectLandAVPerSF), arg("median", KindPerSF, st.MedianLandAVPerSF)
	if subjS == medS {
		subjS, medS = fmt.Sprintf("$%.3f", subj), fmt.Sprintf("$%.3f", median(rates))
		subjA, medA = arg("rate", KindPerSF3, subj), arg("median", KindPerSF3, median(rates))
	}
	return []Flag{{Field: "land", Message: fmt.Sprintf(
		"Please verify your land assessment. The Assessor has land AV of %s on %s sq ft, or %s per sq ft. "+
			"Similar homes' median is %s per sq ft, and land is usually assessed at one rate across a neighborhood.",
		money(s.LandAV), humanize.Comma(int64(s.LandSF)), subjS, medS),
		Phrase: ph("engine.flag.land", arg("land_av", KindMoney, s.LandAV), arg("land_sf", KindNum, int64(s.LandSF)), subjA, medA)}}
}

func pct(x float64) string { return fmt.Sprintf("%.0f%%", 100*x) }

func money(x float64) string { return "$" + humanize.Comma(int64(x+0.5)) }

func perSF(x float64) string { return fmt.Sprintf("$%.2f", x) }

// decide applies the county's tiers and explains them in plain English, with
// each reason's phrase.
func decide(sc Scheme, r *Report) (string, []string, []Phrase) {
	st, s := r.Stats, r.Subject
	n, ev := st.NumComps, len(r.Evidence)
	var why []string
	var phr []Phrase
	say := func(text string, p Phrase) {
		why = append(why, text)
		phr = append(phr, p)
	}

	if st.TooFewToCompare() {
		say(fmt.Sprintf(
			"We found only %d similar %s in your neighborhood. That's too few for a fair comparison.", n, plural(n, "home")),
			ph("engine.reason.too_few#", arg("n", KindInt, n)))
		return Weak, why, phr
	}

	gap := st.PctAboveMedian
	var rel string
	var relP Phrase
	switch {
	case InLine(gap):
		rel, relP = "in line with the median", ph("engine.rel.in_line")
	case gap > 0:
		rel, relP = pct(gap)+" above the median", ph("engine.rel.above", arg("pct", KindPct, gap))
	default:
		rel, relP = pct(-gap)+" below the median", ph("engine.rel.below", arg("pct", KindPct, -gap))
	}
	// The headline and badge already give the gap and the count, and the
	// numbers section gives LandNote, so these add only what they don't.
	say(fmt.Sprintf(
		"Your building is assessed at %s per sq ft. The median for %d similar homes in your neighborhood is %s, so yours is %s.",
		perSF(s.BldgAVPerSF), n, perSF(st.MedianBldgAVPerSF), rel),
		ph("engine.reason.rate#", arg("rate", KindPerSF, s.BldgAVPerSF), arg("n", KindInt, n),
			arg("median", KindPerSF, st.MedianBldgAVPerSF), sub("rel", relP)))
	if r.Search.Level > 0 {
		say("There weren't enough close matches, so we widened the search ("+
			r.Search.Description+"). The match is looser as a result.",
			ph("engine.reason.widened", sub("search", r.Search.DescriptionPhrase)))
	}

	// Facts only: no recommendation about whether to appeal. The verdict is an
	// internal tier (styling, and whether the guided check goes on to filing), never shown as a label.
	if AboveMedian(gap) {
		say(fmt.Sprintf(
			"Assessed at the median rate, plus your land (%s), your home would be at %s, or %s less than now.",
			money(s.LandAV), money(st.UniformityAV), money(st.PotentialAVReduction)),
			ph(ReasonMedianRate, arg("land", KindMoney, s.LandAV), arg("value", KindMoney, st.UniformityAV),
				arg("less", KindMoney, st.PotentialAVReduction)))
	}
	// A county quotes only its own published rates (Tiers.Rates); none is
	// ever borrowed from another county.
	if rates := sc.Tiers.Rates; rates != nil {
		g := Group(*st)
		// The caveat sits in the same sentence pair as the rate, so no surface can
		// quote one without the other (internal/golden's compliance tests check).
		say(fmt.Sprintf("In 2025, homeowners who appealed on their own with a building %s "+
			"got a reduction about %d%% of the time. "+
			"That's what happened to past appeals, not a prediction for any one home.", groupWords[g], rates[g]),
			ph(ReasonPastRate, sub("group", ph(groupKeys[g])), arg("rate", KindInt, rates[g])))
	}
	top := gap >= sc.Tiers.StrongGap && st.ShareLower() >= sc.Tiers.StrongShare
	switch {
	case top && n >= sc.Params.MinComps && ev >= minEvidence:
		return Strong, why, phr
	case gap >= sc.Tiers.PossibleGap && ev >= minEvidence:
		if top {
			say(fmt.Sprintf("This rests on only %d similar homes.", n), ph("engine.reason.thin#", arg("n", KindInt, n)))
		}
		return Possible, why, phr
	default:
		return Weak, why, phr
	}
}

// The keys of the reasons a surface may leave out because it says the same
// in its own words: the value at the median rate, and the past reduction
// rate.
const (
	ReasonMedianRate = "engine.reason.median_rate"
	ReasonPastRate   = "engine.reason.past_rate"
)

var groupKeys = [5]string{"engine.group.0", "engine.group.1", "engine.group.2", "engine.group.3", "engine.group.4"}

var groupWords = [5]string{
	"at least 1% above the median and above three quarters or more of similar homes",
	"at least 1% above the median but above fewer than three quarters of similar homes",
	"within 1% of the median",
	"more than 1% below the median but still above a quarter or more of similar homes",
	"more than 1% below the median and above fewer than a quarter of similar homes",
}

// groupRates: pro se reduction rates by Group, tax year 2025, which the
// tuning never saw, each home on its 2025 characteristic records
// (docs/dev/tune-2026-12-02/backtest-2025.txt). On today's records the last
// was 24.6%; on 2025's it is 24.2%.
var groupRates = [5]int{92, 84, 67, 52, 24}

// InLine reports whether a gap is within ±1% of the median. Every surface
// describes such a home as in line with (or about equal to) similar homes.
func InLine(gap float64) bool { return abs64(gap) < possibleGap }

// AboveMedian reports whether a gap is far enough above the median (1% or
// more) that reports state the value at the median rate and the difference.
func AboveMedian(gap float64) bool { return gap >= possibleGap }

// CountBelow counts the comps whose building is assessed lower per sq ft
// than s's (strictly: equal rates don't count).
func CountBelow(s Home, comps []Comp) int { return countBelow(s, comps) }

func countBelow(s Home, comps []Comp) int {
	n := 0
	for _, c := range comps {
		if c.BldgAVPerSF < s.BldgAVPerSF {
			n++
		}
	}
	return n
}

func abs64(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// Thresholds for the building-sqft outlier check.
const (
	minPeers     = 10
	sfHighFactor = 1.5
	sfLowFactor  = 1 / 1.5
)

// characteristicFlags looks for obvious record errors worth a second look.
// They're phrased as requests to verify, since the record may well be right.
// A year built after the report's tax year is implausible, since the record
// is for that year; the wall clock doesn't enter into it.
func characteristicFlags(s Home, pool []Home, year int) []Flag {
	var flags []Flag
	add := func(field string, p Phrase, msg string, args ...any) {
		flags = append(flags, Flag{Field: field, Message: fmt.Sprintf(msg, args...), Phrase: p})
	}

	// Building sqft vs. same-group homes with the same rooms and bedrooms.
	var peerSF []float64
	for _, h := range layoutPeers(s, pool) {
		peerSF = append(peerSF, h.BldgSF)
	}
	if len(peerSF) >= minPeers {
		med := median(peerSF)
		if s.BldgSF > sfHighFactor*med || s.BldgSF < sfLowFactor*med {
			add("bldg_sf", ph("engine.flag.bldg_sf", arg("sf", KindNum, int64(s.BldgSF)), arg("n", KindInt, len(peerSF)),
				arg("rooms", KindInt, s.Rooms), arg("beds", KindInt, s.Beds), arg("median", KindNum, int64(med))),
				"Please verify your building square footage. The Assessor has %s sq ft. The median for %d homes in your neighborhood with %d rooms and %d bedrooms is %s sq ft. If the record is wrong, fixing it may matter more than any comparison.",
				humanize.Comma(int64(s.BldgSF)), len(peerSF), s.Rooms, s.Beds, humanize.Comma(int64(med)))
		}
	}

	if s.Rooms > 0 && s.Beds > s.Rooms {
		add("beds", ph("engine.flag.beds", arg("beds", KindInt, s.Beds), arg("rooms", KindInt, s.Rooms)),
			"Please verify the room counts. The record has %d bedrooms but only %d rooms in total.", s.Beds, s.Rooms)
	}
	if s.FullBaths == 0 {
		add("fbath", ph("engine.flag.fbath"), "Please verify the bathroom count. The record has no full bathrooms.")
	}
	if s.YearBuilt < 1800 || s.YearBuilt > year {
		flags = append(flags, yearBuiltFlag(s.YearBuilt))
	}
	return flags
}

// yearBuiltFlag asks the owner to verify a year built the record can't mean,
// in Cook's and Lake's words alike.
func yearBuiltFlag(y int) Flag {
	return Flag{Field: "yrblt", Message: fmt.Sprintf("Please verify the year built. The record has %d.", y),
		Phrase: ph("engine.flag.yrblt", arg("year", KindInt, y))}
}
