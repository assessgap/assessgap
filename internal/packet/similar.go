package packet

import (
	"fmt"
	"strconv"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
)

// MostSimilar is how many of the most similar homes the evidence report sets
// beside the subject, lower and higher alike. Property Tax Appeal Board
// decisions judge a home against the range of the few comparables most like
// it, not against a median or a list of only lower-assessed homes. The
// 2026-12-06 PTAB backtest chose the count by its pre-registered rule: the
// range of the 3 most similar homes separated PTAB outcomes best of 3–6
// (docs/dev/2026-12-06-ptab-backtest.md). It is also the least the Board of
// Review, the Assessor and PTAB ask an owner to list.
const MostSimilar = 3

// Closest returns the report's most similar homes, most similar first: the
// first MostSimilar of its comps, which comps orders by similarity.
func Closest(r *comps.Report) []comps.Comp {
	return r.Comps[:min(MostSimilar, len(r.Comps))]
}

// span is where the subject's building rate sits among its closest homes.
// Rates are compared to the cent, as printed, so the sentence never says
// "above" next to two equal figures.
type span struct {
	n         int
	low, high float64 // cents, as printed
	subject   float64 // cents, as printed
	raw       float64 // the subject's rate, unrounded, for printing
	lower     int     // closest homes assessed lower per sq ft (strictly, to the cent)
}

// cents is v as printed (format.PerSF), so comparisons match the figures.
func cents(v float64) float64 {
	c, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", v), 64)
	return c
}

func spanOf(r *comps.Report) span {
	cs := Closest(r)
	s := span{n: len(cs), subject: cents(r.Subject.BldgAVPerSF), raw: r.Subject.BldgAVPerSF}
	for i, c := range cs {
		v := cents(c.BldgAVPerSF)
		if i == 0 || v < s.low {
			s.low = v
		}
		if i == 0 || v > s.high {
			s.high = v
		}
		if v < s.subject {
			s.lower++
		}
	}
	return s
}

func (s span) above() bool { return s.n > 0 && s.subject > s.high }

// sentence states the range and where the subject falls in it, as fact
// (page 2).
func (s span) sentence() string {
	head := fmt.Sprintf("The %d most similar homes have buildings assessed from %s to %s per square foot.",
		s.n, format.PerSF(s.low), format.PerSF(s.high))
	switch {
	case s.above():
		return fmt.Sprintf("%s At %s, the property is above that range, %s above the highest of them.",
			head, format.PerSF(s.raw), pctAbove(s.subject/s.high-1))
	case s.subject < s.low:
		return fmt.Sprintf("%s At %s, the property is below that range, not above it.", head, format.PerSF(s.raw))
	default:
		verb := "are"
		if s.lower == 1 {
			verb = "is"
		}
		return fmt.Sprintf("%s At %s, the property is within that range, not above it: %d of the %d %s assessed lower per square foot.",
			head, format.PerSF(s.raw), s.lower, s.n, verb)
	}
}

// short is page 1's version.
func (s span) short() string {
	where := "within, not above,"
	switch {
	case s.above():
		where = "above"
	case s.subject < s.low:
		where = "below, not above,"
	}
	return fmt.Sprintf("Its %d most similar homes are assessed %s to %s per square foot; the property is %s that range.",
		s.n, format.PerSF(s.low), format.PerSF(s.high), where)
}

// pctAbove shows a small gap to a tenth of a percent, so 0.4% isn't "0%".
func pctAbove(g float64) string {
	if g < 0.095 {
		return fmt.Sprintf("%.1f%%", 100*g)
	}
	return format.Pct(g)
}
