// Package bor holds Cook County Board of Review facts: the township filing
// calendar and official links. Sources and check dates are in
// docs/bor-filing-facts.md. Update Schedule when the Board posts new groups.
package bor

import (
	"fmt"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/illinois"
	// America/Chicago must load even on a host without zoneinfo: mustLoc's
	// fixed UTC-6 fallback is an hour off in daylight time, when groups 1-3 close.
	_ "time/tzdata"
)

const (
	PortalURL     = "https://appeals.cookcountyboardofreview.com/"
	DatesURL      = "https://www.cookcountyboardofreview.com/dates-and-deadlines"
	DecisionsURL  = "https://apps.cookcountyil.gov/BORDecisionSearch/"
	ScheduleAsOf  = "2026-12-02"
	SessionYear   = 2026
	AppealType    = "Property Over-Assessed"
	PTABDays      = illinois.PTABDays // the state layer: the same in every county
	ReReviewDays  = 3
	DecisionWeeks = "8–16"
	// ReReviewDatesURL is the Board's re-review and decision dates by township
	// (Rev. 12/2/2026), linked from its historical dates page.
	ReReviewDatesURL = "https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-11/ResultsDates_26.pdf"
)

// TaxBill is when a Board decision reaches the bill, from its how-to:
// "Decisions will be reflected in the following year's tax bill"
// (bor-filing-facts §7). Worded as a condition, so it doesn't read as a
// change that is coming (#141).
const TaxBill = "If the Board lowers your assessment, the change shows up on the following year's tax bill."

// ReReview is Board Rule 26 as a homeowner acts on it, in one place for the
// guided check, the township pages, the guides and the evidence report
// (docs/bor-filing-facts.md §7, checked 2026-12-07). The rule says only "3
// days", so the day type is stated as unsaid rather than guessed (#86).
var ReReview = fmt.Sprintf("If you disagree, you can ask the Board for a re-review within %d days of the date printed on the decision letter. "+
	"Board Rule 26 doesn't say whether those are calendar or business days. "+
	"Ask in writing (online, by fax or in person) with your complaint number and PIN, and name one of the grounds the rule lists. "+
	"New arguments aren't allowed.", ReReviewDays)

// ReReviewShort is ReReview in one clause, for the evidence report's full
// filing-steps page: the same facts, without the how.
var ReReviewShort = fmt.Sprintf("ask in writing for a re-review within %d days of the letter's date (the rule doesn't "+
	"say which kind of days), on a Rule 26 ground with no new arguments", ReReviewDays)

// CondoPhoto answers a condo owner's question about Rule 14(A)'s photo of
// "the front of the subject property": no Board page or rule says which
// front for a unit (docs/bor-filing-facts.md §10, checked 2026-12-07; #81).
// The FAQ says its staff "will help you with any aspect of your appeal", and
// gives (312) 603-5542 (§1, §10).
const CondoPhoto = "For a condo, the Board's rules don't say whether that's the front of the building or of the unit. The Board's staff help with any part of an appeal: (312) 603-5542."

// RulesURL is the Board's official rules (bor-filing-facts.md, "Rules").
const RulesURL = "https://www.cookcountyboardofreview.com/board-review-official-rules"

// LienDate is January 1 of the tax year, the date the Board's rules measure
// from.
func LienDate(year int) time.Time { return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC) }

// Rule18 reports whether a purchase on day falls in Board Rule 18's window,
// a purchase "within three years of the lien date", the "January 1st lien
// date of the subject tax year" (Rule 19(A); bor-filing-facts §5, checked
// 2026-12-11). The rule names no direction, so the window runs three years
// each way, and both ends count: a purchase on January 1 three years before
// is within three years (#183). day is a calendar date; its clock is ignored.
func Rule18(day time.Time, year int) bool {
	lien := LienDate(year)
	on := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	return !on.Before(lien.AddDate(-3, 0, 0)) && !on.After(lien.AddDate(3, 0, 0))
}

// Group is one block of townships that open and close together.
type Group struct {
	Name        string
	Townships   []string
	Open, Close time.Time // filing window, inclusive dates
	EvidenceDue time.Time
	// Reopened marks a window the Board reopened after it first closed. None
	// is posted for the 2026 session (docs/assessor-filing-facts.md §6).
	Reopened bool
}

var chicago = mustLoc("America/Chicago")

// InChicago is t in Cook County's time zone, for printing a date: the server
// runs in UTC, where the evening is already tomorrow.
func InChicago(t time.Time) time.Time { return t.In(chicago) }

func mustLoc(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		return time.FixedZone("CST", -6*3600)
	}
	return l
}

func d(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, chicago)
	if err != nil {
		panic(err) //nolint:forbidigo // d parses the hardcoded schedule at init; a bad literal must stop the program

	}
	return t
}

