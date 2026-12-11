package i18n

// The home page.
func init() {
	add(En, Catalog{
		// The page's tab title and search-result description.
		"home.title": "Free Cook County property tax appeal check",
		"home.desc":  "Is your Cook County assessment higher than your neighbors'? Compare your home's assessed value with similar homes nearby. Free, from public county data.",
		// The small line above the headline.
		"home.eyebrow": "Free, no sign-up",
		// The headline. <gap> is drawn in the gap color with a measuring
		// bracket under it: wrap the word that says "higher".
		"home.h1":   "Is your home assessed <gap>higher</gap> per square foot than similar homes nearby?",
		"home.lead": "We compare your building's assessed value per square foot with similar homes in your neighborhood, using the county's own data. Land isn't part of it: the Assessor values land at one rate for the whole neighborhood.",

		// The sample chart beside the headline (made-up dots, no real home).
		"home.sample.caption": "Building assessment per sq ft",
		"home.sample.label":   "Sample neighborhood",
		"home.sample.alt":     "Illustration: one home's building is assessed above the median of similar homes; the distance between them is the gap.",
		"home.sample.median":  "Median",
		"home.sample.yours":   "Your home",

		// Three figures, each a big number over a line and a source. The
		// section's name is for screen readers. {years} is "2021–2024".
		"home.facts.label":         "Board of Review facts",
		"home.stat.rate":           "of homeowners who appealed on their own at the Board of Review, {years}, got a reduction in assessed value, of any size",
		"home.stat.rate_source":    "Board of Review decisions on homes other than condos, from Cook County's open data",
		"home.stat.appeals":        "homeowner appeals in our data, filed without a lawyer",
		"home.stat.appeals_source": "Board of Review, {years}",
		// The big number for a count in thousands: {n} is 82 for 82,000.
		"home.stat.thousands":  "{n}k",
		"home.stat.free":       "Free",
		"home.stat.free_label": "to file at the Board of Review. No lawyer needed.",
		// The caveat after the past-appeal rate.
		"home.past_results": "Past results for people who chose to appeal, not a prediction for any one home.",

		"home.township.h2":   "Find your township",
		"home.township.body": "When each of the county's 38 townships opens for Board of Review appeals, once the Board posts the dates.",

		// The three steps. A screen reader says "Step 01:" before each
		// title ({n} is "01").
		"home.step":        "Step {n}:",
		"home.step1.title": "Find your home",
		"home.step1.body":  "Search by address or PIN. We pull up its assessment and details from the Assessor's public data.",
		"home.step2.title": "See how you compare",
		"home.step2.body":  "We find similar homes in your neighborhood, close in size, age and style, and compare what each building is assessed per square foot.",
		"home.step3.title": "File it yourself",
		"home.step3.body":  "If similar homes are assessed lower, you can appeal to the Board of Review on your own, for free. Our evidence report lists the closest ones, lower and higher.",
		"home.faq_link":    "Common questions",

		// The question at the end ("label" names the section for screen
		// readers). Cook Viewer is the county's map site: keep the name.
		"home.question.label": "A common question",
		"home.question.h3":    "Why not use Cook Viewer, or let the Board pick comparables?",
		"home.question.body":  "Cook Viewer and the Assessor's site show one home at a time. You don't need a list of other homes to appeal. The Board's analysts pull their own for every appeal, but you don't see them before you decide to file. We find the similar homes and show you how yours compares first.",
	})
}
