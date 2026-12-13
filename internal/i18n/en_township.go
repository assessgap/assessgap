package i18n

// The townships list (/townships) and each township's page
// (/townships/<slug>). {name} is always a township's name ("Worth",
// "Lake View"), which stays in English; a date is already written in the
// page's language.
func init() {
	add(En, Catalog{
		// /townships
		"township.index.title": "Cook County property tax appeal dates by township",
		"township.index.h1":    "Board of Review appeal dates by township",
		"township.index.intro": "The Cook County Board of Review opens each of the county's 38 townships for appeals each session, for at least 30 days. Pick your township for its dates, recent appeal outcomes and how to file on your own.",
		// {year}: the Board's session year, 2026. <link>: the Board's own page, which opens in a new tab.
		"township.index.source":    "From the Board's {year} schedule, checked {date}. <link>The Board's dates and deadlines</link>",
		"township.index.az":        "All 38 townships, A–Z",
		"township.index.find":      "Find your township",
		"township.index.find_help": "Not sure which township you're in? Search your address to open its township's page.",
		// The links to each status group, for screen readers.
		"township.index.status_nav":  "Townships by appeal status",
		"township.index.preregister": "You can pre-register with the Board before your township opens.",
		// The status groups' headings.
		"township.group.open":        "Open now",
		"township.group.upcoming":    "Opening soon",
		"township.group.unscheduled": "Dates not posted yet",
		"township.group.closed":      "Closed for the {year} session",
		// A township's line in the list. {days_left}: "14 days left", "last day".
		"township.row.open":        "Closes {date} ({days_left})",
		"township.row.upcoming":    "Opens {open}, closes {close}",
		"township.row.closed":      "Closed {date}",
		"township.row.unscheduled": "The Board hasn't posted dates yet",

		// A township's page.
		"township.page.h1":    "{name} Township property tax appeals",
		"township.page.intro": "Assessor and Board of Review dates for {name} Township, recent appeal outcomes, and how to file at the Board on your own.",
		// <link>: back to /townships.
		"township.page.not_this":   "Not {name}? <link>Appeal dates by township →</link>",
		"township.page.check_home": "Check a home in {name}",
		// The links to the townships before and after this one, for screen readers.
		"township.page.other_nav": "Other townships",
		"township.page.all_dates": "Appeal dates by township",

		// The email signup's heading and first line.
		"township.notify.title_closed": "Get an email when {name} opens again",
		"township.notify.title_open":   "Get {name}'s dates by email",
		"township.notify.title":        "Get an email when {name} opens",
		"township.notify.intro_open":   "{name} Township is open for appeals until {date}.",
		"township.notify.intro":        "We'll write when the Board of Review opens {name} Township for appeals.",

		// The Board of Review's filing window. {year}: the session, 2026.
		"township.window.heading":         "Board of Review filing window, {year} session",
		"township.window.opens":           "Opens",
		"township.window.closes":          "Closes",
		"township.window.evidence":        "Evidence deadline",
		"township.window.schedule_source": "From the Board's posted schedule (group {group}), checked {date}.",
		"township.window.no_dates":        "The Board opens a township once the Assessor finishes it, and doesn't set dates in advance.",
		"township.window.decision":        "Decision date",
		"township.window.rereview":        "Re-review closing",
		"township.window.not_posted":      "Not posted yet",
		// {rev}: the date the Board revised its file.
		"township.window.results_source": "From the Board's posted re-review and decision dates (revised {rev}), checked {date}.",
		"township.window.results_link":   "The Board's dates (PDF)",
		// {year}: the next year, 2027.
		"township.window.next":        "Next for {name}: the Cook County Assessor's {year} window, then the Board's {year} session. Neither office has posted {year} dates yet.",
		"township.window.file_portal": "File on the Board's portal",
		"township.window.preregister": "Pre-register with the Board",
		"township.window.board_dates": "The Board's dates and deadlines",

		// The Cook County Assessor's window.
		"township.assessor.heading":          "Cook County Assessor appeal window",
		"township.assessor.heading_year":     "Cook County Assessor appeal window, {year}",
		"township.assessor.opens":            "Opens",
		"township.assessor.opened":           "Opened",
		"township.assessor.label_open":       "Open until {date}",
		"township.assessor.label_upcoming":   "Opens {date}",
		"township.assessor.label_closed":     "Closed {date}",
		"township.assessor.label_not_posted": "Dates not posted yet",
		"township.assessor.last_day":         "Last day to file",
		// The three areas the Assessor reassesses in turn, as {triad} below.
		"township.triad.city":       "the City of Chicago",
		"township.triad.north":      "the north suburbs",
		"township.triad.south_west": "the south and west suburbs",
		// {years}: "2024 and 2027".
		"township.assessor.triad":           "{name} is in {triad}. Its reassessment years are {years}.",
		"township.assessor.triad_cycle":     "The Assessor reassesses each area every three years, which puts the next one in {year}.",
		"township.assessor.triad_notice":    "When {name} opens in {year}, owners get a reassessment notice in the mail, and the last day to file is printed on it.",
		"township.assessor.next_not_posted": "The Assessor hasn't posted {name}'s next dates yet. It opens every township for appeals once a year.",
		"township.assessor.missed":          "The Assessor says that if you miss your window in a reassessment year, you can appeal the following year when your township opens.",
		"township.assessor.order":           "Each year the Assessor's window comes first, then the Board of Review's. You don't have to appeal at the Assessor before the Board: the Board says you're at no disadvantage whether the Assessor granted or denied a reduction. After a Board decision, you can go on to the state Property Tax Appeal Board or the circuit court.",
		"township.assessor.source":          "From the Assessor's calendar, checked {date}.",
		"township.assessor.file_online":     "The Assessor's online appeals",
		"township.assessor.calendar":        "The Assessor's calendar",
		"township.assessor.differ":          "How the two offices differ",
		// The calendar file's link (the file itself stays in English).
		"township.assessor.ics_ahead":     "{name}'s dates for your calendar (.ics)",
		"township.assessor.ics_past":      "{name}'s past dates (.ics)",
		"township.assessor.all_deadlines": "Every township's deadlines",
		"township.assessor.ics_all_past":  "Every date in {name}'s file has passed. Download it again once new dates are posted.",

		// The county's data on the township.
		"township.facts.heading": "{name} Township in the county data",
		// {homes}: a count, "12,345".
		"township.facts.homes":    "<strong>{homes}</strong> single-family homes and townhomes (classes 202–210, 234, 278 and 295). We can check most of them. A few, like parcels with more than one building, not yet.",
		"township.facts.outcomes": "Recent Board of Review outcomes",
		// The outcomes tables' column headings.
		"township.facts.col_filed_by": "Filed by",
		"township.facts.col_appeals":  "Appeals",
		"township.facts.col_reduced":  "Got a reduction",
		"township.facts.col_avg_cut":  "Average reduction",
		"township.facts.row_pro_se":   "Filed on their own (pro se)",
		"township.facts.row_attorney": "Filed by an attorney",
		// {years}: "2023–2025". {past_results}: the sentence frame.past_results.
		"township.facts.source":     "Board of Review decisions from the county's open data, tax years {years}, for homes other than condos. The average reduction counts only appeals that got one, as a share of assessed value. {past_results}",
		"township.facts.no_records": "We don't have recent Board of Review appeal records for {name} Township.",

		// The Assessor's outcomes by year, folded.
		"township.outcomes.summary":      "Assessor appeal outcomes by year",
		"township.outcomes.col_year":     "Year",
		"township.outcomes.reassessment": "reassessment",
		// For screen readers, in place of a dash.
		"township.outcomes.few_cuts":       "Fewer than 10 reductions",
		"township.outcomes.note_undecided": "Decisions not all in yet",
		"township.outcomes.note_few":       "Fewer than {n} appeals",
		// {past_results}: the sentence frame.past_results.
		"township.outcomes.source": "Assessor decisions from the county's open data, for the home classes above, owners and attorneys together. {past_results} A reduction means the Assessor's value after the appeal was lower than before it. The average counts only those, as a share of the value before the appeal, and needs at least 10 of them (a dash means fewer). A year with fewer than 10 decided appeals shows no figures. Each office starts from a different value, so this table and the Board's don't compare the two offices.",

		// How to file at the Board, in five steps. “Submit an Appeal” and
		// “Property Over-Assessed” are the portal's own words.
		"township.file.heading":  "How to file at the Board of Review on your own",
		"township.file.own_name": "You can file for a home in your own name. Filing for anyone else takes an attorney (Board Rule 1).",
		"township.file.step1":    "Find your 14-digit PIN. It's on your tax bill, and the search above shows it too.",
		// Step 2, by the township's state.
		"township.file.step2_open":     "While the Board has {name} open, go to the Board's appeals portal and choose “Submit an Appeal”, then the appeal type “Property Over-Assessed”. You can file with an account or as a guest; guests get the decision by mail only.",
		"township.file.step2_closed":   "When the Board opens {name} again, go to the Board's appeals portal and choose “Submit an Appeal”, then the appeal type “Property Over-Assessed”. You can file with an account or as a guest; guests get the decision by mail only.",
		"township.file.step2_upcoming": "Once the Board opens {name} on {date}, go to the Board's appeals portal and choose “Submit an Appeal”, then the appeal type “Property Over-Assessed”. You can file with an account or as a guest; guests get the decision by mail only.",
		"township.file.step2":          "Once the Board opens {name}, go to the Board's appeals portal and choose “Submit an Appeal”, then the appeal type “Property Over-Assessed”. You can file with an account or as a guest; guests get the decision by mail only.",
		"township.file.step3_dated":    "After you submit, upload your evidence by the evidence deadline, {date}. The Board doesn't accept late evidence. Its Rule 14 asks for a brief (your written case) that includes a color photo of the front of the home taken within the last 12 months. Listing comparable homes is optional: the Board's analysts pull their own.",
		// Closed, with its evidence deadline still ahead: for appeals filed in time.
		"township.file.step3_closed": "If you filed before it closed, upload your evidence by the evidence deadline, {date}. If you file when it opens again, the deadline is the one the Board posts with those dates. The Board doesn't accept late evidence. Its Rule 14 asks for a brief (your written case) that includes a color photo of the front of the home taken within the last 12 months. Listing comparable homes is optional: the Board's analysts pull their own.",
		"township.file.step3":        "After you submit, upload your evidence by the evidence deadline the Board posts with the township's dates. The Board doesn't accept late evidence. Its Rule 14 asks for a brief (your written case) that includes a color photo of the front of the home taken within the last 12 months. Listing comparable homes is optional: the Board's analysts pull their own.",
		// {weeks}: "8–16".
		"township.file.step4": "You can ask for a hearing when you file. Hearings for people filing on their own are by phone, and you aren't penalized for skipping one. The Board says decisions come {weeks} weeks after the township closes.",
		// {days}: 3 (Board Rule 26). {ptab_days}: 30.
		"township.file.step5":      "If you disagree, you can ask the Board for a re-review within {days} days of the date printed on the decision letter. Board Rule 26 doesn't say whether those are calendar or business days. Ask in writing (online, by fax or in person) with your complaint number and PIN, and name one of the grounds the rule lists. New arguments aren't allowed. Or you can appeal to the state Property Tax Appeal Board within {ptab_days} days of the Board's written decision.",
		"township.file.link_forms": "The form, and what to send with it",
		"township.file.link_brief": "The brief, with a template",
		"township.file.link_how":   "How it works",
		"township.file.link_notes": "Our filing notes, with sources",
	})
}
