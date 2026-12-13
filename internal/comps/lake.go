package comps

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dustin/go-humanize"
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
// distance only weakly. A judgment, not tested by the backtest: the tiers
// were set with it in place.
const LakeMaxMiles = 1.0

// lakeStrongGap is Lake's strong tier: a gap of 10% or more above the median
// (with Params.MinComps similar homes and 3 assessed lower), the gap alone.
// Set from assessgap lake-backtest on the Board's 2023, 2024 and 2025
// complaints together (docs/methodology.md; docs/dev/lake-2026-12-10/, and
// docs/dev/lake-2026-12-12/ with the held homes left out): in each year this
// tier was reduced more often than the other complaints, for self-filers
// too, on 1,186 or more complaints a year. Higher cuts (15%,
// 20%) rise smoothly with no step that would justify one, and Cook's share
// rule (above three quarters of similar homes) moved the rate by a point or
// less, so neither is used. Cook's rank score separates Lake's outcomes no better than the
// gap (AUC 0.49–0.56 for both), so it isn't used either.
//
// The possible tier stays at the 1% line every surface uses for "above the
// median" (possibleGap). It isn't a prediction: in the backtest, homes 1–10%
// above were reduced no more often than homes at or below the median. On
// Lake's pages it changes only the wording of the link to the filing steps.
const lakeStrongGap = 0.10

// LakeNonReporting are the six townships whose assessors stopped reporting
// characteristics to the county in 2019. The county's copy of their homes'
// sizes is a snapshot from about 2018 (the 2026-12 spot-check against the
// township assessors' own records): right for homes unchanged since, too
// small for homes added to or rebuilt since.
var LakeNonReporting = []string{"Cuba", "Ela", "Grant", "Libertyville", "Shields", "Vernon"}

// LakeStaleTownship is the township whose homes aren't compared at all: in
// the spot-check, 4 of 20 randomly drawn Cuba homes had a county size 6–47%
// below the township assessor's (the other five: 2 of 20 in Grant, none in
// the rest), and every miss made a home look assessed higher than it is.
const LakeStaleTownship = "Cuba"

// lakeMinSqFt is the smallest above-grade living area Lake's engine reads as
// a home's size; a smaller one is held, as the home's own figure and as a
// comparable. From the 2026 roll's 178,837 single-family homes with a size:
// 9 are under 300 sq ft (1, 1, 100, four of 156–162, 240 and 256), then the
// sizes run on without a gap from 320 (17 homes of 300–399, 117 of 400–499).
// A near-zero size put one home about 5,000 times its median in the spike's
// comparisons. 300 sits in that gap, the line the spike's review suggested.
const lakeMinSqFt = 300

// lakeRebuiltShare is the rebuilt-home rule's line: a building value under
// this share of the report year's in the earliest year on record counts as
// new, as no value then does (the spot-check's rule).
const lakeRebuiltShare = 0.2

// lakeRebuiltMinBldg is the building AV a held rebuilt home must have in the
// report year, as in the spot-check's rule: below it a "new" value is too
// small to be a new house.
const lakeRebuiltMinBldg = 20000

