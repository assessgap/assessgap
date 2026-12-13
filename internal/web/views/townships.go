package views

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// placesSpaced renders c and then one space, where a message ends a run of
// text that may go on.
func placesSpaced(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := c.Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, " ")
		return err
	})
}

// TownshipWindow is a township's Board of Review filing window, formatted.
type TownshipWindow struct {
	State       string // open | upcoming | closed | unscheduled
	Label       string // "Open now", "Opening soon", ...
	Group       string // the Board's group number, "" when not posted
	Open, Close string // "November 9, 2026", "" when not posted
	EvidenceDue string
	DaysLeft    string // "14 days left" or "last day"; only when open
	// EvidenceAhead: closed, and its evidence deadline is today or later.
	// Date-dependent, so out of the goldens (TestEvidenceStep).
	EvidenceAhead bool `json:"-"`
	// Decision and ReReviewClose are the Board's posted decision date and
	// re-review closing date, "" when not posted; shown once the window has
	// closed.
	Decision, ReReviewClose string
}

// orNotPosted is a posted date, or "Not posted yet".
func orNotPosted(ctx context.Context, date string) string {
	if date == "" {
		return T(ctx, "township.window.not_posted")
	}
	return date
}

// TownshipAssessor is a township's Assessor stage, formatted: its latest
// posted appeal window and its triad's reassessment years.
type TownshipAssessor struct {
	State          string // open | upcoming | closed | not-posted
	Year           string // the window's assessment year, "2026"
	Open, LastFile string // "November 3, 2026"; "" when not posted
	DaysLeft       string // only when open
	Triad          string // "the City of Chicago"
	Reassessed     string // "2024 and 2027": the years the Assessor's page states
	Next           string // the next reassessment year, "2027"
	NextDerived    bool   // Next isn't stated: it's the cycle's next year
	NextPosted     bool   // a window for Next is posted
	// ReassessmentYear: the window's year is one of the triad's reassessment
	// years, when the Assessor's "missed it" rule applies.
	ReassessmentYear bool
	AsOf             string // when the windows were checked
}

// AssessorOutcomes are a township's Assessor appeal outcomes by year.
type AssessorOutcomes struct {
	Years []AssessorYear // newest first
}

// AssessorYear is one year's Assessor appeals. A suppressed or undecided year
// has a Note and no figures.
type AssessorYear struct {
	Year                     string
	Reassessment             bool   // the township's triad was reassessed that year
	Appeals, Reduced, AvgCut string // "1,234", "29%", "8%"; AvgCut "" under 10 reductions
	Note                     string // "Fewer than 10 appeals", "Decisions not all in yet"
}

// TownshipAppeals is one filer type's Board of Review outcomes in a township.
type TownshipAppeals struct {
	Appeals, Reduced, AvgCut string // "1,234", "41%", "9%"
	Years                    string // "2023–2025"
}

// TownshipData is everything a township page shows.
type TownshipData struct {
	Name, Slug string
	// Title, Desc and Lead carry "Cook County", the window's state and its
	// date, for search results, link previews and the page's first sentence
	// (growth plan §5 item 2). Tested in TestTownshipMeta, not the goldens.
	Title, Desc, Lead string `json:"-"`
	Window            TownshipWindow
	// ResultsRev and ResultsAsOf date the Board's decision dates file:
	// "December 2, 2026".
	ResultsRev, ResultsAsOf string `json:"-"`
	ScheduleAsOf            string // when the schedule was last checked against the Board's site
	// Assessor is the Assessor stage. Its own goldens (township-assessor-*)
	// keep the Board-only township goldens as they were.
	Assessor TownshipAssessor `json:"-"`
	// CalendarAhead: the township's calendar file has a date on or after today.
	CalendarAhead bool `json:"-"`
	// AssessorOutcomes are past Assessor appeal outcomes; nil (no section)
	// until they're loaded or when the database has none. Goldened apart.
	AssessorOutcomes *AssessorOutcomes `json:"-"`
	Homes            string            // supported homes in AssessGap's copy of the data
	ProSe, Attorney  *TownshipAppeals
	Prev, Next       TownshipLink // the townships before and after it, A–Z (wrapping)
	// Nbhds are its neighborhood pages. Not in the township goldens: the
	// neighborhood pages have their own.
	Nbhds []NbhdLink `json:"-"`
}

// TownshipLink is one township in the /townships list.
type TownshipLink struct {
	Name, Slug, Dates string
}

// TownshipGroup is one status section of the /townships list.
type TownshipGroup struct {
	State, Heading string
	Townships      []TownshipLink
}

// TownshipIndex is the /townships page.
type TownshipIndex struct {
	All          []TownshipLink // every township, A–Z
	Groups       []TownshipGroup
	ScheduleAsOf string
	Lead         string // the townships open now and the next last day to file
	Desc         string `json:"-"` // the meta description; tested in TestTownshipTitlesAllStates
}
