package bor

// CorrectionRoute is one published way to have a recorded property
// characteristic corrected, worded from the agency's own page. Each surface
// lists them as they are; none says which to use.
type CorrectionRoute struct {
	Name     string // "Correct Property Characteristics (Assessor)"
	Text     string // what the agency's page says, in a sentence or two
	URL      string // the agency's page
	LinkText string
}

// CorrectionsCheckedOn is when each route was checked against its page
// (docs/bor-filing-facts.md, "Correcting a recorded characteristic"). Check
// again when a page changes; the Assessor's filing names carry the year.
const CorrectionsCheckedOn = "2026-11-30"

// CorrectionRoutes are the routes, in the order the year runs: any time with
// the Assessor, while a township is open at the Board of Review, and after a
// bill is issued.
var CorrectionRoutes = []CorrectionRoute{
	{
		Name: "Correct Property Characteristics, with the Assessor",
		Text: "The Assessor's online filing system has a \"Correct Property Characteristics\" filing that lets a residential " +
			"property owner fix the property characteristics on file. The Assessor says it can be filed year-round and is not an appeal.",
		URL:      "https://www.cookcountyassessor.com/online-appeals",
		LinkText: "The Assessor's online filings",
	},
	{
		Name: "A Board of Review appeal for a factual error",
		Text: "While a township is open for appeals, the Board of Review accepts an appeal on the grounds of \"an incorrect " +
			"description of property like the square footage of living area.\" Its page lists supporting evidence such as a plat " +
			"of survey, a certified architect's letter or an architect's drawing.",
		URL:      "https://www.cookcountyboardofreview.com/how-present-case",
		LinkText: "The Board of Review's grounds for an appeal",
	},
	{
		Name: "A Certificate of Error, for a bill already issued",
		Text: "The Assessor's Certificate of Error process can correct a property's assessed valuation after a tax bill has been " +
			"issued. If the Board of Review already reviewed that assessment, the Board must approve it too. The Assessor notes " +
			"that applications can be denied.",
		URL:      "https://www.cookcountyassessoril.gov/certificates-error",
		LinkText: "The Assessor's Certificate of Error page",
	},
}
