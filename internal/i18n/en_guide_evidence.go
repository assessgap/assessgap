package i18n

// The evidence guide's body (/guides/evidence). Names in " " are the Board's
// own (a page title, its words quoted): keep them in English. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The doubled spaces before some links are as the English page
// has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(En, Catalog{
		// Section headings.
		"guide.evidence.photo.title":         "The photo the rules require in your brief",
		"guide.evidence.similar_homes.title": "Similar homes for a uniformity appeal",
		"guide.evidence.by_ground.title":     "What the Board lists for each ground",
		"guide.evidence.deadline.title":      "When evidence is due",

		"guide.evidence.photo.p1":  "Board Rule 14(A) says every party submits a brief as part of its evidence. The brief has to include a color photo of the front of your home:",
		"guide.evidence.photo.li1": "Taken within the last 12 months.",
		"guide.evidence.photo.li2": "Showing the home's condition as of the lien date.",
		"guide.evidence.photo.li3": "Marked with the date it was taken (the Board's FAQ says on the back of a print).",
		"guide.evidence.photo.p2":  `The photo can go in the body of the brief or be attached as an exhibit. The FAQ calls photos of comparable homes "strongly encouraged". For the rest of the brief, see <link>the written statement guide</link>.`,

		"guide.evidence.similar_homes.p1": "When you file online, listing comparable homes is optional. The Board's analysts pull their own either way. If you bring them, the Board's uniformity page suggests 3 to 5 and lays out how to pick them.",
		// Numbered steps for picking similar homes. "2-03" is a class code.
		"guide.evidence.similar_homes.step1": "Use homes in your neighborhood with the same class code as yours (a 2-03 compares with 2-03s). The page prefers your own block, or a block or two away.",
		"guide.evidence.similar_homes.step2": "Look for homes like yours in size, type of construction, age, materials and general condition.",
		"guide.evidence.similar_homes.step3": "For each home, divide the building assessment by the building square feet. That's its building assessment per square foot, the number the Board compares.",
		"guide.evidence.similar_homes.step4": "Under each home's photo, write its address, PIN and assessed value, with the land and building amounts and the total. Do the same for your own home.",
		// CookViewer is the county's map's name.
		"guide.evidence.similar_homes.p2": "The Board's FAQ points to CookViewer, the county's map, for finding comparable homes  <ext>on cookcountypropertyinfo.com</ext> . The Board's staff can also help you find them.",
		// <link>: the check on this page; <link2>: How it works.
		"guide.evidence.similar_homes.p3": "Our <link>check</link> runs the same per-square-foot comparison. When enough similar homes are assessed lower than yours, it offers a free PDF that sets your home beside its most similar homes, whether assessed lower or higher. <link2>How it works</link2>.",

		// "How to Present a Case" is the title of the Board's page.
		"guide.evidence.by_ground.p1": `The Board's "How to Present a Case" page names five usual grounds for people filing on their own. Which one fits, if any, is your call.`,
		// A fold's summary; it opens a table of the grounds.
		"guide.evidence.by_ground.fold": "Evidence by ground, from the Board's page",
		// The table's column heads.
		"guide.evidence.by_ground.th_ground": "Ground",
		"guide.evidence.by_ground.th_lists":  "What the Board lists",
		// The table's rows: a ground of appeal, then the evidence the Board lists for it.
		"guide.evidence.by_ground.uniformity":       "Lack of uniformity",
		"guide.evidence.by_ground.uniformity_lists": "Similar homes in your neighborhood and class, compared by building assessment per square foot",
		"guide.evidence.by_ground.purchase":         "Recent purchase",
		"guide.evidence.by_ground.purchase_lists":   "Your closing documents, for an arm's-length purchase in the past 3 years",
		"guide.evidence.by_ground.sales":            "Recent sales of similar homes",
		"guide.evidence.by_ground.sales_lists":      "Sales of similar homes within the last 3 years",
		"guide.evidence.by_ground.factual":          "Factual error",
		"guide.evidence.by_ground.factual_lists":    "A plat of survey, a certified architect's letter or an architect's drawing (for example, for the square footage of living area)",
		"guide.evidence.by_ground.special":          "Special circumstances",
		"guide.evidence.by_ground.special_lists":    "Fire, flood, demolition or something else unforeseeable that made the home uninhabitable",
		"guide.evidence.by_ground.rule18":           "Whatever the ground, Board Rule 18 says a purchase within 3 years of the lien date has to be disclosed, with the sales documents.",

		"guide.evidence.deadline.p1": "When you file online, you upload evidence after you submit the appeal, in the Board's  <ext>appeals portal</ext> .",
		// <link>: appeal dates on this site; <ext>: the Board's own dates page.
		"guide.evidence.deadline.p2": "It's due by your township's evidence deadline, about 10 days after the township closes. The Board doesn't accept late evidence, and asking for a hearing doesn't extend the deadline. Find yours on <link>appeal dates by township</link> or  <ext>the Board&#39;s dates page</ext> .",
		// A fold's summary.
		"guide.evidence.deadline.fold":    "Before you upload",
		"guide.evidence.deadline.before1": "The Board's 2026 presentation for attorneys asks filers to remove personal details from documents: Social Security or tax ID numbers, and all but the last 4 digits of account numbers.",
		"guide.evidence.deadline.before2": "It also says everything taxpayers submit is subject to public records (FOIA) requests.",
		"guide.evidence.deadline.next":    "For what happens next, see <link>after you file</link>.",
	})
}
