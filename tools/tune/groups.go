package main

import "math"

// Groupings are type (b) rules: they sort homes into a few groups that a
// report could describe in one factual sentence. A trial with a grouping
// scores a home by its group first (higher is ranked first) and by the
// shipped rank within it, so the ranking measured is the one the groups imply.
//
// Each splits the report's five groups (comps.Group) by one fact on record
// before the Board decides. The order of the groups is fixed here, from the
// 2023–2024 pro se reduction rates in `tune signals` (2025 records; see
// docs/dev/tune-2026-12-02/plan.md), never from a held-out year.
type grouping struct {
	desc string
	of   func(a Appeal, r Scored) int
}

var groupings = map[string]grouping{
	// The report's five groups, as shipped: the cost of describing homes by
	// group rather than by rank, as a reference.
	"shipped5": {"the report's five groups", func(_ Appeal, r Scored) int { return 4 - r.Group }},

	// In every one of the five groups, homes whose assessment rose 40% or
	// more from last year's final value did better (2023–24: 94.9 vs about
	// 92.7, 88.0 vs 81.4, 76.1 vs 62.4, 57.5 vs 46.3, 30.3 vs 19.0), and never
	// better than the next group up, so the order is the group, then the rise.
	"rise40": {"the five groups, each split by whether the assessment rose 40% or more from last year's final value",
		func(a Appeal, r Scored) int { return 2*(4-r.Group) + b2i(rose40(a)) }},

	// Homes the report asks to check their land assessment did far worse in
	// every group (71.0, 53.9, 28.1, 34.0, 11.3 against 93.4, 83.0, 66.1,
	// 47.7, 20.2), so their groups interleave with the others by rate.
	"landflag": {"the five groups, each split by whether the report flags the land assessment, ordered by rate",
		func(_ Appeal, r Scored) int {
			land := r.Flags&flagBits["land"] != 0
			return landOrder[r.Group][b2i(land)]
		}},

	// No Board appeal on the PIN in the two prior years did better in every
	// group (94.0, 85.0, 67.5, 50.9, 22.2 against about 91.1, 80.4, 61.9,
	// 45.5, 18.9 for homes appealed before).
	"noprior": {"the five groups, each split by whether the home had no Board appeal in the two prior years",
		func(a Appeal, r Scored) int { return 2*(4-r.Group) + b2i(a.PriorAppeals == 0) }},

	// A reassessment year did better in every group (93.9, 85.2, 69.5, 50.5,
	// 21.7 against 92.5, 81.1, 61.6, 46.1, 19.2).
	"reassessed": {"the five groups, each split by whether the home's area was reassessed that year",
		func(a Appeal, r Scored) int { return 2*(4-r.Group) + b2i(reassessed(a.Triad, a.Year)) }},

	// Sales: similar homes that sold in the three years before the lien date
	// at a median assessment level of 0.95 or more (AV at least 9.5% of the
	// time-adjusted price) did a little better in groups 2–5.
	"soldlevel95": {"the five groups, each split by whether similar homes that sold were assessed at 95% or more of 10% of their prices",
		func(_ Appeal, r Scored) int {
			return 2*(4-r.Group) + b2i(!math.IsNaN(r.SoldLevel) && r.SoldLevel >= math.Log(0.95))
		}},
}

// rose40 reports whether the year's certified value is at least 40% above
// last year's final (Board) value.
func rose40(a Appeal) bool {
	dp, ok := priorChange(a)
	return ok && dp >= 0.40
}

// landOrder[group][land flag] is the rank of the cell (0 lowest), from the
// 2023–24 pro se rates: G5+land 11.3, G5 20.2, G3+land 28.1, G4+land 34.0,
// G4 47.7, G2+land 53.9, G3 66.1, G1+land 71.0, G2 83.0, G1 93.4 (G1 is
// comps.Group 0).
var landOrder = [5][2]int{
	{9, 7}, // group 0
	{8, 5}, // group 1
	{6, 2}, // group 2
	{4, 3}, // group 3
	{1, 0}, // group 4
}
