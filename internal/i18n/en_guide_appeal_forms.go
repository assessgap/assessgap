package i18n

// The appeal-forms guide's body (/guides/appeal-forms). Form names, the
// portal's button and field names and the Board's rule numbers are official
// names: keep them in English. <ext> wraps an official link (it opens in a
// new tab); <link> and <link2> wrap links on this site.
func init() {
	add(En, Catalog{
		// Section headings.
		"guide.appeal_forms.complaint_form.title": "The Board of Review's Complaint Form",
		"guide.appeal_forms.online.title":         "Filing online",
		"guide.appeal_forms.paper.title":          "Filing on paper",
		"guide.appeal_forms.evidence.title":       "What goes with the form",
		"guide.appeal_forms.three_forms.title":    "Assessor, Board of Review and PTAB filings",

		"guide.appeal_forms.complaint_form.p1":  `The Board's form is the Complaint Form. The 2026 version is titled "2026 Real Estate Assessed Valuation Complaint". The Board says appeals must be filed on it, and it's free to file.`,
		"guide.appeal_forms.complaint_form.p2":  "You can mail or deliver the paper form, or file online on the Board's portal instead. The Board says a complaint number is proof that an appeal has been filed.",
		"guide.appeal_forms.complaint_form.li1": "File one complaint for each property (Board Rule 9).",
		"guide.appeal_forms.complaint_form.li2": "You or your attorney signs the complaint, and the signature says the facts are true (Rule 16).",
		"guide.appeal_forms.complaint_form.li3": "You can represent yourself for a home titled in your own name. Anyone else needs an attorney before the Board (Rule 1).",
		// A fold's summary; it opens the list of the Board's forms.
		"guide.appeal_forms.complaint_form.fold":       "Everything on the Board's forms page",
		"guide.appeal_forms.complaint_form.forms_page": "The Board's <ext>forms page</ext>  lists:",
		// The forms the Board's forms page lists, by their official names.
		"guide.appeal_forms.complaint_form.form1":     "Complaint Form",
		"guide.appeal_forms.complaint_form.form2":     "Attorney Authorization Form (2026 and 2027 sessions)",
		"guide.appeal_forms.complaint_form.form3":     "Substitution of Representation Form",
		"guide.appeal_forms.complaint_form.form4":     "General Affidavit",
		"guide.appeal_forms.complaint_form.form5":     "Vacancy / Occupancy Affidavit",
		"guide.appeal_forms.complaint_form.form6":     "Short Form Affidavit",
		"guide.appeal_forms.complaint_form.form7":     "Surviving Spouse Abatement",
		"guide.appeal_forms.complaint_form.form8":     "Board of Review Reason Codes",
		"guide.appeal_forms.complaint_form.no_sample": "There's no sample brief or letter on it. For what to write, see the <link>written statement</link> guide.",

		"guide.appeal_forms.online.p1": "You can file on the Board's <ext>appeals portal</ext> . Your township has to be open. Its dates are on <link>appeal dates by township</link>.",
		// Numbered steps on the Board's portal.
		"guide.appeal_forms.online.step1": "Find your 14-digit PIN. It's on your tax bill.",
		"guide.appeal_forms.online.step2": "On the portal, create an account, log in, or continue as a guest. Guests get the decision by mail only. With an account, it's emailed and mailed.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.appeal_forms.online.step3": `Choose "Submit an Appeal", then the appeal type "{appeal_type}". Enter the PIN. When it asks if you're a Board of Review attorney, the Board says the answer is usually "No".`,
		"guide.appeal_forms.online.step4": "Enter your contact details, appellant type, hearing choice and purchase year. Adding comparable homes is optional.",
		"guide.appeal_forms.online.step5": "Review, initial, check the confirmation box and submit. Then upload your evidence.",
		// A small heading over a checklist.
		"guide.appeal_forms.online.ready":  "What to have ready",
		"guide.appeal_forms.online.ready1": "The 14-digit PIN, plus any other PINs you want to add",
		"guide.appeal_forms.online.ready2": `The year you bought the home ("Older" is a choice)`,
		"guide.appeal_forms.online.ready3": "Your phone number and email",
		"guide.appeal_forms.online.ready4": "Your appellant type: owner, beneficiary, executor and so on",
		"guide.appeal_forms.online.ready5": "Whether you want a hearing. You choose at filing. Hearings for people filing on their own are by phone, and you aren't penalized for skipping one.",

		"guide.appeal_forms.paper.p1": "You can also deliver or mail an original <ext>Complaint Form</ext> . The Board doesn't accept faxed complaints (Rule 5).",
		// A fold's summary.
		"guide.appeal_forms.paper.fold": "Where to get the form and where to send it",
		"guide.appeal_forms.paper.li1":  "Get it: download it, pick one up at any Board of Review office, or call (312) 603-5542 to have one mailed.",
		"guide.appeal_forms.paper.li2":  "In person: Room 601, 118 N. Clark St., Chicago.",
		"guide.appeal_forms.paper.li3":  "By mail: the USPS postmark counts as the filing date (Rule 8).",
		"guide.appeal_forms.paper.li4":  "The Board's outreach seminars also take filings.",
		"guide.appeal_forms.paper.li5":  "No complaint is accepted after your township's filing period closes (Rule 7).",

		"guide.appeal_forms.evidence.p1":  "The form starts the appeal. Your evidence goes in after you submit, by the evidence deadline the Board posts with your township's dates, about 10 days after it closes. The Board doesn't accept late evidence, and a hearing doesn't extend the deadline.",
		"guide.appeal_forms.evidence.li1": "A brief: your written statement. Rule 14(A) requires one, with a color photo of the front of the home taken within the last 12 months. See the <link>written statement</link> guide.",
		"guide.appeal_forms.evidence.li2": "Comparable homes are optional. The Board's analysts pull their own.",
		"guide.appeal_forms.evidence.li3": "If you bought the home within 3 years of the lien date, Rule 18 requires you to disclose it, with the sales documents.",
		// <link>: the check on this page; <link2>: the evidence guide.
		"guide.appeal_forms.evidence.p2": "Our <link>check</link> compares your building's assessment per square foot with similar homes and can make a free evidence report, a PDF that sets your home beside its most similar homes, whether assessed lower or higher. More on gathering evidence: <link2>evidence for your appeal</link2>.",

		"guide.appeal_forms.three_forms.li1": "The Assessor's appeal window comes first. The Assessor has its own filing, open only during its window for your township. See <link>the Board of Review vs the Assessor</link>.",
		"guide.appeal_forms.three_forms.li2": "The Board of Review's Complaint Form comes next, once the Board opens your township. You can file it even if the Assessor already gave you a reduction, and the Board isn't bound by the Assessor's decision.",
		// {days}: PTAB's deadline in days (30).
		"guide.appeal_forms.three_forms.li3": "The Property Tax Appeal Board (PTAB) is a state board. You can appeal there within {days} days of the Board's written decision. See <link>after you file</link>.",
		// A fold's summary; it opens a table of the three filings.
		"guide.appeal_forms.three_forms.fold": "The three side by side",
		// The table's column heads.
		"guide.appeal_forms.three_forms.th_filing": "Filing",
		"guide.appeal_forms.three_forms.th_when":   "When",
		"guide.appeal_forms.three_forms.th_how":    "How",
		// The table's rows: the filing, when, how.
		"guide.appeal_forms.three_forms.assessor":      "Cook County Assessor appeal",
		"guide.appeal_forms.three_forms.assessor_when": "During the Assessor's window for your township",
		"guide.appeal_forms.three_forms.assessor_how":  "The Assessor's own filing",
		"guide.appeal_forms.three_forms.board":         "Board of Review Complaint Form",
		"guide.appeal_forms.three_forms.board_when":    "While the Board has your township open",
		"guide.appeal_forms.three_forms.board_how":     "Online, by mail or in person",
		"guide.appeal_forms.three_forms.ptab":          "PTAB appeal",
		// {days}: PTAB's deadline in days (30).
		"guide.appeal_forms.three_forms.ptab_when": "Within {days} days of the Board's written decision",
		"guide.appeal_forms.three_forms.ptab_how":  "By mail or PTAB's eFiling portal, no fax or email",
		// {weeks}: a range of weeks ("8–16"). <ext>: the Board's decision
		// search; <ext2>: PTAB's filing page.
		"guide.appeal_forms.three_forms.decisions": "The Board says decisions come {weeks} weeks after the township closes. You can look one up on its <ext>decision search</ext> . PTAB's own rules are on its <ext2>filing page</ext2> .",
	})
}
