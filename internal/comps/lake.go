package comps

import "strings"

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
// distance only weakly. A judgment, not tested by the backtest: the tiers
// were set with it in place.
const LakeMaxMiles = 1.0

// lakeStrongGap is Lake's strong tier: a gap of 10% or more above the median
// (with Params.MinComps similar homes and 3 assessed lower), the gap alone.
// Set from assessgap lake-backtest on the Board's 2023, 2024 and 2025
// complaints together (docs/methodology.md; docs/dev/lake-2026-12-10/): in
// each year this tier was reduced more often than the other complaints, for
// self-filers too, on 1,290 or more complaints a year. Higher cuts (15%,
// 20%) rise smoothly with no step that would justify one, and Cook's share
// rule (above three quarters of similar homes) moved the rate by a point or
// less, so neither is used. Cook's rank score separates Lake's outcomes no better than the
// gap (AUC 0.49–0.55 for both), so it isn't used either.
//
// The possible tier stays at the 1% line every surface uses for "above the
// median" (possibleGap). It isn't a prediction: in the backtest, homes 1–10%
// above were reduced no more often than homes at or below the median. On
// Lake's pages it changes only the wording of the link to the filing steps.
const lakeStrongGap = 0.10

// Lake is Lake County's scheme. It quotes no rates: its backtest sets the
// tiers, but no rate is shown, and Cook's never apply.
var Lake = Scheme{
	Params:      lakeParams(),
	InScope:     lakeInScope,
	Group:       lakeGroup,
	ScopeSQL:    `a.class <> '' AND a.class NOT GLOB '*[^0-9]*'`,
	Unsupported: lakeUnsupported,
	ClassWords:  func(Home) Wording { return wording("the same house type", ph("engine.search.same_house_type")) },
	GroupWords: func(h Home) Wording {
		if lakeGroup(h) == "one-story" {
			return wording("one-story homes", ph("engine.search.one_story_homes"))
		}
		return wording("homes of more than one story", ph("engine.search.lake_multi_story_homes"))
	},
	ClassDiff: func(string, string) Wording { return wording("a different house type", ph("engine.diff.house_type")) },
	// The Board's final values when the year has them, else the township
	// assessor's roll as published (the year now under appeal), as Cook
	// uses the later stage.
	Stage:      Stage{Use: "board", Else: "mailed", UseName: "board", ElseName: "assessor"},
	Tiers:      Tiers{StrongGap: lakeStrongGap, PossibleGap: possibleGap},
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

func lakeUnsupported(class string) Wording {
	switch {
	case class == "CONDO":
		return wording("We can't check condos yet.", ph(UnsupportedCondo))
	case class == "TOWNHOUSE":
		return wording("We can't check townhouses yet.", ph("engine.unsupported.townhouse"))
	case class == "DUPLEX" || strings.Contains(class, "UNIT") || class == "MULTI DWELLINGS":
		return wording("We can't check two-flats and other buildings with more than one home yet.", ph("engine.unsupported.lake_multi"))
	case strings.HasPrefix(class, "X"):
		return wording("We check single-family homes. In the county's records, most homes of this house type are condos, "+
			"townhouses or buildings with more than one home, so we can't compare it yet.", ph("engine.unsupported.lake_x"))
	case class == "NONRES":
		return wording("This isn't a home, so we can't compare it with homes. We check single-family homes.",
			ph("engine.unsupported.lake_not_home"))
	}
	return wording("The county has no house type on record for this PIN, so there's nothing to compare it with.",
		ph("engine.unsupported.lake_no_type"))
}

// lakeChecks are Lake's record checks: only a year built the record can't
// mean. Lake's records have no room count (Cook's size check compares homes
// with the same rooms), and GIS leaves bedrooms and baths blank for most homes
// in some townships, so a missing count isn't a zero.
func lakeChecks(s Home, _ []Home, _ []Comp, year int) ([]Flag, []Characteristic) {
	if s.YearBuilt > 0 && (s.YearBuilt < 1800 || s.YearBuilt > year) {
		return []Flag{yearBuiltFlag(s.YearBuilt)}, nil
	}
	return nil, nil
}
