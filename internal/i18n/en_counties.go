package i18n

// The site-wide words once the search covers more than one county (Lake
// County with -lake-public, docs/dev/county-urls.md). Each "_counties" key
// replaces the key without it, which names Cook County alone.
func init() {
	add(En, Catalog{
		// A search result's county, after its city: the same street address
		// can be in both counties. {city} is a city, {county} one of the two
		// names below.
		"search.in_county":   "{city}, {county}",
		"search.county.cook": "Cook County",
		"search.county.lake": "Lake County",

		"home.title_counties":          "Free Cook County and Lake County property tax appeal check",
		"home.desc_counties":           "Is your Cook or Lake County assessment higher than your neighbors'? Compare your home's assessed value with similar homes nearby. Free, from public county data.",
		"home.township.body_counties":  "When each of Cook County's 38 townships opens for Board of Review appeals, once the Board posts the dates.",
		"search.hint.home_counties":    "Houses in Cook and Lake counties, and townhomes in Cook County. <strong>Condos and 2–6 flats aren't covered yet.</strong> The PIN from your tax bill works too.",
		"search.page.desc_counties":    "Find your home in Cook or Lake County.",
		"search.miss.short_counties":   "Type at least 3 characters: the start of your address, or the PIN from your tax bill.",
		"search.miss.address_counties": "No Cook or Lake County address starts with “{q}”. Check the street's spelling, or type just the house number and the start of the street name, like “1234 W Ma”.",
		// What was typed doesn't start with a digit.
		"search.miss.no_number_counties": "No Cook or Lake County address starts with “{q}”. Start with the house number, like “1234 W Main”.",
		"search.near_counties":           "No Cook or Lake County address starts with “{q}”. Is it one of these?",
		// {n} is how many digits were typed: not 10 or 14.
		"search.miss.digits_counties#one":   "No Cook or Lake County address starts with “{q}”, and it isn't a PIN: a PIN has 14 digits in Cook County and 10 in Lake County, and this has {n}.",
		"search.miss.digits_counties#other": "No Cook or Lake County address starts with “{q}”, and it isn't a PIN: a PIN has 14 digits in Cook County and 10 in Lake County, and this has {n}.",
		// 10 digits that are no Lake home.
		"search.short_pin.not_cook_counties": "No Lake County home has that PIN, and a Cook County PIN has 14 digits. Check it against your tax bill.",

		// "AssessGap LLC" is the company's legal name: keep it.
		"frame.footer.disclaimer_counties": "AssessGap is a free, independent tool from AssessGap LLC. We're not affiliated with the Cook County Assessor, Lake County, either county's Board of Review or any government office. We're not a law firm, we don't give legal advice, and nothing here is an appraisal.",
		"frame.share.title_counties":       "AssessGap: free Cook County and Lake County property tax appeal check",
		"frame.share.desc_counties":        "Free, open-source check that compares a Cook County or Lake County home's assessed value with similar homes nearby, using public county data.",
	})
}
