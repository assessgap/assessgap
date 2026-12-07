package views

// DeadlinesData is the /deadlines page: every posted Assessor and Board of
// Review window and evidence deadline.
type DeadlinesData struct {
	Current []DeadlineRow // open now (soonest to close first), then upcoming
	Past    []DeadlineRow // most recent first; folded away
	// BORNotPosted are the townships whose Board of Review dates aren't posted.
	BORNotPosted []TownshipLink
	Calendars    []TownshipLink // every township, for its calendar file
	AssessorAsOf string         // "December 6, 2026"
	BORAsOf      string
	// NextAssessorYear is the first year with no Assessor window posted yet;
	// CityYear is the City of Chicago's next reassessment year.
	NextAssessorYear, CityYear string
}

// DeadlineRow is one window or deadline.
type DeadlineRow struct {
	State     string // open | upcoming | past
	What      string // "Assessor appeal window"
	Office    string // assessor | bor
	Dates     string // "November 3 – December 17, 2026"
	Status    string // "Open · 12 days left", "Opens in 3 days", "Past"
	Townships []TownshipLink
	Reopened  bool
	Source    string // the official page the dates come from
	Checked   string // when we last checked it
}
