package i18n

// The guides (/guides and /guides/<slug>): the index, the frame around each
// guide, and each guide's title, description, short line, answer, questions
// and the names of its official sources, keyed by the guide's slug ("-"
// written "_"). The guide bodies have their own file. Official names
// (Board of Review, Complaint Form, Certificate of Error, PTAB, a source
// page's own title) stay in English with a translation in parentheses.
func init() {
	add(En, Catalog{
		// The index page's tab title and meta description.
		"guides.index.title": "Cook County property tax appeal guides",
		"guides.index.desc":  "Appealing a Cook County assessment yourself: the forms, the written statement, the steps, evidence, exemptions and what happens after you file.",
		"guides.index.h1":    "Guides to appealing your property tax",
		"guides.index.lead":  "How a Cook County homeowner appeals an assessment without a lawyer, from the Board of Review's and the Assessor's published rules.",
		// <link> leads to the township list.
		"guides.index.township_dates": "When your township opens: <link>appeal dates by township</link>.",

		// Breadcrumbs.
		"guides.crumb.guides": "Guides",

		// On each guide.
		"guides.check_my_home": "Check my home",
		// The section with the latest year's Board results.
		"guides.results.title": "How self-filed Board of Review appeals turned out",
		// {outcome}: a sentence with the latest year's rate; {past_results}: the
		// site's caveat after a past-appeal rate; <link> leads to /data.
		"guides.results.line":       "{outcome} {past_results} <link>Results by year, class, township and neighborhood</link>.",
		"guides.questions.title":    "Common questions",
		"guides.nav.label":          "Guides",
		"guides.nav.all":            "All guides",
		"guides.nav.township_dates": "Appeal dates by township",
		// The folded list of a guide's sources. {date}: when the facts were checked.
		"guides.sources.title": "Sources",
		"guides.sources.lead":  "From the official pages below, checked {date}. Rules and dates change each year, so check the Board's page before you file.",
		// Links to our notes on GitHub (in English).
		"guides.sources.notes": "Our filing notes, with every source",
		// The box at the end of each guide, around the address search.
		"guides.check.title": "Check my home",
		"guides.check.lead":  "See how your building's assessment compares with similar homes nearby, free. You file with the Board yourself.",

		// The site's description for search engines (structured data on the
		// home and About pages).
		"guides.ld.site_desc": "A free check of how a Cook County home's assessment compares with similar homes, with the Board of Review's appeal dates and steps.",

		// The Chicago guide's table total: all 8 City townships, or fewer when
		// the data lacks some ({n}).
		"guides.city.total_all":   "All 8",
		"guides.city.total_these": "These {n}",

		// /guides/appeal-on-your-own
		"guides.appeal_on_your_own.title":     "How to appeal your Cook County property tax without a lawyer",
		"guides.appeal_on_your_own.h1":        "How to appeal your Cook County assessment on your own",
		"guides.appeal_on_your_own.desc":      "How to appeal a Cook County assessment at the Board of Review yourself: free, online or on paper while your township is open. PIN, brief, photo, deadlines.",
		"guides.appeal_on_your_own.crumb":     "Appeal on your own",
		"guides.appeal_on_your_own.short":     "The Board of Review filing step by step, without a lawyer: dates, PIN, portal, evidence, decision.",
		"guides.appeal_on_your_own.answer":    "You can appeal a home titled in your own name at the Cook County Board of Review yourself, and filing is free. You file online or on paper while your township is open. The steps are your PIN, the online form, then a brief with a photo of your home uploaded by the evidence deadline. A reduction lowers your assessment, not the tax rates, and shows on the following year's bill.",
		"guides.appeal_on_your_own.source.1":  "Board of Review: How to File an Appeal Online (PDF)",
		"guides.appeal_on_your_own.source.2":  "Board of Review: Official Rules (Rules 1, 5, 8, 9, 10, 13, 14, 16, 26)",
		"guides.appeal_on_your_own.source.3":  "Board of Review: Frequently Asked Questions",
		"guides.appeal_on_your_own.source.4":  "Board of Review: How to Present a Case",
		"guides.appeal_on_your_own.source.5":  "Board of Review: How to Present a Case Based on Lack of Uniformity",
		"guides.appeal_on_your_own.source.6":  "Board of Review: Dates and Deadlines",
		"guides.appeal_on_your_own.source.7":  "Board of Review: Residential Hearings",
		"guides.appeal_on_your_own.source.8":  "Board of Review: Decision Search",
		"guides.appeal_on_your_own.source.9":  "Assessor: File an Appeal Online (Correct Property Characteristics)",
		"guides.appeal_on_your_own.source.10": "Property Tax Appeal Board: Getting Started",

		// /guides/appeal-forms
		"guides.appeal_forms.title":     "Cook County property tax appeal form: the Complaint Form",
		"guides.appeal_forms.h1":        "The Cook County Board of Review appeal form",
		"guides.appeal_forms.desc":      "The Board of Review's appeal form is the Complaint Form. File it online as a guest or with an account, or mail or deliver it. No fax. One per property.",
		"guides.appeal_forms.crumb":     "Appeal forms",
		"guides.appeal_forms.short":     "The Board of Review's Complaint Form, online or on paper, and what to send with it.",
		"guides.appeal_forms.answer":    "The Board of Review's appeal form is the Complaint Form. You can mail or deliver an original paper form (no fax), or file online on the Board's portal with an account or as a guest. File one complaint per property, and filing is free.",
		"guides.appeal_forms.source.1":  "Cook County Board of Review: Forms",
		"guides.appeal_forms.source.2":  "Board of Review: 2026 Complaint Form (PDF)",
		"guides.appeal_forms.source.3":  "Board of Review: How to File an Appeal Online (PDF)",
		"guides.appeal_forms.source.4":  "Board of Review: Official Rules",
		"guides.appeal_forms.source.5":  "Board of Review: Residential Appeals",
		"guides.appeal_forms.source.6":  "Board of Review: How to Present a Case",
		"guides.appeal_forms.source.7":  "Board of Review: Frequently Asked Questions",
		"guides.appeal_forms.source.8":  "Board of Review: Residential Hearings",
		"guides.appeal_forms.source.9":  "Board of Review: 2026 township open/close dates (PDF)",
		"guides.appeal_forms.source.10": "Illinois Property Tax Appeal Board: Getting started",
		"guides.appeal_forms.source.11": "Illinois Property Tax Appeal Board: Filing",

		// /guides/written-statement
		"guides.written_statement.title":    "Cook County property tax appeal letter and template",
		"guides.written_statement.h1":       "Your appeal letter: the statement the Board of Review calls a brief",
		"guides.written_statement.desc":     "The Board of Review calls the written statement a brief. Rule 14(A) requires one, with a color photo of the front. What it asks for, and a fill-in template.",
		"guides.written_statement.crumb":    "Written statement",
		"guides.written_statement.short":    "What Rule 14(A) asks a brief to include, a fill-in template of the facts, and how to upload it.",
		"guides.written_statement.answer":   "What people call an appeal letter, the Board of Review calls a brief. Its Rule 14(A) requires one from every party, with a color photo of the front of the home taken within the last 12 months. The Board's forms page has no sample for it; below is a fill-in template of the facts. You upload it with your evidence by the evidence deadline.",
		"guides.written_statement.source.1": "Board of Review official rules (Rule 14)",
		"guides.written_statement.source.2": "Board of Review forms",
		"guides.written_statement.source.3": "Board of Review frequently asked questions",
		"guides.written_statement.source.4": "How to Present a Case Based on Lack of Uniformity",
		"guides.written_statement.source.5": "How to Present a Case",
		"guides.written_statement.source.6": "How to File an Appeal Online (Board of Review PDF)",
		"guides.written_statement.source.7": "2026 township open and close dates (Board of Review PDF)",
		"guides.written_statement.source.8": "2026 Attorney Presentation (Board of Review PDF)",

		// /guides/evidence
		"guides.evidence.title":    "Evidence for a Cook County property tax appeal",
		"guides.evidence.h1":       "What evidence to send the Board of Review",
		"guides.evidence.desc":     "The Board of Review requires a brief and a color photo of your home's front from the last 12 months. Similar homes are optional. Due by the evidence deadline.",
		"guides.evidence.crumb":    "Evidence and photos",
		"guides.evidence.short":    "The required photo, similar homes, evidence for each ground and when it's due.",
		"guides.evidence.answer":   "Board Rule 14(A) requires a brief as part of your evidence, with a color photo of the front of your home taken within the last 12 months. Comparable homes are optional when you file online. The Board's analysts pull their own, and its uniformity page suggests 3 to 5 from your neighborhood and class if you bring them. Everything is due by your township's evidence deadline.",
		"guides.evidence.source.1": "Board of Review Official Rules (Rules 14, 18)",
		"guides.evidence.source.2": "How to Present a Case",
		"guides.evidence.source.3": "How to Present a Case Based on Lack of Uniformity",
		"guides.evidence.source.4": "Board of Review FAQ",
		"guides.evidence.source.5": "How to File an Appeal Online (PDF)",
		"guides.evidence.source.6": "2026 township open/close dates (PDF)",
		"guides.evidence.source.7": "2026 Attorney Presentation (PDF)",

		// /guides/board-of-review-vs-assessor. faq.<n>.more, after an answer,
		// links to the section with the details (guideDef.faqSee). faq.4.a:
		// {days} is Board Rule 26's re-review days (3), {ptab_days} PTAB's (30).
		"guides.board_of_review_vs_assessor.title":      "Board of Review vs Assessor appeals in Cook County",
		"guides.board_of_review_vs_assessor.h1":         "Board of Review or Assessor appeal: how they differ, and filing at both",
		"guides.board_of_review_vs_assessor.desc":       "The Cook County Assessor and Board of Review take separate appeals each tax year. The Board isn't bound by the Assessor; it sets the final county value.",
		"guides.board_of_review_vs_assessor.crumb":      "Board of Review vs Assessor",
		"guides.board_of_review_vs_assessor.short":      "Two offices, two appeals: the order, filing at both, and what comes after the Board.",
		"guides.board_of_review_vs_assessor.answer":     "The Assessor and the Board of Review are separate offices, and each takes its own appeal in the same tax year. The Assessor assesses your township first, then the Board opens it for appeals. The Board's FAQ lists no Assessor appeal as a step first. The Board's decision sets the final county value for that year.",
		"guides.board_of_review_vs_assessor.faq.1.q":    "Do I have to appeal to the Assessor before the Board of Review?",
		"guides.board_of_review_vs_assessor.faq.1.a":    "The Board's FAQ lists no such step, and says you're at no disadvantage whether the Assessor granted or denied a request to reduce the assessment.",
		"guides.board_of_review_vs_assessor.faq.1.more": "More under <link>filing at both offices</link>.",
		"guides.board_of_review_vs_assessor.faq.2.q":    "Can I appeal at the Board after the Assessor gave me a reduction?",
		"guides.board_of_review_vs_assessor.faq.2.a":    "Yes. The Board's FAQ answers this question with \"Yes.\"",
		"guides.board_of_review_vs_assessor.faq.2.more": "More under <link>filing at both offices</link>.",
		"guides.board_of_review_vs_assessor.faq.3.q":    "Can I appeal a prior year at the Board of Review?",
		"guides.board_of_review_vs_assessor.faq.3.a":    "No. The Board's FAQ says its jurisdiction is limited by law to the current year, and a missed exemption on a past bill is a Certificate of Error filed with the Assessor.",
		"guides.board_of_review_vs_assessor.faq.3.more": "More under <link>past years and missed exemptions</link>.",
		"guides.board_of_review_vs_assessor.faq.4.q":    "What comes after the Board of Review's decision?",
		"guides.board_of_review_vs_assessor.faq.4.a":    "If you disagree, you can ask the Board for a re-review within {days} days of the date printed on the decision letter (Board Rule 26 doesn't say whether those are calendar or business days), or appeal to PTAB within {ptab_days} days of the Board's written decision.",
		"guides.board_of_review_vs_assessor.faq.4.more": "More under <link>the order, one tax year</link>.",
		"guides.board_of_review_vs_assessor.source.1":   "Board of Review: Frequently asked questions",
		"guides.board_of_review_vs_assessor.source.2":   "Board of Review: Dates and deadlines",
		"guides.board_of_review_vs_assessor.source.3":   "Board of Review: How to present a case",
		"guides.board_of_review_vs_assessor.source.4":   "Board of Review: How to File an Appeal Online (PDF)",
		"guides.board_of_review_vs_assessor.source.5":   "Board of Review: Official rules",
		"guides.board_of_review_vs_assessor.source.6":   "Assessor: Assessment calendar and deadlines",
		"guides.board_of_review_vs_assessor.source.7":   "Assessor: File an appeal online",
		"guides.board_of_review_vs_assessor.source.8":   "Assessor: Certificates of Error",
		"guides.board_of_review_vs_assessor.source.9":   "Property Tax Appeal Board: Getting started",

		// /guides/chicago-2027-reassessment
		"guides.chicago_2027_reassessment.title":    "Chicago 2027 reassessment: Cook County property tax appeals",
		"guides.chicago_2027_reassessment.h1":       "Chicago is reassessed in 2027: what that means for an appeal",
		"guides.chicago_2027_reassessment.desc":     "The Cook County Assessor reassesses Chicago's 8 townships in 2027. Owners get a notice with the Assessor appeal deadline, then the Board of Review opens.",
		"guides.chicago_2027_reassessment.crumb":    "Chicago in 2027",
		"guides.chicago_2027_reassessment.short":    "The City's 8 townships, the Assessor's notice, then the Board, and what our check covers.",
		"guides.chicago_2027_reassessment.answer":   "The Cook County Assessor reassesses the City of Chicago's 8 townships in 2027, as it does every three years (the last was 2024). When a City township opens, owners get a reassessment notice in the mail with the last day to file an Assessor appeal. After the Assessor, the Board of Review opens the township for its own appeals. Neither office has posted a 2027 appeal window yet (checked December 8, 2026).",
		"guides.chicago_2027_reassessment.faq.1.q":  "Is Chicago reassessed in 2027?",
		"guides.chicago_2027_reassessment.faq.1.a":  "Yes. The Cook County Assessor lists the City of Chicago's reassessment years as 2024 and 2027, and reassesses each part of the county once every three years.",
		"guides.chicago_2027_reassessment.faq.2.q":  "When do 2027 appeals open in Chicago?",
		"guides.chicago_2027_reassessment.faq.2.a":  "Neither the Assessor nor the Board of Review has posted a 2027 appeal window for any township yet (checked December 8, 2026). In a reassessment year the Assessor mails each owner a notice when the township opens, with the last day to file printed on it.",
		"guides.chicago_2027_reassessment.faq.3.q":  "Can I appeal at the Board of Review if I appealed to the Assessor?",
		"guides.chicago_2027_reassessment.faq.3.a":  "Yes. The Board's FAQ says it is not bound by the Assessor's final determination, and that you're at no disadvantage if the Assessor granted or denied a request to reduce the assessment.",
		"guides.chicago_2027_reassessment.source.1": "Assessor: Cook County property tax system (triads and reassessment years)",
		"guides.chicago_2027_reassessment.source.2": "Assessor: Cook County township assessors",
		"guides.chicago_2027_reassessment.source.3": "Assessor: Assessment calendar and deadlines",
		"guides.chicago_2027_reassessment.source.4": "Assessor: Appeals",
		"guides.chicago_2027_reassessment.source.5": "Assessor: Residential appeals",
		"guides.chicago_2027_reassessment.source.6": "Board of Review: Frequently asked questions",

		// /guides/after-you-file
		"guides.after_you_file.title":      "After you file a Cook County Board of Review appeal",
		"guides.after_you_file.h1":         "After you file: hearing, decision and your tax bill",
		"guides.after_you_file.desc":       "Cook County Board of Review decisions come 8 to 16 weeks after your township closes. Checking status, the optional phone hearing, re-review and PTAB deadlines.",
		"guides.after_you_file.crumb":      "After you file",
		"guides.after_you_file.short":      "How long a decision takes, checking status, the hearing, paying your bill and what comes next.",
		"guides.after_you_file.answer":     "The Board of Review says decisions come 8 to 16 weeks after your township's filing deadline. They're emailed and mailed if you filed with an account, and mailed only if you filed as a guest. You can check status in the Board's decision search.",
		"guides.after_you_file.faq.1.q":    "Will a reduction lower my tax bill?",
		"guides.after_you_file.faq.1.a":    "A reduction lowers your assessment, and the Board's FAQ says many other factors, including exemptions, local tax levies and tax rates, also decide the amount of your bill.",
		"guides.after_you_file.faq.1.more": "More under <link>from filing to your tax bill</link>.",
		"guides.after_you_file.faq.2.q":    "I missed my township's window. Can I appeal a past year?",
		"guides.after_you_file.faq.2.a":    "No. The Board's FAQ says its jurisdiction is limited by law to the current year.",
		"guides.after_you_file.faq.3.q":    "Can I appeal at the Board if the Assessor already gave me a reduction?",
		"guides.after_you_file.faq.3.a":    "Yes. The Board's FAQ says it isn't bound by the Assessor's final determination, and you're at no disadvantage whether the Assessor granted or denied a reduction.",
		"guides.after_you_file.faq.4.q":    "Does the Board of Review charge to file?",
		"guides.after_you_file.faq.4.a":    "No. The Board's FAQ says filing is free and its staff will help with any part of your appeal.",
		"guides.after_you_file.source.1":   "How to File an Appeal Online (Board of Review PDF)",
		"guides.after_you_file.source.2":   "Residential hearings (Board of Review)",
		"guides.after_you_file.source.3":   "Frequently asked questions (Board of Review)",
		"guides.after_you_file.source.4":   "Board of Review official rules",
		"guides.after_you_file.source.5":   "How to present a case (Board of Review)",
		"guides.after_you_file.source.6":   "Board of Review decision search",
		"guides.after_you_file.source.7":   "2026 re-review and decision dates (Board of Review PDF)",
		"guides.after_you_file.source.8":   "2025 re-review and decision dates (Board of Review PDF)",
		"guides.after_you_file.source.9":   "2026 township open and close dates (Board of Review PDF)",
		"guides.after_you_file.source.10":  "Getting started (Property Tax Appeal Board)",
		"guides.after_you_file.source.11":  "Filing an appeal (Property Tax Appeal Board)",
		"guides.after_you_file.source.12":  "Property Tax Appeal Board (Board of Review page)",

		// /guides/missing-exemption
		"guides.missing_exemption.title":    "Missed Cook County homeowner exemption: Certificate of Error",
		"guides.missing_exemption.h1":       "A missing exemption on your tax bill",
		"guides.missing_exemption.desc":     "A missed exemption on a past Cook County tax bill goes to the Assessor's Certificate of Error, not a Board of Review appeal. Tax years listed: 2025 to 2022.",
		"guides.missing_exemption.crumb":    "Missing exemption",
		"guides.missing_exemption.short":    "A missed exemption on a past bill goes to the Assessor's Certificate of Error, not the Board.",
		"guides.missing_exemption.answer":   "If an exemption is missing from a tax bill that's already been issued, the Cook County Assessor can change the bill through a Certificate of Error. A Board of Review appeal can't. For missing exemptions, the Assessor's page lists tax years 2025, 2024, 2023 and 2022 (checked November 30, 2026).",
		"guides.missing_exemption.source.1": "Cook County Assessor: Certificates of Error",
		"guides.missing_exemption.source.2": "Cook County Board of Review: Frequently asked questions",
		"guides.missing_exemption.source.3": "Cook County Board of Review: Decision search",
	})
}
