package i18n

// The after-you-file guide's body (/guides/after-you-file). <ext> wraps an
// official link (it opens in a new tab); <link> wraps a link on this site.
// The doubled spaces around some links are as the English page has them.
func init() {
	add(En, Catalog{
		// Section headings.
		"guide.after_you_file.timeline.title": "From filing to your tax bill",
		"guide.after_you_file.hearing.title":  "The hearing is optional",
		"guide.after_you_file.status.title":   "Checking your appeal's status",
		"guide.after_you_file.paying.title":   "Paying your bill while you wait",
		"guide.after_you_file.disagree.title": "If you disagree with the decision",

		// Numbered steps, filing to the tax bill.
		"guide.after_you_file.timeline.step1": "Your township's filing window closes. Find the date on <link>appeal dates by township</link>.",
		"guide.after_you_file.timeline.step2": "The evidence deadline comes about 10 days later. Upload in the Board's  <ext>appeals portal</ext> . The Board doesn't accept late evidence. See <link>the evidence guide</link>.",
		"guide.after_you_file.timeline.step3": "A hearing by phone, only if you asked for one when you filed.",
		// {weeks}: a range of weeks ("8–16").
		"guide.after_you_file.timeline.step4": "The decision. The Board says it comes {weeks} weeks after the township's filing deadline. It's emailed and mailed if you filed with an account, and mailed only if you filed as a guest.",
		"guide.after_you_file.timeline.step5": "Your bill. The Board says decisions show on the following year's tax bill.",
		// A fold's summary.
		"guide.after_you_file.timeline.fold":    "Recent decision dates",
		"guide.after_you_file.timeline.recent1": "In the 2026 session, Group 1 closed September 1, 2026 and its decision date was October 26, 2026, about 8 weeks later. Group 2 closed September 29, 2026 and its decision date was December 2, 2026. The other groups had no decision dates in the Board's list revised December 2, 2026.",
		"guide.after_you_file.timeline.recent2": "In the 2025 session, decisions ran from February 3 to June 1, 2026.",
		"guide.after_you_file.timeline.recent3": "The Board lists each township's dates in its  <ext>re-review and decision dates PDF</ext> .",

		"guide.after_you_file.hearing.p1":  "You choose whether to have a hearing when you file.",
		"guide.after_you_file.hearing.li1": "You aren't penalized for skipping it. The Board's analysts use the same review whether or not you ask for a hearing.",
		"guide.after_you_file.hearing.li2": "Hearings for people filing on their own are by phone. The Board mails a notice with the date and time, and the Clerk's office contacts you with phone instructions.",
		"guide.after_you_file.hearing.li3": "A hearing doesn't extend the evidence deadline.",
		// {email}: the Board's hearings contact.
		"guide.after_you_file.hearing.p2": "Hearing questions go to {email}, the contact on the Board's hearings page.",

		"guide.after_you_file.status.p1": "Use the Board's  <ext>decision search</ext> . You can search by complaint number, PIN, appellant, attorney or address. It shows this year's status and 5 years of past decisions.",
		"guide.after_you_file.status.p2": "Your complaint number is your proof that the appeal was filed, so keep it.",

		// The question and answer quote the Board's FAQ.
		"guide.after_you_file.paying.p1":  `The Board's FAQ answers "Should I wait to pay my taxes until I receive a decision from the Board of Review?" with "No."`,
		"guide.after_you_file.paying.li1": "The first installment is, by law, 55% of the previous year's total bill.",
		"guide.after_you_file.paying.li2": "The Board's FAQ says the second installment bill isn't issued until after your decision from the Board has been received.",

		// "Administrative No Change" is the Board's name for a decision.
		"guide.after_you_file.disagree.p1": `Two routes are covered here, each with a short deadline: re-review at the Board and the state Property Tax Appeal Board. Board Rule 27 says an "Administrative No Change" decision preserves your right to appeal to the Cook County Circuit Court or PTAB.`,
		// Small headings.
		"guide.after_you_file.disagree.rereview_head": "Re-review at the Board",
		"guide.after_you_file.disagree.ptab_head":     "The state Property Tax Appeal Board (PTAB)",
		// The quoted words are Board Rule 26's.
		"guide.after_you_file.disagree.grounds": `The rule lists ten grounds, among them a math or calculation error, other Board decisions on similar properties, and an "intervening sale, demolition, destruction or change of use of the property". The Board posts each township's re-review closing date in its  <ext>re-review and decision dates PDF</ext> . In 2026 the posted windows closed 2 days after the decision date (October 26 to 28, and December 2 to 4).`,
		// {days}: PTAB's deadline in days (30).
		"guide.after_you_file.disagree.ptab":      "File within {days} days of the Board's written decision, or of the written notice of the Board's final township multipliers. PTAB rejects late appeals. File by mail (the postmark counts) or through PTAB's eFiling portal. PTAB doesn't accept appeals by fax or email.",
		"guide.after_you_file.disagree.ptab_site": "PTAB's own instructions are at  <ext>ptab.illinois.gov</ext> .",
		// A fold's summary.
		"guide.after_you_file.disagree.fold":  "More on PTAB and other routes",
		"guide.after_you_file.disagree.more1": "For Cook County, if you count your 30 days from the date the Board sent its decision to the Assessor, PTAB asks for a copy showing that transmittal date. The Board's decision dates PDF lists each township's transmittal date.",
		"guide.after_you_file.disagree.more2": `PTAB takes evidence that wasn't shown to the Board. If you check "Equity" on PTAB's form, it asks for assessment data on at least three properties in its grid, filled in completely.`,
		"guide.after_you_file.disagree.more3": "The Board's FAQ also names the Cook County Circuit Court as a route after the Board. We haven't confirmed its steps or deadlines, so they aren't covered here.",

		// Board Rule 26's re-review as a homeowner acts on it: the same words
		// as bor.ReReview, which the guided check and the evidence report use.
		// Shown in three guides. Plain text (no tags). {days}: the rule's
		// number of days (3).
		"guide.after_you_file.rereview": "If you disagree, you can ask the Board for a re-review within {days} days of the date printed on the decision letter. " +
			"Board Rule 26 doesn't say whether those are calendar or business days. " +
			"Ask in writing (online, by fax or in person) with your complaint number and PIN, and name one of the grounds the rule lists. " +
			"New arguments aren't allowed.",
	})
}
