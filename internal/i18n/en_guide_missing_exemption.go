package i18n

// The missing-exemption guide's body (/guides/missing-exemption). Text in
// " " quotes the Assessor's or the Board's pages: translate the sentence
// around it, and keep the office and form names ("Certificate of Error",
// "Taxable Property Certificate of Error") in English. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The extra spaces around some links are as the English page has
// them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(En, Catalog{
		// Section headings.
		"guide.missing_exemption.which_office.title": "The Assessor handles it, not the Board",
		"guide.missing_exemption.years.title":        "Tax years the Assessor lists",
		"guide.missing_exemption.steps.title":        "How to ask for a Certificate of Error",
		"guide.missing_exemption.paying.title":       "If you've also filed a Board appeal",

		"guide.missing_exemption.which_office.p1": `A missing exemption on a bill that's already been issued goes to the Cook County Assessor, through a Certificate of Error. The Assessor's page puts it this way: "Illinois law provides the Certificate of Error procedure to allow the Cook County Assessor to apply changes to a property tax bill that has already been issued."`,
		"guide.missing_exemption.which_office.p2": `A Board of Review appeal is a different filing. It's about the current year's assessment, and the Board's FAQ says it can't take a prior year: "The Board's jurisdiction is limited by law to the current year."`,
		"guide.missing_exemption.which_office.p3": `The Board's FAQ also names exemptions among the things that set your bill: "many factors other than your level of assessment including exemptions, local tax levies &amp; tax rates, determine the amount of your tax bill."`,

		"guide.missing_exemption.years.p1": "For missing exemptions, the Assessor's Certificates of Error page lists tax years 2025, 2024, 2023 and 2022 (as of November 30, 2026). The page can change, so check the years there.",
		// <link>: the check on this page, by its heading "Check my home".
		"guide.missing_exemption.years.p2": "Our check at <link>Check my home</link> shows whether the tax bills we have for a home show a homeowner exemption.",

		// Numbered steps.
		"guide.missing_exemption.steps.step1": "Find your 14-digit PIN. It's on your tax bill.",
		"guide.missing_exemption.steps.step2": "Open the Assessor's  <ext>Certificates of Error page</ext>   and find the missing-exemption type and the tax years it lists.",
		"guide.missing_exemption.steps.step3": `File it the way that page describes. The page says plainly that "Certificate of Error applications can be denied."`,

		"guide.missing_exemption.paying.p1": `The Board's FAQ answers "Should I wait to pay my taxes until I receive a decision from the Board of Review?" with "No." You can look up a Board decision in the  <ext>Board&#39;s decision search</ext> .`,
		// <link>: the Board vs Assessor guide; <link2>: appeal dates by township.
		"guide.missing_exemption.paying.p2": "For how the two offices split the work, see <link>the Board of Review and the Assessor</link>. For this year's appeal dates, see <link2>appeal dates by township</link2>.",

		// A fold's summary.
		"guide.missing_exemption.other.fold": "The other kind: a Certificate of Error on the assessment",
		"guide.missing_exemption.other.p1":   `The Assessor's page says: "There are two types of Certificates of Error. One is for missing exemptions for past tax years. The other is to correct a property's assessed valuation after a tax bill has been issued."`,
		"guide.missing_exemption.other.p2":   `For the valuation kind: "If the property's assessment has been previously reviewed by the Board of Review, the Board of Review must approve the Certificate of Error as well." The page doesn't list which tax years it covers.`,
		"guide.missing_exemption.other.p3":   `Its forms include the "Taxable Property Certificate of Error", and it says "You can file online if you are submitting a Certificate of Error with an appeal filing for the current year."`,
		"guide.missing_exemption.other.p4":   "A Board appeal of the current year's assessment is filed while your township is open. See <link>appealing on your own</link>.",
	})
}
