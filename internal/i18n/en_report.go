package i18n

// The details page (/check/{pin}/details): the headline and figures, the
// chart, the record, the tax-bill exemptions, past appeals, the similar
// homes and the footnote. The headline, the badge and the past-appeal rate
// are step 1's too. The engine's own sentences are in en_engine.go.
//
// Figures come formatted: {rate} and {median} are dollars per square foot
// ("$12.34/sq ft" or "$12.34"), {value}, {now} and {less} are assessed values
// in dollars (never market value or tax), {pct} a whole percent.
func init() {
	add(En, Catalog{
		// The browser tab and the search snippet. {name} is the address, or
		// report.pin when there's none.
		"report.title":         "All the details · {name}",
		"report.description":   "How {name}'s assessment compares with similar homes.",
		"report.back":          "Back to your steps",
		"report.crumb.home":    "Home",
		"report.crumb.details": "All the details",
		"report.pin":           "PIN {pin}",
		// Under the address: "Chicago · Jefferson Township · PIN 13-33-… · Tax
		// year 2026". The <nowrap> words stay on one line.
		"report.place":    "{location} · <nowrap>PIN {pin}</nowrap> · Tax year {year}",
		"report.township": "{township} Township",

		// ---- The headline: a fact, never a verdict. The gap is its own piece
		// ("45% higher"), drawn in the gap color; the three pieces read as one
		// sentence.
		"report.headline.too_few":    "We found too few similar homes nearby to compare.",
		"report.headline.in_line":    "Your home is assessed about the same per square foot as similar homes nearby.",
		"report.headline.above_pre":  "Your home is assessed ",
		"report.headline.above_gap":  "{pct} higher",
		"report.headline.above_post": " per square foot than similar homes nearby.",
		"report.headline.below":      "Your home is assessed {pct} lower per square foot than similar homes nearby.",
		// The short fact above the details: {lower} of {n} homes.
		"report.badge#one":         "{lower} of {n} similar home is assessed lower per sq ft",
		"report.badge#other":       "{lower} of {n} similar homes are assessed lower per sq ft",
		"report.badge.too_few":     "Too few similar homes",
		"report.badge_sentence":    "{badge}.",
		"report.result.rate#one":   "Your building: {rate}. The median (the middle) of {n} similar home nearby: {median}.",
		"report.result.rate#other": "Your building: {rate}. The median (the middle) of {n} similar homes nearby: {median}.",
		// The assessed value at the similar homes' median rate. Not a market
		// value and not a tax bill.
		"report.result.reduction": "At their median rate, your home's assessed value would be {value}, not {now}: <strong>{less} less</strong>. Your property tax is figured from assessed value, but this isn't your tax bill.",
		// A rate with its unit: "$12.34/sq ft".
		"report.per_sq_ft_short": "{rate}/sq ft",

		// ---- The one past-appeal rate quoted, then its caveat. {group} is
		// one of report.group.*; {rate} is a whole number before "%".
		"report.group_rate":      "Of homeowners who appealed on their own in 2025 with a home {group}, as yours is, about {rate}% got a reduction.",
		"report.group.top":       "near the top of similar homes",
		"report.group.above":     "above the middle of similar homes",
		"report.group.middle":    "in the middle of similar homes",
		"report.group.below":     "below the middle of similar homes",
		"report.group.bottom":    "near the bottom of similar homes",
		"report.past_results":    "Past results for people who chose to appeal, not a prediction for any one home.",
		"report.appeals.heading": "Past appeals",

		// ---- Back to the guided check.
		"report.next.heading":     "What to do next",
		"report.next.with_report": "Your township's dates and the filing steps, one screen at a time, with the evidence report (a PDF) if you decide to appeal.",
		"report.next.steps":       "Your township's dates and the filing steps, one screen at a time.",
		"report.next.button":      `Go to the steps <span aria-hidden="true">→</span>`,

		// ---- The chart. Labels: "Your home $12.34/sq ft", "Median $10.00/sq
		// ft"; the gap: "+19% · $3.06 per sq ft". A dot's tooltip is the home
		// (address, PIN) and its rate.
		"report.compare.heading": "How your home compares",
		"report.compare.lead":    "Building assessment per square foot, from the county's public data. Land isn't part of it. <link>How it works →</link>",
		"report.chart.subject":   "Your home {rate}",
		"report.chart.median":    "Median {rate}",
		"report.chart.gap":       "{pct} · {rate} per sq ft",
		"report.chart.dot":       "{home}: {rate}",
		// The chart's description for screen readers.
		"report.chart.label":      "{subject}; {median}",
		"report.chart.label_gap":  "{subject}; {median}; the gap: {gap}",
		"report.chart.closest":    "{homes} (listed below)",
		"report.chart.others":     "Other similar homes",
		"report.chart.similar":    "Similar homes",
		"report.chart.gap_legend": "The gap",
		// The evidence report's homes; capitalized where it starts a heading.
		"report.most_similar#one":   "the most similar home",
		"report.most_similar#other": "the {n} most similar homes",

		// ---- The evidence report's homes, under the chart. {lower} says how
		// many are assessed lower ("all 3 assessed lower per sq ft than yours").
		"report.closest.heading":        "{homes}, in your evidence report",
		"report.closest.lead":           "Most similar first ({lower}), and how each differs from your home.",
		"report.closest.no_differences": "none in the features compared",
		"report.per_sq_ft":              "per sq ft",
		"report.miles.under":            "<0.1 mi",
		"report.miles":                  "{mi} mi",

		// ---- Every similar home, in a table that scrolls sideways. {search}
		// is how they were matched (engine.search).
		"report.grid.all_homes#one":   "The {n} similar home, with every detail",
		"report.grid.all_homes#other": "All {n} similar homes, with every detail",
		"report.grid.matched":         "Matched on: {search}. Your home is the first row.",
		"report.grid.shaded#one":      "The shaded row is the home in your evidence report, listed above.",
		"report.grid.shaded#other":    "Shaded rows are the {n} homes in your evidence report, listed above.",
		"report.grid.scroll":          "Scroll sideways for more.",
		"report.grid.your_home":       "Your home",
		// For screen readers, after a home's address.
		"report.grid.in_report": "(in your evidence report)",
		// Column headings. AV is assessed value.
		"report.grid.col.address":      "Address",
		"report.grid.col.per_sf":       "Building per sq ft",
		"report.grid.col.away":         "Away",
		"report.grid.col.sq_ft":        "Sq ft",
		"report.grid.col.built":        "Built",
		"report.grid.col.class":        "Class",
		"report.grid.col.stories":      "Stories",
		"report.grid.col.construction": "Construction",
		"report.grid.col.beds":         "Beds",
		"report.grid.col.baths":        "Baths",
		"report.grid.col.basement":     "Basement",
		"report.grid.col.air":          "Central air",
		"report.grid.col.fireplaces":   "Fireplaces",
		"report.grid.col.garage":       "Garage",
		"report.grid.col.land_sq_ft":   "Land sq ft",
		"report.grid.col.bldg_av":      "Building AV",
		"report.grid.col.land_av":      "Land AV",
		"report.grid.col.total_av":     "Total AV",

		// ---- "What the Assessor has on file".
		"report.onfile.heading":         "What the Assessor has on file",
		"report.onfile.lead":            "The Assessor values your home from these details, so check them against the real thing. Being different from similar homes is normal. Being wrong isn't, and you can ask to have it corrected.",
		"report.onfile.stand_out#one":   "{n} detail stands out from similar homes. Worth a second look.",
		"report.onfile.stand_out#other": "{n} details stand out from similar homes. Worth a second look.",
		// For screen readers: the table's title.
		"report.onfile.caption":       "What the Assessor has on file, next to similar homes",
		"report.onfile.col.detail":    "Detail",
		"report.onfile.col.on_file":   "On file",
		"report.onfile.col.typical":   "Typical for similar homes",
		"report.onfile.col.based_on":  "Based on",
		"report.onfile.verify":        "Please verify",
		"report.onfile.not_on_record": "Not on record",
		// On a phone, under a row: "Typical: 1,850 sq ft · median of 30
		// similar homes".
		"report.onfile.typical":  "Typical: <figure>{typical}</figure> · {compared}",
		"report.correct.heading": "How to correct a record",
		// {date} is when we last checked each office's page.
		"report.correct.lead": "As each office describes it on its own website (checked {date}).",
		// The published ways to correct a record. Office, form and page names
		// ("Correct Property Characteristics", Certificate of Error) are the
		// county's.
		"report.correction.assessor.name": "Ask the Assessor to correct it",
		"report.correction.assessor.text": `The Assessor's online filings include "Correct Property Characteristics" for homeowners. You can file it any time of year, and it isn't an appeal.`,
		"report.correction.assessor.link": "The Assessor's online filings",
		"report.correction.board.name":    "Appeal to the Board of Review",
		"report.correction.board.text":    `While your township is open, the Board accepts appeals for "an incorrect description of property like the square footage of living area." For evidence it suggests a plat of survey, a certified architect's letter or an architect's drawing.`,
		"report.correction.board.link":    "The Board of Review's grounds for an appeal",
		"report.correction.coe.name":      "Fix a bill that's already out",
		"report.correction.coe.text":      "A Certificate of Error from the Assessor can correct an assessment after the tax bill is issued. If the Board of Review already reviewed that year, the Board has to approve it too. Applications can be denied.",
		"report.correction.coe.link":      "The Assessor's Certificate of Error page",

		// ---- "Exemptions on your tax bills". {years} is a span: "2022–2025".
		"report.exemptions.heading": "Exemptions on your tax bills",
		"report.exemptions.lead":    "Whether each tax bill from {years} had a homeowner exemption.",
		"report.exemptions.coe":     "A missed one from these years can still be claimed through the Assessor's Certificate of Error process.",
		// Each year's badge.
		"report.exemptions.on":      "Exemption on the bill",
		"report.exemptions.off":     "No exemption on the bill",
		"report.exemptions.no_bill": "No bill on record",
		"report.exemptions.not_yet": "Not in the data yet",
		// A year without the exemption, when the homeowner said it wasn't
		// their main home on January 1 of that year.
		"report.exemptions.answered":      "No homeowner exemption on the {year} bill.",
		"report.exemptions.not_main":      "You told us this wasn't your main home on January 1, {year}.",
		"report.exemptions.not_main_line": "You told us this wasn't your main home on January 1 of any of the years without it.",
		"report.exemptions.no_bill_why":   "A year with no bill on record can be one before this PIN existed, as after a lot split or a condo conversion, when the bills were under the PIN it came from. Or the property wasn't taxed as a home that year, as a vacant lot before a house was built.",
		"report.exemptions.coe_link":      "The Assessor's Certificate of Error page",
		// {source} is a dataset's name ("PTAXSIM 2025.0.0").
		"report.exemptions.source":       "Source: {source}, the Assessor's tax-bill data, through tax year {year}. Your tax bill is the official record.",
		"report.exemptions.others":       "Senior, disability and veterans exemptions",
		"report.exemptions.other":        "<strong>{name}:</strong> {who}",
		"report.exemptions.requirements": "Each exemption's requirements (Assessor)",

		// ---- Recorded sales: "May 2024: $310,000".
		"report.sales.heading": "Recorded sales of this property",
		"report.sales.lead":    "From county records.",
		"report.sales.row":     "{date}: {price}",

		// ---- The footnote, after engine.disclaimer: which values were used.
		"report.stage.certified": "It uses the Assessor's certified {year} values, which are what the Board of Review reviews.",
		"report.stage.mailed":    "It uses the {year} values the Assessor mailed. This township's certified values aren't out yet, and they can change after Assessor appeals. We update as the county publishes.",
		"report.problem":         "Something here look wrong? <link>Email us</link> with what you see, and we'll check it against the county's data.",
		// The subject line of the email the link above starts.
		"report.problem.subject": "Problem with the report for PIN {pin}",

		// A property the engine can't compare, when its reason doesn't name
		// the type.
		"report.unsupported.heading": "We can't check this property yet",
	})
}
