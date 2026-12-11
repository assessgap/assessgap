package web

import (
	"math"
	"strings"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/i18n"
)

// The headline and the past-appeal rate, said once here for step 1, the
// details panel and the details page, so opening the details from step 1
// doesn't turn "home" into "building" or "higher" into "above" in the result
// itself (#58). The engine's explanation further down the details page keeps
// its own words; it explains the method, not the result.

// headlineParts is the one headline sentence in l, split so the gap ("45%
// higher") can be drawn in the gap color: pre + gap + post. gap is "" when
// the home isn't above similar homes.
func headlineParts(l i18n.Lang, st *comps.Stats) (pre, gap, post string) {
	switch {
	case st == nil || st.TooFewToCompare():
		return tooFewSentence(l), "", ""
	case comps.InLine(st.PctAboveMedian):
		return i18n.T(l, "flow.headline.in_line"), "", ""
	case st.PctAboveMedian > 0:
		return splitWrap(i18n.Lookup(l, "flow.headline.higher"), "gap", i18n.A("pct", i18n.Pct(l, st.PctAboveMedian)))
	default:
		return i18n.T(l, "flow.headline.lower", i18n.A("pct", i18n.Pct(l, math.Abs(st.PctAboveMedian)))), "", ""
	}
}

// splitWrap is message m as plain text in three pieces: before its
// <wrap>…</wrap>, inside it, and after it.
func splitWrap(m, wrap string, args ...i18n.Arg) (pre, in, post string) {
	var b [3]strings.Builder
	at := 0
	for _, p := range i18n.Parse(m) {
		if p.Wrap == wrap {
			b[1].WriteString(i18n.Text(partsText(p.Children), args...))
			at = 2
			continue
		}
		b[at].WriteString(i18n.Text(partsText([]i18n.Part{p}), args...))
	}
	return b[0].String(), b[1].String(), b[2].String()
}

// partsText writes parsed parts back as message text, for i18n.Text.
func partsText(ps []i18n.Part) string {
	var b strings.Builder
	for _, p := range ps {
		switch {
		case p.Slot != "":
			b.WriteString("{" + p.Slot + "}")
		case p.Wrap != "":
			b.WriteString("<" + p.Wrap + ">" + partsText(p.Children) + "</" + p.Wrap + ">")
		default:
			b.WriteString(p.Text)
		}
	}
	return b.String()
}

// tooFewSentence is the headline of a home with too few similar homes.
func tooFewSentence(l i18n.Lang) string { return i18n.T(l, "flow.headline.too_few") }

func tooFewSentenceIn(l i18n.Lang) string { return i18n.T(l, "report.headline.too_few") }

// groupRate is the one past-appeal rate a home is quoted, naming its group
// and its year (#83): the 2025 reduction rate for homeowners who appealed on
// their own with a home in the same spot among similar homes. Every surface
// puts views.PastResults after it (#59). "" when there's no comparison.
func groupRate(l i18n.Lang, st *comps.Stats) string {
	if st == nil || st.TooFewToCompare() {
		return ""
	}
	return i18n.T(l, "flow.rate", i18n.A("group", i18n.T(l, groupPlain[comps.Group(*st)])),
		i18n.A("pct", i18n.Pct(l, float64(comps.GroupRate(*st))/100)))
}

// groupPlain is each comps.Group in the fewest plain words that still
// separate the groups (the engine's groupWords): the top quarter above the
// median, the rest above it, within 1% of it, below it but above the bottom
// quarter, and the bottom quarter. In round 1 of the 2026-12-04 study the
// exact wording made every persona reread it three times. Catalog keys.
var groupPlain = [5]string{
	"flow.rate.group.top",
	"flow.rate.group.above",
	"flow.rate.group.middle",
	"flow.rate.group.below",
	"flow.rate.group.bottom",
}
