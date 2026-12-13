package county

import (
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/illinois"
)

// Lake County, Illinois's official pages. The county's site serves automated
// readers a browser check, so each was read in the Wayback Machine (the
// snapshot date is in docs/design/multi-county.md's sources) or, for the
// Rules, in the PDF itself.
const (
	// LakeRulesURL is the Board of Review's 2026 Rules (dated 08/19/2026);
	// LakeRulesYear is their year, for the pages that name them.
	LakeRulesURL  = "https://www.lakecountyil.gov/DocumentCenter/View/91439/2026-Rules-of-the-Lake-County--Board-of-Review"
	LakeRulesYear = 2026
	// LakeSmartfileURL is the Board's e-filing portal, as the Rules name it
	// (pp. 3-4): lakecountyil.gov/smartfile.
	LakeSmartfileURL = "https://www.lakecountyil.gov/smartfile"
	// LakeDatesURL is the county's "Filing Deadlines and Decision Mailed
	// Dates" page: each township's publication date and filing deadline. The
	// county, not the Board, posts the schedule (Rules II.F).
	LakeDatesURL = "https://www.lakecountyil.gov/527/Filing-Deadlines-and-Decision-Mailed-Dat"
	// LakeAppealURL is the Board's Appeal Process page, which states the
	// one-third level of assessment ("1/3rd of the subject property's market
	// value", read in a Wayback copy, 2026-12-09); 35 ILCS 200/9-145 sets it.
	LakeAppealURL = "https://www.lakecountyil.gov/503/Appeal-Process"
	// LakeBoardPhone is the Clerk of the Board's office (Rules p. 5); the
	// Chief County Assessment Office helps with e-filing at 847-377-2050
	// (Rules p. 3).
	LakeBoardPhone = "847-377-2050"
)

// LakeTownships are the 18 assessment townships, spelled as the county's GIS
// layer spells them.
var LakeTownships = []string{
	"Antioch", "Avon", "Benton", "Cuba", "Ela", "Fremont", "Grant", "Lake Villa", "Libertyville",
	"Moraine", "Newport", "Shields", "Vernon", "Warren", "Wauconda", "Waukegan", "West Deerfield", "Zion",
}

// LakeNonReporting are the six townships whose assessors stopped reporting
// characteristics to the county in 2019. The Rules (p. 3) say appeals there
// "rely on preparing a comparable property grid found at the respective
// township assessor website". The engine holds the list (comps.Lake's
// rebuilt-home rule reads it).
var LakeNonReporting = comps.LakeNonReporting

// NonReporting reports whether township t is one of LakeNonReporting.
func NonReporting(t string) bool {
	for _, n := range LakeNonReporting {
		if strings.EqualFold(n, t) {
			return true
		}
	}
	return false
}

// LakeTownship matches a name or URL slug to one of LakeTownships.
func LakeTownship(s string) (string, bool) {
	k := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "-", " ")
	for _, t := range LakeTownships {
		if strings.ToLower(t) == k {
			return t, true
		}
	}
	return "", false
}

// Slug is a Lake township's URL path segment ("/il/lake/townships/west-deerfield").
func Slug(township string) string {
	return strings.ReplaceAll(strings.ToLower(township), " ", "-")
}

// Lake is Lake County, Illinois, hidden until launch.
var Lake = Profile{
	ID:     "lake",
	Name:   "Lake County",
	State:  "il",
	Prefix: "/il/lake",
	PIN:    PINFormat{Groups: []int{2, 2, 3, 3}},
	Scheme: comps.Lake,
	Stages: []Stage{
		{"Assessor's roll", "the Township Assessor, equalized by the Chief County Assessment Office and published by township"},
		{"Board final", "the Lake County Board of Review"},
	},
	Bodies: []Body{
		{"Township Assessor's Office (an informal review)", false, ""},
		{"Lake County Board of Review", true, LakeSmartfileURL},
		{"Illinois Property Tax Appeal Board", true, illinois.PTABURL},
	},
	Calendar: "county.LakeWindows: each township's publication date and filing deadline, from LakeDatesURL",
}

// LakeWindow is one township's Board of Review filing window for a year: the
// date its assessments were published and the last day to file.
type LakeWindow struct {
	Published, Deadline time.Time
}

// LakeSession is the year whose windows the pages describe. 2026's have all
// closed; 2027's (a reassessment year) aren't posted.
const LakeSession = 2027

// LakeWindows are the posted windows by year and township. Only dates read on
// an official county page are entered: 2027's aren't posted yet, so there are
// none. Never fill one in from a past year's pattern. Enter each date with
// LakeDate ("2027-08-25"): midnight in Chicago, whose calendar date is what
// counts; TestLakeWindows checks every entry. Once a township's are entered,
// the mail job sends its signups the "dates posted" email (internal/mail).
var LakeWindows = map[int]map[string]LakeWindow{}

// LakeDate is a posted date for LakeWindows, at midnight in Chicago. A
// malformed one is the zero time, which counts as not posted (LakePosted)
// and fails TestLakeWindows.
func LakeDate(day string) time.Time {
	t, err := time.ParseInLocation(time.DateOnly, day, chicago)
	if err != nil {
		return time.Time{}
	}
	return t
}

// chicago is the county's time zone; without the zone database (it ships
// with Go's time/tzdata otherwise), a fixed UTC-6 keeps the dates' calendar
// days.
var chicago = func() *time.Location {
	if l, err := time.LoadLocation("America/Chicago"); err == nil {
		return l
	}
	return time.FixedZone("CST", -6*3600)
}()

// LakePosted is township t's window for year when both its dates are
// entered: a half-entered one counts as not posted.
func LakePosted(t string, year int) (LakeWindow, bool) {
	w, ok := LakeWindowOf(t, year)
	return w, ok && !w.Published.IsZero() && !w.Deadline.IsZero()
}

// LakeWindowOf is township t's posted window for year, if the county has
// posted it.
func LakeWindowOf(t string, year int) (LakeWindow, bool) {
	w, ok := LakeWindows[year][t]
	return w, ok
}
