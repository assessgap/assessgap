package i18n

// /deadlines: every appeal window and evidence deadline the Cook County
// Assessor and the Board of Review have posted. The calendar files (.ics)
// it links stay in English.
func init() {
	add(En, Catalog{
		"deadlines.title": "Cook County Assessor and Board of Review appeal deadlines",
		// The search description. {year}: the next year, 2027.
		"deadlines.desc":            "Every Cook County Assessor and Board of Review appeal deadline posted so far, by township, with the official source. The Assessor hasn't posted {year} dates yet.",
		"deadlines.crumb.deadlines": "Deadlines",
		"deadlines.h1":              "Cook County property tax appeal deadlines",
		"deadlines.intro":           "Every appeal window and evidence deadline the Cook County Assessor and the Board of Review have posted. Each township has its own dates at each office. What's open comes first, then what's coming, soonest first.",
		// <link>: the guide on the two offices.
		"deadlines.order":         "Each year the Assessor's window for a township comes first, then the Board of Review's. You don't have to appeal at the Assessor before the Board. <link>How the two offices differ</link>",
		"deadlines.find_township": "Don't know your township? Find it by address",
		"deadlines.calendars":     "Calendar files by township",
		"deadlines.current":       "Open now and coming up",
		"deadlines.none":          "Nothing is open, and nothing ahead is posted.",
		// {year}: 2027. {city_year}: the City of Chicago's next reassessment year.
		"deadlines.next_year.heading": "{year} Assessor dates: not posted yet",
		"deadlines.next_year.body":    "The Assessor hasn't posted any {year} dates (checked {date}). It opens every township for appeals each year. The City of Chicago's eight townships are also reassessed in {city_year}.",
		// The offices' own pages, where the dates come from.
		"deadlines.source.assessor": "The Assessor's calendar",
		"deadlines.source.bor":      "The Board's dates and deadlines",
		// English says "townships" for one too, as the page always has.
		"deadlines.not_posted.heading#one":   "Board of Review dates not posted yet ({n} townships)",
		"deadlines.not_posted.heading#other": "Board of Review dates not posted yet ({n} townships)",
		"deadlines.not_posted.body":          "Checked {date}. You can pre-register with the Board before a township opens.",
		"deadlines.preregister":              "Pre-register with the Board",
		"deadlines.calendars_body":           "Each file has the township's posted dates as all-day events for your calendar. It doesn't update itself, so download it again when new dates are posted.",
		// A folded list's summary. {n}: how many.
		"deadlines.past":     "Past windows and deadlines ({n})",
		"deadlines.reopened": "Reopened",
		// After the source's link: "The Assessor's calendar, checked December 6, 2026".
		"deadlines.checked": "checked {date}",
		// What a row is. {group}: the Board's group number.
		"deadlines.what.assessor": "Assessor appeal window",
		"deadlines.what.evidence": "Board of Review evidence deadline, group {group}",
		"deadlines.what.bor":      "Board of Review filing window, group {group}",
		// A row's state, counted in days from today.
		"deadlines.status.opens_in#one":   "Opens in {n} day",
		"deadlines.status.opens_in#other": "Opens in {n} days",
		"deadlines.status.past":           "Past",
		"deadlines.status.due_today":      "Due today",
		"deadlines.status.due_tomorrow":   "Due tomorrow",
		"deadlines.status.due_in#one":     "Due in {n} day",
		"deadlines.status.due_in#other":   "Due in {n} days",
		// An open window. {days_left}: window.days_left, counting today, as
		// the township pages: "21 days left", "last day".
		"deadlines.status.open": "Open · {days_left}",
		// A township's calendar file link: its name, and for screen readers
		// what the link downloads.
		"deadlines.calendar_link": "{name}<sr> calendar file</sr>",
	})
}
