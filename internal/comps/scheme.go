package comps

import "strings"

// Scheme is the comparison half of a county's profile: what the engine must
// know about one county's data and Board to compare its homes. The county
// profile (internal/county) holds the rest: names, PINs, filing steps and
// sources. docs/design/multi-county.md explains the split.
//
// Cook is the scheme every report used before a second county; its values
// are the engine's rules as they were, so a Cook report doesn't change.
// Generalize a field here only when a second county needs it (the rule of
// three in docs/design/multi-county.md).
type Scheme struct {
	// Params are the search steps and similarity weights.
	Params Params

	// The class scheme. InScope says whether a class is compared at all,
	// Group names a home's widening group (a subject whose group is "" never
	// widens past its own class),
	// and ScopeSQL is the same filter as InScope on assessment a, for the
	// pool query. Unsupported explains an out-of-scope class to the owner.
	InScope     func(class string) bool
	Group       func(h Home) string
	ScopeSQL    string
	Unsupported func(class string) Wording
	// ClassWords and GroupWords name the strict and the widened search steps
	// in the report's description ("class 203", "one-story homes"), and
	// ClassDiff a comparable's class unlike the subject's in its differences.
	ClassWords func(h Home) Wording
	GroupWords func(h Home) Wording
	ClassDiff  func(comp, subject string) Wording

	// Hold is an SQL expression on assessment a, res_char r and parcel p
	// naming why an in-scope home's record can't be compared (a code), or
	// NULL; bldg is the stage's building AV. A held subject gets
	// HoldReason's words instead of a comparison, and a held home is never
	// a comparable, so its size can't move anyone's median. nil holds none.
	Hold       func(bldg string) string
	HoldReason func(code, township string, h Home, year int) Wording

	// Stage is which assessed value a report compares.
	Stage Stage

	// Tiers are the internal tiers (styling, and whether the PDF and the
	// filing path are offered). Never shown as labels.
	Tiers Tiers

	// Valuer is who sets the values, as a sentence's subject after "The":
	// "Assessor" (Cook), "township assessor" (Lake).
	Valuer string
	// Disclaimer goes on every report; LandNote says why only the building
	// is compared.
	Disclaimer, LandNote string

	// Checks are the report's please-verify flags and on-file table, by what
	// the county's records hold (Cook's checks against peers need a room
	// count).
	Checks func(subject Home, pool []Home, comps []Comp, year int) ([]Flag, []Characteristic)

	// What else a report carries beyond the comparison, by what the county
	// publishes: tax-bill exemptions (Exemptions: Cook's PTAXSIM), the
	// neighborhood's Board outcomes (NbhdOutcomes: only where a backtest has
	// been published for the county), recorded sales (Sales), and the most
	// recent one as its own fact when it falls in the Board's window for a
	// sale (RecentSale).
	Exemptions, NbhdOutcomes, Sales, RecentSale bool
	// SalesUnsupported loads recorded sales for a parcel the engine can't
	// compare too: Cook's Board Rule 18 on a recent purchase applies to any
	// appeal (#183).
	SalesUnsupported bool
}

// Stage picks a report's assessed value from the assessment table's stages:
// Use when it is on record for the year, else Else. The names are
// Report.AVStage's values.
type Stage struct {
	Use, Else         string // column prefixes: "mailed", "certified", "board"
	UseName, ElseName string
}

// Tiers are the cut points for the internal tiers. A report is strong when
// the subject is at least StrongGap above the median and above at least
// StrongShare of its similar homes, with Params.MinComps similar homes and
// MinEvidence assessed lower; possible when it is at least PossibleGap above
// the median with MinEvidence assessed lower.
type Tiers struct {
	StrongGap, StrongShare, PossibleGap float64
	// Rates are the quoted Board reduction rates by Cook's five groups
	// (comps.Group), from a published backtest of the county's own outcomes;
	// nil means none is quoted. A county never quotes another county's rates.
	// One whose backtest buckets homes differently adds its own shape then.
	Rates *[5]int
}

// Cook is Cook County's scheme: the engine's rules as every Cook report has
// always run them.
var Cook = Scheme{
	Params:      defaults,
	InScope:     InScope,
	Group:       func(h Home) string { return classGroup[h.Class] },
	ScopeSQL:    `a.class IN ('` + strings.Join(ScopeClasses(), "','") + `')`,
	Unsupported: unsupportedReason,
	ClassWords: func(h Home) Wording {
		return wording("class "+h.Class, ph("engine.search.class", arg("class", KindText, h.Class)))
	},
	GroupWords: func(h Home) Wording {
		return wording(classGroup[h.Class]+" homes", ph(groupHomesKeys[classGroup[h.Class]]))
	},
	ClassDiff: func(c, s string) Wording {
		return wording("class "+c+" vs "+s, ph("engine.diff.class", arg("theirs", KindText, c), arg("yours", KindText, s)))
	},
	Stage:      Stage{Use: "certified", Else: "mailed", UseName: "certified", ElseName: "mailed"},
	Tiers:      Tiers{StrongGap: possibleGap, StrongShare: strongShare, PossibleGap: possibleGap, Rates: &groupRates},
	Valuer:     "Assessor",
	Disclaimer: Disclaimer,
	LandNote:   LandNote,
	Checks:     cookChecks,
	Exemptions: true, NbhdOutcomes: true, Sales: true, SalesUnsupported: true,
}

// groupHomesKeys name each class group's homes, for the search description.
var groupHomesKeys = map[string]string{
	"one-story": "engine.search.one_story_homes", "multi-story": "engine.search.multi_story_homes",
	"townhome": "engine.search.townhome_homes",
}

// cookChecks are the record checks and the checks against peers, with the
// on-file table they're placed on.
func cookChecks(s Home, pool []Home, comps []Comp, year int) ([]Flag, []Characteristic) {
	flags := DataFlags(s, pool, comps, year)
	return flags, onFile(s, pool, comps, flags)
}

// homeColumns selects a Home with the scheme's stage: the Use value when the
// year has one, else the Else, the split from the same stage.
func (sc Scheme) homeColumns() string {
	e, l := "a."+sc.Stage.Else, "a."+sc.Stage.Use
	return `
	a.pin,
	COALESCE(p.address, ''),
	a.class,
	COALESCE(` + l + `, ` + e + `),
	CASE WHEN ` + l + ` IS NOT NULL THEN ` + l + `_bldg ELSE ` + e + `_bldg END,
	CASE WHEN ` + l + ` IS NOT NULL THEN ` + l + `_land ELSE ` + e + `_land END,
	r.bldg_sf, r.land_sf, r.yrblt, r.rooms, r.beds, r.fbath, r.hbath,
	r.type_resd, r.ext_wall, r.bsmt, r.bsmt_fin, r.air, r.frpl, r.garage, r.num_cards,
	p.lat, p.lon`
}

// holdSQL is the scheme's Hold on its stage's building AV, or NULL.
func (sc Scheme) holdSQL() string {
	if sc.Hold == nil {
		return "NULL"
	}
	l, e := "a."+sc.Stage.Use, "a."+sc.Stage.Else
	return "(" + sc.Hold("CASE WHEN "+l+" IS NOT NULL THEN "+l+"_bldg ELSE "+e+"_bldg END") + ")"
}
