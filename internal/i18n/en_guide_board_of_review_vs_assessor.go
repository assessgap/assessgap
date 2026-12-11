package i18n

// The Board of Review vs Assessor guide's body
// (/guides/board-of-review-vs-assessor). Names in “ ” are the offices' own
// names for filings and buttons, or their words quoted: keep them in English.
// <ext> wraps an official link (it opens in a new tab); <link> and <link2>
// wrap links on this site. The doubled spaces after some links are as the
// English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(En, Catalog{
		// Section headings.
		"guide.board_of_review_vs_assessor.order.title":           "The order, one tax year",
		"guide.board_of_review_vs_assessor.both.title":            "Filing at both offices",
		"guide.board_of_review_vs_assessor.past_years.title":      "Past years and missed exemptions",
		"guide.board_of_review_vs_assessor.characteristics.title": "If a recorded detail doesn't match your home",

		"guide.board_of_review_vs_assessor.order.p1": "Each township goes through the two offices in turn. You can file at either one or at both.",
		// Numbered steps of one tax year.
		"guide.board_of_review_vs_assessor.order.step1": "The Assessor assesses each property in the township first. Its appeals can only be filed during certain timeframes. The <ext>Assessor&#39;s calendar</ext>  shows when a township is open.",
		"guide.board_of_review_vs_assessor.order.step2": "Then the Board of Review opens the township for appeals. Each township is open at least 30 days, and the dates change every year. They're on the <ext>Board&#39;s dates page</ext>  and on our <link>appeal dates by township</link> page.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.board_of_review_vs_assessor.order.step3": "Online, you file at the Board under the appeal type “{appeal_type}”. Any evidence is due by the deadline posted with the township's dates. The steps are in <link>appealing on your own</link>.",
		// {weeks}: a range of weeks ("8–16").
		"guide.board_of_review_vs_assessor.order.step4": "The Board says its decision comes {weeks} weeks after the township closes. That decision sets the final county value for the tax year.",
		// {rereview}: the paragraph guide.after_you_file.rereview. {days}:
		// PTAB's deadline in days (30).
		"guide.board_of_review_vs_assessor.order.step5": "{rereview} Past the Board, you may choose the Cook County Circuit Court or the state Property Tax Appeal Board (PTAB). A PTAB appeal is due within {days} days of the Board's written decision. More in <link>after you file</link>.",

		// The words in “ ” quote the Board's FAQ.
		"guide.board_of_review_vs_assessor.both.p1": "The Board's FAQ lists no Assessor appeal as a step before the Board. Once the Assessor finishes a township, it says “property owners may appeal the assessment set by the Assessor at the Board.” It also says the Board “is not bound by the final determination of the Assessor” and that you're “at no disadvantage if the Assessor has granted or denied a request to reduce the assessment.” Asked whether you can file at the Board after the Assessor gave you a reduction, it answers “Yes.”",
		"guide.board_of_review_vs_assessor.both.p2": "If your township's Board window has closed, the FAQ says you wait until the next assessment year.",
		// A fold's summary; it opens a table comparing the offices.
		"guide.board_of_review_vs_assessor.both.fold": "The two offices side by side",
		// The table's column heads (the first column is the rows' heads).
		"guide.board_of_review_vs_assessor.both.th_assessor": "Assessor",
		"guide.board_of_review_vs_assessor.both.th_board":    "Board of Review",
		// The table's rows: a row head, then the Assessor, then the Board.
		"guide.board_of_review_vs_assessor.both.role":            "Its role",
		"guide.board_of_review_vs_assessor.both.role_assessor":   "Sets the assessment",
		"guide.board_of_review_vs_assessor.both.role_board":      "Hears appeals of the Assessor's assessment; its decision sets the final county value",
		"guide.board_of_review_vs_assessor.both.when":            "When",
		"guide.board_of_review_vs_assessor.both.when_assessor":   "Set periods per township",
		"guide.board_of_review_vs_assessor.both.when_board":      "Each township's window, after the Assessor finishes it; at least 30 days",
		"guide.board_of_review_vs_assessor.both.where":           "Where",
		"guide.board_of_review_vs_assessor.both.where_assessor":  "Its “File an Appeal Online” page",
		"guide.board_of_review_vs_assessor.both.where_board":     "Online portal, in person at Room 601, 118 N. Clark St., or by mail",
		"guide.board_of_review_vs_assessor.both.fixing":          "Fixing a recorded characteristic",
		"guide.board_of_review_vs_assessor.both.fixing_assessor": "“Correct Property Characteristics”, year-round",
		"guide.board_of_review_vs_assessor.both.fixing_board":    "Appeal on the ground of a factual error, while the township is open",
		"guide.board_of_review_vs_assessor.both.past":            "Past tax years",
		"guide.board_of_review_vs_assessor.both.past_assessor":   "Certificate of Error",
		"guide.board_of_review_vs_assessor.both.past_board":      "No: current year only",
		"guide.board_of_review_vs_assessor.both.hearings":        "Hearings: the Board gives one if you ask when you file, by phone for people filing on their own. It isn't required, and skipping it isn't penalized.",

		"guide.board_of_review_vs_assessor.past_years.p1": "The Board can't hear a past year. Its FAQ: “The Board's jurisdiction is limited by law to the current year.”",
		"guide.board_of_review_vs_assessor.past_years.p2": "A missed exemption on a bill already issued goes to the Assessor as a Certificate of Error. The Assessor's page lists tax years 2022 to 2025 for missing exemptions. See <link>missing exemptions</link>.",
		"guide.board_of_review_vs_assessor.past_years.p3": "A Certificate of Error can also change a valuation after a bill is issued. If the Board already reviewed that assessment, the Board must approve it too. The Assessor says these applications can be denied.",

		"guide.board_of_review_vs_assessor.characteristics.p1":  "Details such as living-area square footage are on file with the Assessor. If one doesn't match your home, there are two published routes.",
		"guide.board_of_review_vs_assessor.characteristics.li1": "The Assessor's “Correct Property Characteristics” filing. The Assessor says it “can be done year-round and is not an appeal filing.” Its <ext>online appeals page</ext>  links to it.",
		"guide.board_of_review_vs_assessor.characteristics.li2": "A Board appeal on the ground of a factual error, filed by the township's closing date. The Board lists a plat of survey, a certified architect's letter or an architect's drawing as support. See <link>evidence</link>.",
		// <link>: the check on this page; <link2>: How it works.
		"guide.board_of_review_vs_assessor.characteristics.p2": "Our <link>check</link> compares your building's assessment per square foot with similar homes. It makes a free evidence report that sets your home beside its most similar homes, whether assessed lower or higher. The comparison method is in <link2>how it works</link2>.",
	})
}
