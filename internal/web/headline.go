package web

import (
	"fmt"
	"math"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
)

// The headline and the past-appeal rate, said once here for step 1, the
// details panel and the details page, so opening the details from step 1
// doesn't turn "home" into "building" or "higher" into "above" in the result
// itself (#58). The engine's explanation further down the details page keeps
// its own words; it explains the method, not the result.

// headlineParts is the one headline sentence, split so the gap ("45%
// higher") can be drawn in the gap color: pre + gap + post. gap is "" when
// the home isn't above similar homes.
func headlineParts(st *comps.Stats) (pre, gap, post string) {
	switch {
	case st == nil || st.TooFewToCompare():
		return tooFewSentence, "", ""
	case comps.InLine(st.PctAboveMedian):
		return "Your home is assessed about the same per square foot as similar homes nearby.", "", ""
	case st.PctAboveMedian > 0:
		return "Your home is assessed ", format.Pct(st.PctAboveMedian) + " higher", " per square foot than similar homes nearby."
	default:
		return "Your home is assessed " + format.Pct(math.Abs(st.PctAboveMedian)) + " lower per square foot than similar homes nearby.", "", ""
	}
}

const tooFewSentence = "We found too few similar homes nearby to compare."

// groupRate is the one past-appeal rate a home is quoted, naming its group
// and its year (#83): the 2025 reduction rate for homeowners who appealed on
// their own with a home in the same spot among similar homes. Every surface
// puts views.PastResults after it (#59). "" when there's no comparison.
func groupRate(st *comps.Stats) string {
	if st == nil || st.TooFewToCompare() {
		return ""
	}
	return fmt.Sprintf("Of homeowners who appealed on their own in 2025 with a home %s, as yours is, about %d%% got a reduction.",
		groupPlain[comps.Group(*st)], comps.GroupRate(*st))
}

// groupPlain is each comps.Group in the fewest plain words that still
// separate the groups (the engine's groupWords): the top quarter above the
// median, the rest above it, within 1% of it, below it but above the bottom
// quarter, and the bottom quarter. In round 1 of the 2026-12-04 study the
// exact wording made every persona reread it three times.
var groupPlain = [5]string{
	"near the top of similar homes",
	"above the middle of similar homes",
	"in the middle of similar homes",
	"below the middle of similar homes",
	"near the bottom of similar homes",
}