// Schedule is the 2026 session as posted in 2026TOWNSHIPOPEN-CLOSE.pdf.
var Schedule = []Group{
	{"1", []string{"Evanston", "New Trier", "Norwood Park", "Oak Park", "River Forest", "Riverside", "Rogers Park"},
		d("2026-08-03"), d("2026-09-01"), d("2026-09-11"), false},
	{"2", []string{"Berwyn", "Cicero", "Elk Grove", "Lake View", "Maine", "Palos"},
		d("2026-08-31"), d("2026-09-29"), d("2026-10-09"), false},
	{"3", []string{"Lyons", "Northfield", "Stickney", "West Chicago"},
		d("2026-10-08"), d("2026-11-06"), d("2026-11-16"), false},
	{"4", []string{"Barrington", "Bremen", "Calumet", "Lemont", "Hyde Park"},
		d("2026-11-09"), d("2026-12-08"), d("2026-12-18"), false},
	{"5", []string{"Lake", "Leyden", "Proviso", "Wheeling", "Worth"},
		d("2026-12-01"), d("2026-12-30"), d("2027-01-09"), false},
}

// Decision is the date the Board decided a township's appeals and the last
// day of its re-review window, as the Board posts them.
type Decision struct {
	Date, ReReviewClose time.Time
}

const (
	// ResultsRev is the revision of ReReviewDatesURL that Decisions copies,
	// and ResultsAsOf the day it was last checked (docs/bor-filing-facts.md §7).
	ResultsRev  = "2026-12-02"
	ResultsAsOf = "2026-12-08"
)

// Decisions are the 2026 session's posted "Decision Date" and "Re-Review
// Closing" columns of ReReviewDatesURL, by group: every township in a group
// has the same row. A group that isn't here has none posted. Never filled in
// from the usual gap after a close.
var Decisions = map[string]Decision{
	"1": {d("2026-10-26"), d("2026-10-28")},
	"2": {d("2026-12-02"), d("2026-12-04")},
}

// DecisionOf is township t's posted decision dates, if the Board has posted them.
func DecisionOf(t string) (Decision, bool) {
	st := StatusOf(t, time.Time{})
	if st.Group == nil {
		return Decision{}, false
	}
	dec, ok := Decisions[st.Group.Name]
	return dec, ok
}

// Townships are Cook County's 38 assessment townships, spelled as the
// Assessor's parcel data spells them (the city's are "North Chicago",
// "South Chicago" and so on).
var Townships = []string{
	"Barrington", "Berwyn", "Bloom", "Bremen", "Calumet", "Cicero", "Elk Grove", "Evanston",
	"Hanover", "Hyde Park", "Jefferson", "Lake", "Lake View", "Lemont", "Leyden", "Lyons",
	"Maine", "New Trier", "Niles", "North Chicago", "Northfield", "Norwood Park", "Oak Park", "Orland",
	"Palatine", "Palos", "Proviso", "Rich", "River Forest", "Riverside", "Rogers Park", "Schaumburg",
	"South Chicago", "Stickney", "Thornton", "West Chicago", "Wheeling", "Worth",
}

// Slug is a township's URL path segment on the site ("/il/cook/townships/lake-view"),
// used by the pages and the emails that link to them.
func Slug(township string) string {
	return strings.ReplaceAll(strings.ToLower(township), " ", "-")
}

// LookupTownship matches a typed name ("lakeview", "new trier") to one of
// Townships, ignoring case, spaces and a trailing "Township".
func LookupTownship(name string) (string, bool) {
	key := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.TrimSuffix(s, "township")
		return strings.ReplaceAll(s, " ", "")
	}
	k := key(name)
	for _, t := range Townships {
		if key(t) == k {
			return t, true
		}
	}
	return "", false
}

// State of a township's filing window.
type State int

const (
	Unscheduled State = iota // dates not posted yet: owners can pre-register
	Upcoming
	Open
	Closed
)

// Slug is the state's name in page markup, styles and links: "open",
// "upcoming", "closed" or "unscheduled".
func (s State) Slug() string {
	switch s {
	case Open:
		return "open"
	case Upcoming:
		return "upcoming"
	case Closed:
		return "closed"
	}
	return "unscheduled"
}

// Status is a township's window relative to a moment in time.
type Status struct {
	Township string
	State    State
	Group    *Group
	DaysLeft int // Open: days until close, counting today
}

// calendarDays counts the dates from a to b. Dividing the hours between two
// Chicago midnights by 24 would come out a day short across the spring
// daylight-saving change, so the dates are compared in UTC instead.
func calendarDays(a, b time.Time) int {
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	return int(day(b).Sub(day(a)).Hours() / 24)
}

// EvidenceAhead reports whether g's evidence deadline is today or later in
// Chicago: appeals filed before a close still upload until then.
func EvidenceAhead(g *Group, now time.Time) bool {
	return g != nil && now.In(chicago).Format(time.DateOnly) <= g.EvidenceDue.Format(time.DateOnly)
}

// StatusOf reports where township t's window stands at now.
func StatusOf(t string, now time.Time) Status {
	s := Status{Township: t}
	now = now.In(chicago)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, chicago)
	for i := range Schedule {
		g := &Schedule[i]
		for _, name := range g.Townships {
			if !strings.EqualFold(name, t) {
				continue
			}
			s.Group = g
			switch {
			case today.Before(g.Open):
				s.State = Upcoming
			case !today.After(g.Close):
				s.State = Open
				s.DaysLeft = calendarDays(today, g.Close) + 1
			default:
				s.State = Closed
			}
			return s
		}
	}
	return s
}
