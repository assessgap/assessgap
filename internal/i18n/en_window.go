package i18n

// The township's appeal windows as the website words them: the report's
// banner, the township pages' labels, titles and descriptions, /townships'
// first sentence, the Assessor's window and the Board's decision dates.
// {township} is a township's name alone ("Hyde Park"); "Township" is part of
// the message. {year} is a year ("2026"). Dates come formatted.
func init() {
	add(En, Catalog{
		// The report page's banner, by the township's Board of Review window.
		// {date}, {open}, {close}: a month and day ("December 8").
		"window.banner.open":             "{township} Township is open for Board of Review appeals. File by {date} ({days_left}).",
		"window.banner.upcoming":         "{township} Township opens for Board of Review appeals on {open} and closes on {close}.",
		"window.banner.closed":           "{township} Township's {year} Board of Review window closed on {date}. Leave your email below and we'll tell you when the next one opens.",
		"window.banner.not_posted":       "The Board of Review hasn't posted {township} Township's dates yet. You can pre-register with the Board now, or leave your email below and we'll tell you when it opens.",
		"window.banner.portal_link":      "Go to the Board's filing portal",
		"window.banner.dates_link":       "Board of Review dates",
		"window.banner.preregister_link": "Pre-register with the Board",

		// Days left in an open window, in parentheses after its last day.
		"window.days_left#one":   "last day",
		"window.days_left#other": "{n} days left",

		// A list of names: {list} is the items so far, {item} the next one.
		"window.list.comma": "{list}, {item}",
		"window.list.and":   "{list} and {item}",

		// The Assessor's stage. {first}, {second}: the years the township
		// was last reassessed.
		"window.assessor.reassessed": "{first} and {second}",
		// The guided check's line while the Assessor's window is open. {date}
		// is the last day to file there, with the year.
		"window.assessor.open": "{township} Township is open for appeals at the Cook County Assessor, a separate office from the Board of Review, until {date} ({days_left}).",

		// A township page's title (for search results and link previews),
		// while only the Assessor takes appeals. Each is shorter than the one
		// before; the first that fits is used. {date} is short ("Dec 30, 2026").
		"window.meta.assessor.title1": "{township} Township (Cook County) Assessor appeal deadline: {date}",
		"window.meta.assessor.title2": "{township} Township (Cook Co.) Assessor appeal deadline: {date}",
		"window.meta.assessor.title3": "{township} Township (Cook Co.) Assessor appeals due {date}",
		"window.meta.assessor.title4": "{township} Township (Cook Co.) Assessor deadline {date}",
		"window.meta.assessor.title5": "{township} Twp (Cook Co.) Assessor deadline {date}",
		"window.meta.assessor.title6": "{township} Township Assessor appeal deadline: {date}",
		"window.meta.assessor.title7": "{township} Township Assessor appeals due {date}",
		// A township page's first sentence and description while only the
		// Assessor takes appeals. {date} has the year.
		"window.meta.assessor.lead":             "{township} Township, Cook County, is open for appeals at the Cook County Assessor until {date}.",
		"window.meta.assessor.desc":             "{township} Township, Cook County, is open for appeals at the Assessor until {date}.",
		"window.meta.assessor.board_not_posted": "The Board of Review hasn't posted its {year} dates yet.",
		"window.meta.assessor.board_upcoming":   "Board of Review appeals open {date}.",
		"window.meta.assessor.board_closed":     "The Board of Review's {year} window closed on {date}.",
		// Added to a township page's description when it fits.
		"window.meta.desc_more_long":  "Past appeal outcomes, and how to file on your own.",
		"window.meta.desc_more_short": "Past appeal outcomes.",

		// A township page's first sentence (also its description) and title
		// while the Board's window is open. Titles: shorter each time.
		"window.meta.open.lead":   "{township} Township, Cook County, is open for Board of Review appeals until {close}. Evidence is due {evidence}.",
		"window.meta.open.title1": "{township} Township (Cook County) appeal deadline: {date}",
		"window.meta.open.title2": "{township} Township (Cook Co.) appeal deadline: {date}",
		"window.meta.open.title3": "{township} Township (Cook Co.) appeals due {date}",
		"window.meta.open.title4": "{township} Township appeal deadline: {date}",

		// …before the Board's window opens. In titles, {open} drops its year
		// when the window opens and closes in the same year ("Jan 5").
		"window.meta.upcoming.lead":   "{township} Township, Cook County, opens for Board of Review appeals on {open}. The last day to file is {close}.",
		"window.meta.upcoming.title1": "{township} Township (Cook County) appeals open {open}, deadline {close}",
		"window.meta.upcoming.title2": "{township} Township (Cook Co.) appeals open {open}, deadline {close}",
		"window.meta.upcoming.title3": "{township} Township (Cook Co.) appeals: {open} to {close}",
		"window.meta.upcoming.title4": "{township} Township (Cook Co.) appeals open {open}",
		"window.meta.upcoming.title5": "{township} Township appeals open {open}, deadline {close}",
		"window.meta.upcoming.title6": "{township} Township appeals: {open} to {close}",

		// …after the Board's window closed.
		"window.meta.closed.lead": "{township} Township, Cook County: the Board of Review's {year} appeal window closed on {date}.",
		// After the closed lead, while the evidence deadline is ahead.
		"window.meta.closed.evidence": "If you filed before it closed, evidence is due {date}.",
		"window.meta.closed.title1":   "{township} Township (Cook County) appeals closed {date}",
		"window.meta.closed.title2":   "{township} Township (Cook Co.) appeals closed {date}",
		"window.meta.closed.title3":   "{township} Township (Cook Co.) appeals ended {date}",
		"window.meta.closed.title4":   "{township} Township appeals closed {date}",

		// …while the Board hasn't posted the township's dates. {checked} is
		// the date we last checked the Board's schedule.
		"window.meta.not_posted.desc":        "The Cook County Board of Review hasn't posted {township} Township's {year} appeal dates yet (checked {checked}).",
		"window.meta.not_posted.preregister": "You can pre-register with the Board now.",
		"window.meta.not_posted.title1":      "{township} Township (Cook County) appeal dates not posted yet",
		"window.meta.not_posted.title2":      "{township} Township (Cook Co.) appeal dates not posted yet",
		"window.meta.not_posted.title3":      "{township} Township (Cook Co.) appeal dates not posted",
		"window.meta.not_posted.title4":      "{township} Township appeal dates not posted yet",

		// /townships' first sentence and description. {date}: today, with
		// the year; {next}: the soonest last day to file.
		"window.townships.all":              "Board of Review appeal dates for all 38 townships.",
		"window.townships.none_open":        "As of {date}, no Cook County township is open for Board of Review appeals.",
		"window.townships.next_opens":       "The next opens on {date}.",
		"window.townships.unposted":         "The Board hasn't posted dates for {n} of the 38 yet.",
		"window.townships.open_count#one":   "As of {date}, 1 township is open for Cook County Board of Review appeals. The next last day to file is {next}.",
		"window.townships.open_count#other": "As of {date}, {n} townships are open for Cook County Board of Review appeals. The next last day to file is {next}.",
		// {townships}: the open townships' names, as a list.
		"window.townships.open_list": "As of {date}, open for Cook County Board of Review appeals: {townships}. The next last day to file is {next}.",

		// A township page's label for the Board's window.
		"window.label.open":       "Open now",
		"window.label.upcoming":   "Opening soon",
		"window.label.closed":     "Closed for the {year} session",
		"window.label.not_posted": "Dates not posted yet",

		// The guided check's last step, on when the Board decides, after the
		// township's window closed. {weeks}: "8–16".
		"window.decision.posted":     "For the {year} session, the Board posted {decision} as {township} Township's decision date and {rereview} as its re-review closing date.",
		"window.decision.not_posted": "The Board hasn't posted a decision date for {township} Township's {year} session yet. It decides {weeks} weeks after a township closes.",
	})
}
