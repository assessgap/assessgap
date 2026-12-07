// Package assessor holds Cook County Assessor facts for the first appeal
// stage: each township's reassessment triad and the Assessor's appeal windows
// as posted on its calendar. Sources and check dates are in
// docs/assessor-filing-facts.md. Edit Windows when the calendar changes.
package assessor

import (
	"strings"
	"time"
	// America/Chicago must load even on a host without zoneinfo, as in bor.
	_ "time/tzdata"
)

const (
	// CalendarURL is the Assessor's "Assessment & Appeal Calendar", the one
	// page that posts every township's window.
	CalendarURL = "https://www.cookcountyassessoril.gov/assessment-calendar-and-deadlines"
	// FileURL is the Assessor's "File an Appeal Online" page.
	FileURL = "https://www.cookcountyassessoril.gov/online-appeals"
	// ScheduleAsOf is the day Windows was last checked against CalendarURL.
	ScheduleAsOf = "2026-12-06"
	// CalendarUpdated is the calendar's own "Last updated" date at that check.
	CalendarUpdated = "2026-12-04"
)

// TriadURL is the Assessor's "Cook County Property Tax System" page, which
// lists each triad's townships and reassessment years.
const TriadURL = "https://www.cookcountyassessoril.gov/cook-county-property-tax-system"

// Triad is one of the three areas the Assessor reassesses in turn.
type Triad struct {
	Name string // "the City of Chicago", "the north suburbs", "the south and west suburbs"
	// Stated are the reassessment years TriadURL gives for it.
	Stated [2]int
	// Next is the first reassessment year after 2026. For the City it is
	// stated (2027); for the others it is the later stated year plus three,
	// from the Assessor's "occurs every three years" (Derived is true).
	Next    int
	Derived bool
}

// The triads as TriadURL lists them (checked 2026-12-06). The Assessor's
// "Cook County Township Assessors" page gives the same years and townships.
var (
	City      = Triad{"the City of Chicago", [2]int{2024, 2027}, 2027, false}
	North     = Triad{"the north suburbs", [2]int{2022, 2025}, 2028, true}
	SouthWest = Triad{"the south and west suburbs", [2]int{2023, 2026}, 2029, true}
)

// triads maps each of the 38 townships to its triad. The Assessor's page
// writes the city's as "Lakeview", "North", "South" and "West"; its
// valuation reports name them in full.
var triads = map[string]*Triad{
	"Hyde Park": &City, "Jefferson": &City, "Lake": &City, "Lake View": &City,
	"North Chicago": &City, "Rogers Park": &City, "South Chicago": &City, "West Chicago": &City,

	"Barrington": &North, "Elk Grove": &North, "Evanston": &North, "Hanover": &North, "Leyden": &North,
	"Maine": &North, "New Trier": &North, "Niles": &North, "Northfield": &North, "Norwood Park": &North,
	"Palatine": &North, "Schaumburg": &North, "Wheeling": &North,

	"Berwyn": &SouthWest, "Bloom": &SouthWest, "Bremen": &SouthWest, "Calumet": &SouthWest,
	"Cicero": &SouthWest, "Lemont": &SouthWest, "Lyons": &SouthWest, "Oak Park": &SouthWest,
	"Orland": &SouthWest, "Palos": &SouthWest, "Proviso": &SouthWest, "Rich": &SouthWest,
	"River Forest": &SouthWest, "Riverside": &SouthWest, "Stickney": &SouthWest, "Thornton": &SouthWest,
	"Worth": &SouthWest,
}

// TriadOf is township t's triad (names as in bor.Townships), or nil.
func TriadOf(t string) *Triad { return triads[t] }

// Reassessed reports whether triad tr is reassessed in year y, by its stated
// years and the three-year cycle. Back to 2021 it matches the Assessor's
// valuation reports (2021 City, 2022 North, 2023 south and west).
func (tr *Triad) Reassessed(y int) bool {
	return tr != nil && ((y-tr.Stated[0])%3+3)%3 == 0
}

var chicago = mustLoc("America/Chicago")

func mustLoc(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		return time.FixedZone("CST", -6*3600)
	}
	return l
}

// Chicago is Cook County's time zone, for calendar files and printed dates.
func Chicago() *time.Location { return chicago }

func d(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, chicago)
	if err != nil {
		panic(err) //nolint:forbidigo // d parses the hardcoded schedule at init; a bad literal must stop the program
	}
	return t
}

// Window is one township's Assessor appeal window for an assessment year:
// from the day its assessment notices are mailed (the calendar's
// "Reassessment Notice Date", the day the township opens) to the calendar's
// "Last File Date", both inclusive. A township with no posted window has no
// entry, never zero dates.
type Window struct {
	Township       string
	Year           int
	Open, LastFile time.Time
}

