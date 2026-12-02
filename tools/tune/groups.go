package main

// Groupings are type (b) rules: they sort homes into a few groups that a
// report could describe in one factual sentence. A trial with a grouping
// scores a home by its group first (higher is ranked first) and by the
// shipped rank within it, so the ranking measured is the one the groups imply.
type grouping struct {
	desc string
	of   func(a Appeal, r Scored) int
}

var groupings = map[string]grouping{
	// The report's five groups (comps.Group), as shipped: the cost of
	// describing homes by group rather than by rank, as a reference.
	"shipped5": {"the report's five groups", func(_ Appeal, r Scored) int { return 4 - r.Group }},
}
