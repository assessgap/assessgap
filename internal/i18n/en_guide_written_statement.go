package i18n

// The written statement guide's body (/guides/written-statement). The
// fill-in template's words in [brackets] are blanks the reader replaces:
// translate them, keeping the brackets. Text in " " quotes the Board's rules
// or FAQ. <ext> wraps an official link (it opens in a new tab); <link> wraps
// a link on this site. The doubled spaces after some links are as the
// English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(En, Catalog{
		// Section headings.
		"guide.written_statement.template.title": "A fill-in template of the facts",
		"guide.written_statement.asks.title":     "What the Board asks for",
		"guide.written_statement.hand_in.title":  "How to hand it in",

		"guide.written_statement.template.p1": "This lays out the facts in the order Rule 14(A) lists them. Replace everything in [brackets].",
		// The fill-in template, one line each, in the order Rule 14(A) lists
		// the facts. h_* are its small headings.
		"guide.written_statement.template.statement":       "Statement for the Board of Review, [tax year] session",
		"guide.written_statement.template.pin":             "PIN: [14-digit PIN]",
		"guide.written_statement.template.property":        "Property: [street address], [township] Township",
		"guide.written_statement.template.complaint":       "Complaint number: [your complaint number, once you have it]",
		"guide.written_statement.template.h_property":      "The property",
		"guide.written_statement.template.characteristics": "[Class], [building square feet] sq ft, built [year], [bedrooms] bedrooms, [bathrooms] bathrooms, as recorded by the Assessor.",
		"guide.written_statement.template.h_history":       "Assessment history",
		"guide.written_statement.template.history":         "[tax year]: [land], [building], [total] assessed value",
		"guide.written_statement.template.history_earlier": "[earlier tax year]: [land], [building], [total] assessed value",
		"guide.written_statement.template.h_reasons":       "Reasons",
		"guide.written_statement.template.reasons":         "[Your reasons, in your own words]",
		"guide.written_statement.template.h_similar":       "Similar homes (optional)",
		"guide.written_statement.template.similar":         "[For each similar home: address, PIN, and land, building and total assessed value]",
		"guide.written_statement.template.similar_record":  "[For each similar home: its property record printed from the Assessor's site, attached]",
		"guide.written_statement.template.report":          "[If you attach the evidence report:] These are listed in the attached evidence report from [date].",
		"guide.written_statement.template.h_photo":         "Photo",
		"guide.written_statement.template.photo":           "Exhibit A: color photo of the front of the property, taken [date].",
		"guide.written_statement.template.signed":          "Signed: [your name], [date]",
		// A small heading over the list of sources.
		"guide.written_statement.template.sources":     "Where the facts come from",
		"guide.written_statement.template.sources_pin": "Your PIN: your tax bill or the <ext>Assessor&#39;s address search</ext>",
		// <link>: the check on this page, by its heading "Check my home".
		"guide.written_statement.template.sources_similar": "Similar homes: the Board's <ext>uniformity page</ext>  asks for each home's address, PIN and assessed value, with land, building and total, and the same for yours. Listing similar homes is optional; the Board's analysts pull their own. Our free evidence report (<link>Check my home</link>) lists the homes most like yours, whether assessed lower or higher, with these numbers.",
		"guide.written_statement.template.more":            "More on what to attach: <link>evidence for your appeal</link>.",

		"guide.written_statement.asks.p1":  "Board Rule 14(A) says every party submits a brief as part of their evidence. That's the written statement.",
		"guide.written_statement.asks.p2":  "The rule highly recommends that a taxpayer's brief include:",
		"guide.written_statement.asks.li1": "a summary of the property's characteristics or description",
		"guide.written_statement.asks.li2": "the assessment history, including the current tax year",
		"guide.written_statement.asks.li3": "the reasons for the relief you ask for, and the valuation evidence you rely on",
		// {condo_photo}: the sentence guide.written_statement.condo_photo.
		"guide.written_statement.asks.photo":       "One part is required: a color photo of the front of the home, taken within the last 12 months, showing its condition as of the lien date. It can go in the body of the brief or be attached as an exhibit. The Board's FAQ asks that the photo's date be clearly marked. {condo_photo}",
		"guide.written_statement.asks.signed":      `The FAQ also encourages people who add evidence to submit "a signed statement setting forth the reasons why they believe their property is over-assessed."`,
		"guide.written_statement.asks.not_covered": "The rule's list mentions legal arguments, case law and statutes too. We don't cover those, and we don't write the statement for you.",
		// A fold's summary; it opens the rule's text.
		"guide.written_statement.asks.fold":       "What the rule says",
		"guide.written_statement.asks.rule_intro": "Rule 14(A), from the Board's official rules:",
		// The Board's Rule 14(A), quoted word for word.
		"guide.written_statement.asks.rule_a": `"All parties shall submit a brief as part of their evidence. In the brief, it is highly recommended that the Taxpayer provide a Summary of the Characteristics/Description of the Subject; Assessment History including the current Tax Year; the Rationale of the Requested Relief and the Valuation Evidence relied upon for said request including any and all legal arguments and the caselaw and/or statutes relied upon. The brief shall include a color photo of the front of the subject property taken within the previous twelve months that accurately shows the condition of the property as of the lien date."`,
		// The rule's note, quoted word for word.
		"guide.written_statement.asks.rule_note": `"Note: The color photo can either be included in the body of the brief or attached as an Exhibit."`,
		"guide.written_statement.asks.rule_b":    "Rule 14(B), the Historical Summary Form, is for income-producing properties other than class 2 homes. That exception covers the form only, not the brief.",
		// <ext>: the Board's rules, by their official title.
		"guide.written_statement.asks.full_text": "Read the full text: <ext>Board of Review official rules</ext>",
		// A condo owner's question about the rule's photo: the same words as
		// bor.CondoPhoto, which the guided check uses. Plain text (no tags).
		"guide.written_statement.condo_photo": "For a condo, the Board's rules don't say whether that's the front of the building or of the unit. The Board's staff help with any part of an appeal: (312) 603-5542.",

		// Numbered steps. {appeal_type}: the portal's appeal type, in English
		// ("Property Over-Assessed").
		"guide.written_statement.hand_in.step1": "While your township is open, file your complaint on the <ext>Board&#39;s appeals portal</ext>  and choose “{appeal_type}”. Your complaint number is proof you filed. Your township's dates are on our <link>appeal dates by township</link> page.",
		"guide.written_statement.hand_in.step2": "After you submit, upload the statement with the rest of your evidence. The Board's 2026 attorney presentation says to redact Social Security numbers and account numbers (last 4 digits only), and that every submission is subject to FOIA requests.",
		"guide.written_statement.hand_in.step3": "Upload by the evidence deadline, about 10 days after your township closes. The Board's <ext>dates and deadlines page</ext>  lists it. The Board doesn't accept late evidence, and a hearing doesn't extend the deadline.",
		"guide.written_statement.hand_in.next":  "What happens next: <link>after you file</link>.",
	})
}
