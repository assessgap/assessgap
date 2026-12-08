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
		Name: "Ask the Assessor to correct it",
		Text: "The Assessor's online filings include \"Correct Property Characteristics\" for homeowners. " +
			"You can file it any time of year, and it isn't an appeal.",
		URL:      "https://www.cookcountyassessoril.gov/online-appeals",
		LinkText: "The Assessor's online filings",
	},
	{
		Name: "Appeal to the Board of Review",
		Text: "While your township is open, the Board accepts appeals for \"an incorrect description of property like the " +
			"square footage of living area.\" For evidence it suggests a plat of survey, a certified architect's letter or an architect's drawing.",
		URL:      "https://www.cookcountyboardofreview.com/how-present-case",
		LinkText: "The Board of Review's grounds for an appeal",
	},
	{
		Name: "Fix a bill that's already out",
		Text: "A Certificate of Error from the Assessor can correct an assessment after the tax bill is issued. If the Board of " +
			"Review already reviewed that year, the Board has to approve it too. Applications can be denied.",
		URL:      "https://www.cookcountyassessoril.gov/certificates-error",
		LinkText: "The Assessor's Certificate of Error page",
	},
}
