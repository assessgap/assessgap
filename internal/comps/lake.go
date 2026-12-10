package comps

import (
	"fmt"
	"strings"
)

// Lake County, Illinois's scheme (docs/design/multi-county.md). Its database
// comes from internal/lakeingest: the class is the county GIS house type code,
// or a word for a property that isn't a single-family home.

// LakeDisclaimer goes on every Lake report.
const LakeDisclaimer = "This compares assessed values (AV) from public Lake County data. " +
	"It isn't an appraisal, and it doesn't estimate what any home would sell for."

// LakeLandNote says why only the building is compared, in Lake's terms: the
// Board's rules name building value per above-ground living area as the key
// figure for these appeals (2026 Rules, p. 9).
const LakeLandNote = "We compare buildings only, by assessed value per square foot of above-ground living area, " +
	"the figure Lake County's Board of Review names for these appeals."

// LakeMaxMiles caps how far a similar home may be at every search step but
// the last: some Lake neighborhoods are large (15% of homes are in one with
// more than 500, the spike's risk 7), so "same neighborhood" alone limits
// distance only weakly. Provisional, like the tiers.
const LakeMaxMiles = 1.0

// lakeStrongGap is Lake's provisional strong tier: the gap alone. Cook's
// rank score didn't separate Lake's 2025 Board outcomes (AUC 0.49 in the
// spike); gaps of 10% or more above the median did (31–40% of those appeals
// were reduced, against about 20% otherwise). assessgap lake-backtest
// re-measures it; set it from the 2023–24 run before Lake launches.
const lakeStrongGap = 0.10

// Lake is Lake County's scheme. It quotes no rates: Lake has no published
// backtest of its own, and Cook's never apply.
var Lake = Scheme{
	Params:      lakeParams(),
	InScope:     lakeInScope,
	Group:       lakeGroup,
	ScopeSQL:    `a.class <> '' AND a.class NOT GLOB '*[^0-9]*'`,
	Unsupported: lakeUnsupported,
	ClassWords:  func(Home) string { return "the same house type" },
	GroupWords: func(h Home) string {
		if lakeGroup(h) == "one-story" {
			return "one-story homes"
		}
		return "homes of more than one story"
	},
	ClassDiff: func(string, string) string { return "a different house type" },
	// The Board's final values when the year has them, else the township
	// assessor's roll as published (the year now under appeal), as Cook
	// uses the later stage.
	Stage:      Stage{Use: "board", Else: "mailed", UseName: "board", ElseName: "assessor"},
	Tiers:      Tiers{StrongGap: lakeStrongGap, PossibleGap: possibleGap, Provisional: true},
	Valuer:     "Township Assessor",
	Disclaimer: LakeDisclaimer,
	LandNote:   LakeLandNote,
	Checks:     lakeChecks,
	Sales:      true,
	RecentSale: true,
}

// LakePreBoard is Lake's scheme on the township assessor's roll only, the
// values the Board heard: what lake-backtest scores a year's appeals on.
func LakePreBoard() Scheme {
	sc := Lake
	sc.Stage = Stage{Use: "mailed", Else: "mailed", UseName: "assessor", ElseName: "assessor"}
	return sc
}

func lakeParams() Params {
	p := DefaultParams()
	p.MaxMiles = LakeMaxMiles
	return p
}

// lakeInScope: a house type code (digits) is a single-family home the engine
// compares; lakeingest writes anything else as a word or an "X" code.
func lakeInScope(class string) bool {
	return class != "" && strings.Trim(class, "0123456789") == ""
}

// lakeGroup is the widening group: one-story homes, or homes of more than one
// story (the spike's split). "" when the stories aren't on record, so such a
// home is compared only within its house type.
func lakeGroup(h Home) string {
	switch strings.ToLower(strings.TrimSpace(h.TypeResd)) {
	case "":
		return ""
	case "1 story":
		return "one-story"
	}
	return "multi-story"
}

func lakeUnsupported(class string) string {
	switch {
	case class == "CONDO":
		return "We can't check condos yet."
	case class == "TOWNHOUSE":
		return "We can't check townhouses yet."
	case class == "DUPLEX" || strings.Contains(class, "UNIT") || class == "MULTI DWELLINGS":
		return "We can't check two-flats and other buildings with more than one home yet."
	case strings.HasPrefix(class, "X"):
		return "We check single-family homes. In the county's records, most homes of this house type are condos, " +
			"townhouses or buildings with more than one home, so we can't compare it yet."
	case class == "NONRES":
		return "This isn't a home, so we can't compare it with homes. We check single-family homes."
	}
	return "The county has no house type on record for this PIN, so there's nothing to compare it with."
}

// lakeChecks are Lake's record checks: only a year built the record can't
// mean. Lake's records have no room count (Cook's size check compares homes
// with the same rooms), and GIS leaves bedrooms and baths blank for most homes
// in some townships, so a missing count isn't a zero.
func lakeChecks(s Home, _ []Home, _ []Comp, year int) ([]Flag, []Characteristic) {
	if s.YearBuilt > 0 && (s.YearBuilt < 1800 || s.YearBuilt > year) {
		return []Flag{{Field: "yrblt", Message: fmt.Sprintf("Please verify the year built. The record has %d.", s.YearBuilt)}}, nil
	}
	return nil, nil
}
