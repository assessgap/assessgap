// Package illinois is the state layer: the facts the Illinois Property Tax
// Code (35 ILCS 200) sets for every county, written once and cited, so each
// county's profile states only what is its own (docs/design/multi-county.md).
package illinois

const (
	// PTABDays: an appeal to the state Property Tax Appeal Board is due within
	// 30 days of the date of the Board of Review's written notice of its
	// decision (35 ILCS 200/16-160). In Cook the count may instead run from
	// the written notice of the Board's final equalization factors, whichever
	// is later; the 30 days are the same in every county.
	PTABDays = 30
	PTABCite = "35 ILCS 200/16-160"
	// PTABURL is PTAB's "Getting started" page.
	PTABURL = "https://ptab.illinois.gov/getStarted.html"

	// BoardDays: outside Cook, a complaint to the county Board of Review is
	// due on or before 30 days after the date the township's assessments are
	// published (35 ILCS 200/16-55). A county's Board may state it its own
	// way; its profile quotes its own rules.
	BoardDays     = 30
	BoardDaysCite = "35 ILCS 200/16-55"

	// LevelCite: outside Cook, property is assessed at 33 1/3% of its fair
	// cash value (35 ILCS 200/9-145). Cook classifies property by ordinance
	// instead.
	LevelCite = "35 ILCS 200/9-145"
)
