package i18n

// The Chicago 2027 reassessment guide's body
// (/guides/chicago-2027-reassessment). Township names are data and stay in
// English. Words in “ ” quote the Assessor or the Board. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The doubled spaces after some links are as the English page has
// them.
func init() {
	add(En, Catalog{
		// Section headings.
		"guide.chicago_2027.townships.title": "The 8 City townships",
		"guide.chicago_2027.order.title":     "The order: the Assessor, then the Board of Review",
		"guide.chicago_2027.dates.title":     "2027 appeal windows: not posted yet",
		"guide.chicago_2027.covers.title":    "What our check covers today",
		"guide.chicago_2027.numbers.title":   "By the numbers, calculated from county data",

		"guide.chicago_2027.townships.p1": "The Assessor's <ext>property tax system page</ext>  lists the City of Chicago's reassessment years as 2024 and 2027, and these townships:",
		// {township}: a township's name, linked. The Assessor's shorter name
		// for it follows in “ ”.
		"guide.chicago_2027.townships.north": "{township} (the Assessor's “North”)",
		"guide.chicago_2027.townships.south": "{township} (“South”)",
		"guide.chicago_2027.townships.west":  "{township} (“West”)",
		"guide.chicago_2027.townships.p2":    "The Assessor reassesses each part of the county once every three years. The north suburbs and the south and west suburbs take the other two years.",

		// Numbered steps.
		"guide.chicago_2027.order.step1": "The Assessor opens each township in turn. In a reassessment year, the Assessor's calendar says owners “will receive a Reassessment Notice in the mail” when their township opens, and its appeals page says the last date to file “is printed on your notice.” It adds: “Typically, you have 30 days to file an appeal after receiving your reassessment notice.” The Assessor says filing is free and you don't need to hire anyone.",
		"guide.chicago_2027.order.step2": "After the Assessor has assessed each property in a township, the Board of Review opens it for its own appeals, for at least 30 days. The Board's FAQ says it “is not bound by the final determination of the Assessor” and that you're “at no disadvantage if the Assessor has granted or denied a request to reduce the assessment.”",
		// <link>: the on-your-own guide; <link2>: the Board vs Assessor guide.
		"guide.chicago_2027.order.step3": "The Board's decision sets the final county value for the year. The steps for filing there are in <link>appealing on your own</link>, and how the two offices differ is in <link2>Board of Review vs Assessor</link2>.",

		"guide.chicago_2027.dates.p1": "Neither office has posted a 2027 appeal window for any township: no Assessor reassessment notice dates, and no Board of Review 2027 session. The Assessor's <ext>calendar</ext>  shows 2026 only (checked December 8, 2026). We don't predict dates from past years. Each City township's page shows its dates once they're posted, and takes an email address to tell you when the Board opens it.",

		"guide.chicago_2027.covers.p1": "Our check compares a house or townhome's assessment per square foot with similar homes nearby (classes 202–210, 234, 278 and 295). It doesn't cover condos or 2–6 flats. For any home, the guided check shows whether its tax bills have the homeowner exemption.",

		// {year}: the City's last reassessment year (2024).
		"guide.chicago_2027.numbers.p1": "We counted these from the county's open data, not from an Assessor or Board statement. Homes are the houses and townhomes our check covers. Assessor appeals are those filed on those homes in {year}, the City's last reassessment year, by owners and attorneys together.",
		// The table's column heads.
		"guide.chicago_2027.numbers.th_township": "Township",
		"guide.chicago_2027.numbers.th_homes":    "Homes we check",
		// {year}: the City's last reassessment year (2024).
		"guide.chicago_2027.numbers.th_appeals": "Assessor appeals, {year}",
		// The table's total row's label, when all 8 City townships are in it.
		"guide.chicago_2027.numbers.total_all": "All 8",
		// The total row's label when only {n} of the 8 are in the data.
		"guide.chicago_2027.numbers.total_these#one":   "These {n}",
		"guide.chicago_2027.numbers.total_these#other": "These {n}",
	})
}