// lakeHold holds three kinds of home (Scheme.Hold). "cuba": every home in
// LakeStaleTownship. "size": a living area under lakeMinSqFt. "rebuilt:Y": in
// LakeNonReporting, a home whose building value first appeared after Y, the
// earliest year lake.db holds (2023 from the 2024 Data Extract): none on
// record for Y, or under lakeRebuiltShare of the report year's. Such a value
// is newer than the county's size record, which can then be an earlier
// building's. On the 2026 roll the rule matches 147 homes (131 held as
// rebuilt; Cuba's 15 and one under 300 sq ft are held for those first) and
// catches all 6 of the spot-check's targeted misses. It can't tell a rebuilt
// home from a PIN new since Y (a split or a renumbered parcel; 98 of the 131
// have no row at all for Y), so the words state only the record. It doesn't
// catch additions made between 2018 and Y.
// "size" and "rebuilt" hold single-building homes only: a parcel with more
// than one building keeps that reason (Scheme.unsupported).
// A report of year Y itself holds nothing as rebuilt (a database with one
// year, or the backtest's 2023, where the Board's final building value can
// be under a fifth of the roll it heard).
func lakeHold(bldg string) string {
	return fmt.Sprintf(`CASE
  WHEN p.township_name = '%s' THEN 'cuba'
  WHEN r.num_cards = 1 AND r.bldg_sf > 0 AND r.bldg_sf < %d THEN 'size'
  WHEN p.township_name IN ('%s') AND r.num_cards = 1 AND r.bldg_sf > 0 AND %s > %d AND a.year > (SELECT MIN(year) FROM assessment)
   AND NOT EXISTS (SELECT 1 FROM assessment b WHERE b.pin = a.pin AND b.year = (SELECT MIN(year) FROM assessment)
                   AND COALESCE(b.board_bldg, b.mailed_bldg) >= %g * %s)
  THEN 'rebuilt:' || (SELECT MIN(year) FROM assessment) || CASE WHEN EXISTS (
    SELECT 1 FROM assessment b WHERE b.pin = a.pin AND b.year = (SELECT MIN(year) FROM assessment)
      AND COALESCE(b.board_bldg, b.mailed_bldg) > 0) THEN ':low' ELSE ':none' END
END`, LakeStaleTownship, lakeMinSqFt, strings.Join(LakeNonReporting, "','"), bldg, lakeRebuiltMinBldg, lakeRebuiltShare, bldg)
}

// lakeHoldReason words lakeHold's codes as facts, with no word on whether the
// home is over-assessed.
func lakeHoldReason(code, township string, h Home, year int) Wording {
	t := arg("township", KindText, township)
	switch code {
	case "cuba":
		return wording("We can't compare homes in "+township+" Township yet. We compare homes by their size in Lake County's GIS parcel records, "+
			"and the county's size records for "+township+" haven't been updated since the township assessor stopped reporting to the county in 2019. "+
			"When we checked 20 "+township+" homes against the township assessor's own records in December 2026, the county's size was smaller for 4.",
			ph("engine.unsupported.lake_cuba", t))
	case "size":
		return wording(fmt.Sprintf("We can't compare this home. The county's record gives it %s sq ft of living space, under the %d sq ft we need to compare a home. "+
			"Please verify your home's details with the Township Assessor.", humanize.Comma(int64(h.BldgSF)), lakeMinSqFt),
			ph("engine.unsupported.lake_small_sqft", arg("sf", KindNum, int64(h.BldgSF)), arg("min", KindNum, int64(lakeMinSqFt)),
				sub("valuer", ph("engine.valuer.township_assessor"))))
	}
	// "rebuilt:Y:none" or "rebuilt:Y:low": no building value on record for
	// Y, or one under lakeRebuiltShare of the year's.
	rest := strings.TrimPrefix(code, "rebuilt:")
	y, how, _ := strings.Cut(rest, ":")
	since, _ := strconv.Atoi(y)
	why := fmt.Sprintf("The county has no building value on record for it in %d, and has one in %d.", since, year)
	key := "engine.unsupported.lake_rebuilt_none"
	if how == "low" {
		why = fmt.Sprintf("Its building value in %d was under a fifth of its %d value.", since, year)
		key = "engine.unsupported.lake_rebuilt_low"
	}
	return wording("We can't compare this home. "+why+" "+township+" Township's assessor stopped sending home records to the county in 2019, "+
		"so the size on record may be out of date.",
		ph(key, arg("since", KindInt, since), arg("year", KindInt, year), t))
}

// Lake is Lake County's scheme. It quotes no rates: its backtest sets the
// tiers, but no rate is shown, and Cook's never apply.
var Lake = Scheme{
	Params:      lakeParams(),
	InScope:     lakeInScope,
	Group:       lakeGroup,
	ScopeSQL:    `a.class <> '' AND a.class NOT GLOB '*[^0-9]*'`,
	Hold:        lakeHold,
	HoldReason:  lakeHoldReason,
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
