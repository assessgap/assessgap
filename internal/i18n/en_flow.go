package i18n

// The guided check (/check/{pin} and its steps): the result, the chart, the
// quick checks, the evidence, filing at the Board of Review, after filing,
// and the step bar. {township} is a township's name alone ("Hyde Park");
// "Township" is part of the message. Dates come formatted, with the year.
// The Board of Review portal's own choices and field names ("Submit an
// Appeal", "Property Over-Assessed", "Owner") stay as the portal shows them.
func init() {
	add(En, Catalog{
		// The step bar and the screens' names (also each page's title).
		"flow.screen.stand":           "Where you stand",
		"flow.screen.checks":          "Quick checks",
		"flow.screen.packet":          "Your evidence",
		"flow.screen.packet_other":    "What you can do",
		"flow.screen.file":            "File it",
		"flow.screen.after":           "After you file",
		"flow.optional":               "If you decide to appeal",
		"flow.progress":               "Step {step} of {total}",
		"flow.progress_label":         "Progress",
		"flow.step_of":                "Step {step} of {total}:",
		"flow.back":                   "Back",
		"flow.another":                "Check another home",
		"flow.name_pin":               "PIN {pin}",
		"flow.details.back":           "Back to your steps",
		"flow.details.title":          "All the details",
		"flow.details.link":           "See all the details",
		"flow.stand.back":             "Check another home",
		"flow.stand.next":             "Next: a few quick checks",
		"flow.stand.next_unsupported": "See what you can still do",
		"flow.stand.condo_detail":     "We can still show whether this home's tax bills have the homeowner exemption.",
		// After engine.unsupported.exempt, for a property the county lists as
		// tax-exempt. A fact about this site's steps, not about exemptions.
		"flow.stand.exempt_detail": "Our steps are for appealing a taxable home's assessment, so there are none for this property.",

		// Step 1's headline. <gap>…</gap> is drawn in the gap color. {pct}: "45%".
		"flow.headline.too_few": "We found too few similar homes nearby to compare.",
		"flow.headline.in_line": "Your home is assessed about the same per square foot as similar homes nearby.",
		"flow.headline.higher":  "Your home is assessed <gap>{pct} higher</gap> per square foot than similar homes nearby.",
		"flow.headline.lower":   "Your home is assessed {pct} lower per square foot than similar homes nearby.",
		// Under the headline: {below} of {n} similar homes.
		"flow.badge.lower#one":   "{below} of {n} similar homes are assessed lower per sq ft",
		"flow.badge.lower#other": "{below} of {n} similar homes are assessed lower per sq ft",
		// The same when none is: {n} is always several homes.
		"flow.badge.lower_none": "None of the {n} similar homes is assessed lower per sq ft",
		// The past-appeal rate. {group} is one of flow.rate.group.*; {pct}: "37%".
		"flow.rate":              "Of homeowners who appealed on their own in 2025 with a home {group}, as yours is, about {pct} got a reduction.",
		"flow.rate.group.top":    "near the top of similar homes",
		"flow.rate.group.above":  "above the middle of similar homes",
		"flow.rate.group.middle": "in the middle of similar homes",
		"flow.rate.group.below":  "below the middle of similar homes",
		"flow.rate.group.bottom": "near the bottom of similar homes",

		// The chart. {rate}: "$12.34/sq ft" (report.per_sq_ft_short).
		"flow.chart.caption":        "Building assessment per sq ft",
		"flow.chart.legend.home":    "Your home",
		"flow.chart.legend.similar": "Similar homes nearby",
		"flow.chart.legend.gap":     "The gap",
		"flow.chart.your_home":      "Your home {rate}",
		"flow.chart.median":         "Median {rate}",
		// The gap's label above the chart: {sign} is + or −, {rate} a dollar amount.
		"flow.chart.gap": "{sign}{pct} · {rate} per sq ft",
		// A dot's tooltip.
		"flow.chart.dot_address": "{address}, PIN {pin}: {rate}",
		"flow.chart.dot_pin":     "PIN {pin}: {rate}",
		// The chart for screen readers: {home} and {median} are the labels above.
		"flow.chart.aria":     "{home}; {median}",
		"flow.chart.aria_gap": "{home}; {median}; the gap: {gap}",

		// The township's Board of Review window on step 1 and the filing screens.
		"flow.window.open":              "{township} Township is open for Board of Review appeals until {date} ({days_left}).",
		"flow.window.upcoming":          "{township} Township opens for Board of Review appeals on {open} and closes on {close}.",
		"flow.window.closed":            "{township} Township's {year} Board of Review window closed on {date}.",
		"flow.window.not_posted":        "The Board of Review hasn't posted {township} Township's dates yet.",
		"flow.status.label":             "Your township's appeal dates",
		"flow.status.email_opens":       "Get an email when it opens",
		"flow.status.email_opens_again": "Get an email when it opens again",

		// Quick checks.
		"flow.checks.title": "A few quick checks",
		"flow.checks.lead":  "A wrong detail or a missing exemption can raise a tax bill.",
		// {sqft}: a number; {year}: a year or flow.checks.year_unknown; {rooms}:
		// the bedrooms and bathrooms, as a list.
		"flow.checks.record":           "We have your home as {sqft} sq ft, built in {year}, with {rooms}.",
		"flow.checks.year_unknown":     "an unknown year",
		"flow.checks.bedrooms#one":     "1 bedroom",
		"flow.checks.bedrooms#other":   "{n} bedrooms",
		"flow.checks.no_full_bath":     "no full bathroom",
		"flow.checks.full_baths#one":   "1 full bathroom",
		"flow.checks.full_baths#other": "{n} full bathrooms",
		"flow.checks.half_baths#one":   "1 half bathroom",
		"flow.checks.half_baths#other": "{n} half bathrooms",
		// {record} is flow.checks.record.
		"flow.checks.record_q": "{record} Does that look right?",
		"flow.checks.yes":      "Yes",
		"flow.checks.no":       "No",
		"flow.checks.which":    "Which ones look wrong? You can skip this.",
		// The checkboxes for which details look wrong.
		"flow.checks.detail.sqft":  "Size",
		"flow.checks.detail.year":  "Year built",
		"flow.checks.detail.beds":  "Bedrooms",
		"flow.checks.detail.baths": "Bathrooms",
		// Each detail's value on record, in parentheses after its checkbox.
		"flow.checks.value.sqft":         "{sqft} sq ft",
		"flow.checks.value.year_unknown": "unknown",
		"flow.checks.value.baths_full":   "{full} full",
		"flow.checks.value.baths":        "{full} full, {half} half",
		// A detail that stands out; {detail} is one of flow.checks.flagged.*.
		"flow.checks.flagged":              "The {detail} on record stands out from similar homes, so it's worth a second look.",
		"flow.checks.flagged.size":         "size",
		"flow.checks.flagged.beds":         "number of bedrooms",
		"flow.checks.flagged.baths":        "number of bathrooms",
		"flow.checks.flagged_no_full_bath": "The record shows no full bathroom, which stands out from similar homes, so it's worth a second look.",
		// {years}: tax years, as a list ("2023 and 2024").
		"flow.checks.exempt_lead#one":   "Your {years} tax bill shows no homeowner exemption.",
		"flow.checks.exempt_lead#other": "Your {years} tax bills show no homeowner exemption.",
		"flow.checks.exempt_q.one":      "Did you live here as your main home on January 1 of that year?",
		"flow.checks.exempt_q.two":      "Did you live here as your main home on January 1 of either year?",
		"flow.checks.exempt_q.many":     "Did you live here as your main home on January 1 of any of those years?",
		"flow.checks.exempt_ok":         "Every tax bill we have for {first}–{last} shows the homeowner exemption.",
		"flow.checks.others":            "Senior, disability and veterans exemptions aren't checked here. <link>The Assessor lists them</link>.",
		"flow.checks.continue":          "Continue",

		// What the answers call for. {what}: flow.fix.record.details or the
		// details named (flow.fix.detail.*), as a list.
		"flow.fix.record.title":     "Ask the Assessor to fix the {what} on record",
		"flow.fix.record.details":   "details",
		"flow.fix.record.text_many": "You told us the {what} on record don't match your home.",
		"flow.fix.record.text_one":  "You told us the {what} on record doesn't match your home.",
		"flow.fix.detail.sqft":      "size",
		"flow.fix.detail.year":      "year built",
		"flow.fix.detail.beds":      "bedrooms",
		"flow.fix.detail.baths":     "bathrooms",
		// The correction routes, as the Assessor's and the Board's pages word
		// them (bor.CorrectionRoutes; a test keeps them equal).
		"flow.route.assessor.text": "The Assessor's online filings include \"Correct Property Characteristics\" for homeowners. You can file it any time of year, and it isn't an appeal.",
		"flow.route.assessor.link": "The Assessor's online filings",
		"flow.route.board.text":    "While your township is open, the Board accepts appeals for \"an incorrect description of property like the square footage of living area.\" For evidence it suggests a plat of survey, a certified architect's letter or an architect's drawing.",
		"flow.fix.exempt.title":    "Ask for the missing exemption",
		"flow.fix.exempt.text_one": "The Assessor's Certificate of Error covers a missing homeowner exemption on your {year} tax bill. Applications can be denied.",
		// {years}: tax years, as a list.
		"flow.fix.exempt.text_many": "The Assessor's Certificate of Error covers a missing homeowner exemption on the bill for each year you lived here as your main home on January 1. Your {years} tax bills show none. Applications can be denied.",
		"flow.fix.exempt.link":      "The Assessor's Certificate of Error page",

		// Your evidence / What you can do.
		"flow.packet.size_note":             "Step 1 compared your home using the size on record, {sqft} sq ft. The comparison is per square foot, so a smaller size would put your home higher and a larger one lower, and the similar homes could change too.",
		"flow.packet.intro":                 "The Board requires a photo and a short statement. Your evidence report is ready to add to them.",
		"flow.packet.intro_purchase":        "The Board requires a photo and a short statement, and its Rule 18 requires the sales documents. Your evidence report is ready to add to them.",
		"flow.packet.upload_open":           "You can file now and upload them later, by {date}.",
		"flow.packet.upload_upcoming":       "You can file once the township opens on {open} and upload them by {evidence}.",
		"flow.packet.upload_later":          "You can file first and upload them later.",
		"flow.packet.photo.title":           "A photo of the front of your home",
		"flow.packet.photo.text":            "In color, taken in the last 12 months, with the date it was taken written under it. It goes in your statement.",
		"flow.packet.statement.title":       "A short written statement",
		"flow.packet.statement.text":        "The Board calls this a brief and requires one, with the photo in it. It has no form for it and sets no length.",
		"flow.packet.statement.link":        "What goes in it, with a template",
		"flow.packet.purchase.title":        "The sales documents",
		"flow.packet.purchase.text":         `County records show a sale of this home on {date}. Under the Board's Rule 18, a taxpayer "shall disclose the purchase price of the property" and "the date of purchase if it occurred within three years of the lien date", and "file with the Board of Review all appropriate and relevant sales documents". The lien date is {lien}.`,
		"flow.packet.purchase.link":         "The Board's rules",
		"flow.packet.next":                  "Next: how to file",
		"flow.packet.also":                  "Separate from your appeal",
		"flow.packet.nothing":               "Nothing to fix from these checks.",
		"flow.packet.decide":                "If you decide to appeal",
		"flow.packet.file_link":             "How to file",
		"flow.packet.file_link_email":       "How to file, and email updates",
		"flow.packet.file_text":             "You don't need a list of other homes to appeal. The Board's analysts pull their own for every appeal.",
		"flow.packet.file_text_unsupported": "You can appeal to the Board of Review for a home in your own name. You don't need a list of other homes: the Board's analysts pull their own for every appeal.",

		// The evidence report. {closest}: flow.closest; {lower}: flow.closest_lower.*.
		"flow.report.title":       "Your evidence report",
		"flow.report.text":        "A PDF setting your home beside its {closest} ({lower}), with the Board's filing steps.",
		"flow.report.answers":     "It includes what you told us.",
		"flow.report.link":        "Download the PDF",
		"flow.closest#one":        "most similar home",
		"flow.closest#other":      "{n} most similar homes",
		"flow.closest_lower.none": "none of them assessed lower per sq ft than yours",
		"flow.closest_lower.all":  "all {n} assessed lower per sq ft than yours",
		"flow.closest_lower.some": "{n} of {total} assessed lower per sq ft than yours",

		// File it.
		"flow.file.title":              "File at the Board of Review",
		"flow.file.portal":             "The Board's portal",
		"flow.file.portal_open":        "Open the Board's portal",
		"flow.file.portal_preregister": "Pre-register on the Board's portal",
		"flow.file.next":               "What happens after you file",
		"flow.file.window_unknown":     "Check your township's dates on the Board of Review's website.",
		"flow.file.lead_open":          "On the Board's portal",
		"flow.file.lead_opens":         "When it opens, on the Board's portal",
		"flow.file.lead_opens_again":   "When it opens again, on the Board's portal",
		// {evidence} is flow.file.evidence_by or flow.file.evidence_deadline.
		"flow.file.evidence_by":       "by {date}",
		"flow.file.evidence_deadline": "by your township's evidence deadline",
		"flow.file.due_open":          "Evidence is due {evidence}. You can file now and upload the statement and photo later.",
		"flow.file.due":               "Evidence is due {evidence}.",
		"flow.file.due_closed":        "If you filed before it closed, evidence is due {evidence}.",
		"flow.file.wait_closed":       "The Board opens each township once a session, and doesn't set the dates in advance.",
		"flow.file.wait_not_posted":   "The Board opens each township for at least 30 days once the Assessor has assessed every property in it. You file the appeal then. Pre-registering is optional: you can do it on the Board's portal now with the township, your name, the address and the PIN.",
		// {assessor} is window.assessor.open.
		"flow.file.assessor":      "{assessor} It takes appeals on its own site. The steps here are the Board's.",
		"flow.file.assessor_link": "The Assessor's online appeals",
		"flow.file.copy":          "Copy",
		// What flow.js says after a click (its English words are its own
		// defaults; these reach it on a translated page).
		"flow.file.copied":          "Copied",
		"flow.file.downloaded":      "Downloaded",
		"flow.file.download_again":  "Download again",
		"flow.file.show_pins#one":   "Show the {n} PINs",
		"flow.file.show_pins#other": "Show the {n} PINs",
		"flow.file.comparables":     "The Board's analysts pull their own for every appeal.",
		// Followed by the PINs to copy.
		"flow.file.comparables_report": "The Board's analysts pull their own either way. If you enter some, these are the homes in your evidence report ({lower}):",
		// The Board's portal, step by step. Each step is the words, then the
		// value to choose or type in bold (the portal's own English), then a note.
		"flow.file.step.choose":            "Choose",
		"flow.file.step.choose_value":      "Submit an Appeal",
		"flow.file.step.choose_after":      "Then sign in, make an account, or continue as a guest. Guests get the decision by mail only.",
		"flow.file.step.type":              "Type of appeal:",
		"flow.file.step.type_value":        "Property Over-Assessed",
		"flow.file.step.type_after":        "The Board's name for an appeal of an assessment.",
		"flow.file.step.pin":               "PIN:",
		"flow.file.step.attorney":          "Are you a Board of Review attorney?",
		"flow.file.step.attorney_value":    "No",
		"flow.file.step.appellant":         "Appellant type:",
		"flow.file.step.appellant_value":   "Owner",
		"flow.file.step.appellant_after":   "It also asks the year you bought the home, and whether you want a hearing. A hearing is optional and by phone, and the Board says skipping it isn't held against you.",
		"flow.file.step.comparables":       "Comparable properties:",
		"flow.file.step.comparables_value": "Optional",
		"flow.file.step.submit":            "Review it, add your initials, tick the confirmation box and submit.",
		"flow.file.step.submit_after":      "Write down your complaint number.",
		// The upload step: _full for a home off the full path (which hasn't
		// seen the evidence screen), _short for one on it; _report adds the
		// evidence report.
		"flow.file.upload_full":         "Upload your evidence {evidence}: a short written statement (the Board calls it a brief) with a color photo of the front of your home from the last 12 months. The Board doesn't accept late evidence.",
		"flow.file.upload_full_report":  "Upload your evidence {evidence}: a short written statement (the Board calls it a brief) with a color photo of the front of your home from the last 12 months, and the evidence report if you want to use it. The Board doesn't accept late evidence.",
		"flow.file.upload_short":        "Upload your statement with the photo {evidence}. The Board doesn't accept late evidence.",
		"flow.file.upload_short_report": "Upload your statement with the photo {evidence}, and the evidence report if you want to use it. The Board doesn't accept late evidence.",
		"flow.file.step.upload_link":    "What goes in the statement, with a template",
		"flow.file.step.upload_posts":   "The Board posts each township's evidence deadline with its filing dates.",
		"flow.file.step.upload_email":   "Our email with your township's dates includes it.",
		"flow.file.step.dates_link":     "The Board's dates by township",
		// For a condo (bor.CondoPhoto; a test keeps them equal).
		"flow.bor.condo_photo": "For a condo, the Board's rules don't say whether that's the front of the building or of the unit. The Board's staff help with any part of an appeal: (312) 603-5542.",

		// After you file. {weeks}: "8–16".
		"flow.after.upload.title":   "Upload your evidence",
		"flow.after.upload.text":    "Upload your statement and photo by {date} if you haven't yet. The Board doesn't accept late evidence.",
		"flow.after.exempt.title":   "The missing exemption",
		"flow.after.exempt.text":    "Separately from the appeal, the missing homeowner exemption is a Certificate of Error with the Assessor.",
		"flow.after.decides":        "The Board decides {weeks} weeks after your township closes.",
		"flow.after.decides_on":     "The Board decides {weeks} weeks after {township} Township closes on {date}.",
		"flow.after.decision.title": "The decision",
		"flow.after.decision.mail":  "It mails the decision, and emails it too if you filed with an account.",
		"flow.after.decision.link":  "Check the status",
		"flow.after.bill.title":     "Your tax bill",
		"flow.after.rereview.title": "Re-review or the state board",
		"flow.after.rereview.ptab":  "Or you can appeal to the state Property Tax Appeal Board within {days} days of the Board's written decision.",
		"flow.after.rereview.link":  "The Board's posted re-review dates by township (PDF)",
		// bor.TaxBill and bor.ReReview ({days}: bor.ReReviewDays); a test keeps them equal.
		"flow.bor.tax_bill": "If the Board lowers your assessment, the change shows up on the following year's tax bill.",
		"flow.bor.rereview": "If you disagree, you can ask the Board for a re-review within {days} days of the date printed on the decision letter. Board Rule 26 doesn't say whether those are calendar or business days. Ask in writing (online, by fax or in person) with your complaint number and PIN, and name one of the grounds the rule lists. New arguments aren't allowed.",
	})
}