// Windows are the windows posted on CalendarURL, as of ScheduleAsOf. The
// calendar spells Lake View "Lakeview"; names here follow bor.Townships.
var Windows = []Window{
	// South and west suburbs, reassessed in 2026.
	{"Rich", 2026, d("2026-10-21"), d("2026-12-04")},
	{"Bloom", 2026, d("2026-11-03"), d("2026-12-17")},
	{"Orland", 2026, d("2026-09-24"), d("2026-11-06")},
	{"River Forest", 2026, d("2026-04-20"), d("2026-06-02")},
	{"Riverside", 2026, d("2026-04-24"), d("2026-06-08")},
	{"Oak Park", 2026, d("2026-05-06"), d("2026-06-18")},
	{"Berwyn", 2026, d("2026-05-20"), d("2026-07-06")},
	{"Cicero", 2026, d("2026-06-17"), d("2026-07-31")},
	{"Palos", 2026, d("2026-06-03"), d("2026-07-17")},
	{"Stickney", 2026, d("2026-06-29"), d("2026-08-12")},
	{"Lyons", 2026, d("2026-07-23"), d("2026-09-03")},
	{"Bremen", 2026, d("2026-08-12"), d("2026-09-24")},
	{"Lemont", 2026, d("2026-08-17"), d("2026-09-29")},
	{"Calumet", 2026, d("2026-08-20"), d("2026-10-02")},
	{"Worth", 2026, d("2026-09-01"), d("2026-10-15")},
	{"Proviso", 2026, d("2026-09-14"), d("2026-10-27")},
	{"Thornton", 2026, d("2026-10-08"), d("2026-11-23")},
	// North suburbs and the City of Chicago, not reassessed in 2026: the
	// Assessor still opens each township for appeals.
	{"Hanover", 2026, d("2026-10-22"), d("2026-12-07")},
	{"South Chicago", 2026, d("2026-10-30"), d("2026-12-15")},
	{"Jefferson", 2026, d("2026-09-29"), d("2026-11-12")},
	{"Norwood Park", 2026, d("2026-04-13"), d("2026-05-26")},
	{"Rogers Park", 2026, d("2026-04-17"), d("2026-06-01")},
	{"Evanston", 2026, d("2026-04-22"), d("2026-06-04")},
	{"New Trier", 2026, d("2026-05-07"), d("2026-06-22")},
	{"Lake View", 2026, d("2026-05-28"), d("2026-07-13")},
	{"Maine", 2026, d("2026-06-05"), d("2026-07-21")},
	{"Elk Grove", 2026, d("2026-06-22"), d("2026-08-04")},
	{"West Chicago", 2026, d("2026-07-10"), d("2026-08-21")},
	{"Northfield", 2026, d("2026-07-24"), d("2026-09-04")},
	{"Barrington", 2026, d("2026-08-11"), d("2026-09-23")},
	{"Hyde Park", 2026, d("2026-08-26"), d("2026-10-08")},
	{"Leyden", 2026, d("2026-08-31"), d("2026-10-14")},
	{"Wheeling", 2026, d("2026-09-09"), d("2026-10-22")},
	{"Lake", 2026, d("2026-09-16"), d("2026-10-29")},
	{"Palatine", 2026, d("2026-09-22"), d("2026-11-04")},
	{"North Chicago", 2026, d("2026-10-09"), d("2026-11-24")},
	{"Schaumburg", 2026, d("2026-10-06"), d("2026-11-19")},
	{"Niles", 2026, d("2026-10-20"), d("2026-12-03")},
}

// State of a township's Assessor window.
type State int

const (
	NotPosted State = iota // no window posted for the township
	Upcoming
	Open
	Closed
)

// Slug is the state's name in page markup: "open", "upcoming", "closed" or
// "not-posted".
func (s State) Slug() string {
	switch s {
	case Open:
		return "open"
	case Upcoming:
		return "upcoming"
	case Closed:
		return "closed"
	}
	return "not-posted"
}

// Status is a township's latest posted Assessor window relative to a moment.
type Status struct {
	Township string
	State    State
	Window   *Window // nil when NotPosted
	DaysLeft int     // Open: days until the last file date, counting today
}

// calendarDays counts the dates from a to b, comparing dates in UTC so a
// daylight-saving change doesn't lose a day (as bor.calendarDays).
func calendarDays(a, b time.Time) int {
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	return int(day(b).Sub(day(a)).Hours() / 24)
}

// Today is the calendar date at now in Chicago, at midnight there.
func Today(now time.Time) time.Time {
	now = now.In(chicago)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, chicago)
}

// StateOn is a window's state on the Chicago date of now.
func (w Window) StateOn(now time.Time) State {
	today := Today(now)
	switch {
	case today.Before(w.Open):
		return Upcoming
	case !today.After(w.LastFile):
		return Open
	}
	return Closed
}

// StatusOf reports where township t's latest posted window stands at now.
func StatusOf(t string, now time.Time) Status {
	s := Status{Township: t}
	for i := range Windows {
		w := &Windows[i]
		if !strings.EqualFold(w.Township, t) || (s.Window != nil && w.Year <= s.Window.Year) {
			continue
		}
		s.Window = w
	}
	if s.Window == nil {
		return s
	}
	s.State = s.Window.StateOn(now)
	if s.State == Open {
		s.DaysLeft = calendarDays(Today(now), s.Window.LastFile) + 1
	}
	return s
}
