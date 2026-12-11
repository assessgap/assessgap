package i18n

// The appealing-on-your-own guide's body (/guides/appeal-on-your-own). The
// portal's button and field names in “ ” are official names: keep them in
// English. <ext> wraps an official link (it opens in a new tab); <link> and
// <link2> wrap links on this site. The doubled spaces around some links are
// as the English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(En, Catalog{
		// Section headings.
		"guide.appeal_on_your_own.steps.title":      "The steps, from your township's dates to the decision",
		"guide.appeal_on_your_own.who.title":        "Who can file without a lawyer",
		"guide.appeal_on_your_own.other_ways.title": "Paper filing and help from the Board",

		// Numbered steps; a step may have more than one paragraph.
		"guide.appeal_on_your_own.steps.step1":     "Find your township's filing window. The Board opens each township for at least 30 days, after the Assessor finishes it. The dates aren't set in advance. Our <link>appeal dates by township</link> list what the Board has posted.",
		"guide.appeal_on_your_own.steps.step1_pre": "Not open yet? Pre-register on the <ext>Board&#39;s appeals portal</ext>  or call (312) 603-5542 with your township, name, address and PIN. Once a township closes, you wait for the next assessment year.",
		"guide.appeal_on_your_own.steps.step2":     "Find your 14-digit PIN. It's on your tax bill, or look up your address on the <ext>Assessor&#39;s address search</ext>.",
		// “Correct Property Characteristics” is the Assessor's name for the filing.
		"guide.appeal_on_your_own.steps.step3": "Check what the Assessor has on file for your home, such as the living area. <link>The evidence guide</link> shows where to look. To change a recorded characteristic, the Assessor has a year-round <ext>Correct Property Characteristics</ext>  filing, which isn't an appeal.",
		"guide.appeal_on_your_own.steps.step4": "While your township is open, file on the <ext>Board&#39;s portal</ext>. The Board's how-to lists these screens:",
		// The portal's screens, as the Board's how-to lists them.
		"guide.appeal_on_your_own.steps.screen1": "Click “Submit an Appeal”, then create an account, log in or continue as a guest.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.appeal_on_your_own.steps.screen2":    "Choose “{appeal_type}” as the type of appeal and enter your PIN.",
		"guide.appeal_on_your_own.steps.screen3":    "Answer whether you're a Board of Review attorney (the how-to says this is usually No).",
		"guide.appeal_on_your_own.steps.screen4":    "Enter any added PINs, your phone, email and appellant type (owner, beneficiary, executor and others).",
		"guide.appeal_on_your_own.steps.screen5":    "Say whether you want a formal hearing, and give the year you bought the home (or “Older”).",
		"guide.appeal_on_your_own.steps.screen6":    "Comparable homes are optional. The Board's analysts pull their own.",
		"guide.appeal_on_your_own.steps.screen7":    "Review, initial, check the confirmation box and submit.",
		"guide.appeal_on_your_own.steps.step4_keep": "Keep your complaint number. The Board calls it proof that an appeal has been filed. Hearings for people filing on their own are by phone, and you aren't penalized for not asking for one.",
		"guide.appeal_on_your_own.steps.step5":      "Upload your evidence by the township's evidence deadline, about 10 days after it closes. The Board doesn't accept late evidence, and a hearing doesn't extend the deadline.",
		// <link>: the written statement guide; <link2>: the check on this page.
		"guide.appeal_on_your_own.steps.step5_brief": "Board Rule 14 says every party submits a brief, and the brief must include a color photo of the front of your home taken within the last 12 months. <link>The written statement guide</link> covers what goes in it. If you list similar homes, our free evidence report (a PDF) lists the ones most like yours, whether assessed lower or higher: start at <link2>Check my home</link2>.",
		// {weeks}: a range of weeks ("8–16"). {tax_bill}: the sentence
		// guide.appeal_on_your_own.tax_bill.
		"guide.appeal_on_your_own.steps.step6": "Wait for the decision. The Board says it comes {weeks} weeks after the township's filing deadline, by email and mail if you logged in, by mail only if you filed as a guest. You can also look it up in the <ext>Board&#39;s decision search</ext>. {tax_bill} More in <link>after you file</link>.",
		// {rereview}: the paragraph guide.after_you_file.rereview. {days}:
		// PTAB's deadline in days (30).
		"guide.appeal_on_your_own.steps.step7": "{rereview} Or you can appeal to the state Property Tax Appeal Board within {days} days of the Board's written decision. More in <link>after you file</link>.",
		// When a Board decision reaches the bill: the same words as
		// bor.TaxBill, which the guided check uses. Plain text (no tags).
		"guide.appeal_on_your_own.tax_bill": "If the Board lowers your assessment, the change shows up on the following year's tax bill.",

		"guide.appeal_on_your_own.who.p1": "You can file for a home titled in your own name. Anyone else filing for an owner needs to be an attorney.",
		// A fold's summary.
		"guide.appeal_on_your_own.who.fold": "Board Rule 1 and the edge cases",
		// The words in “ ” quote Board Rule 1.
		"guide.appeal_on_your_own.who.rule1": "Rule 1: “Individual taxpayers may represent properties titled in their own names pro se, or they may retain an attorney to represent them before the Board.” And: “A person who is not an attorney may not represent a taxpayer before the Board of Review.”",
		"guide.appeal_on_your_own.who.li1":   "A consultant can't represent a homeowner at the Board.",
		"guide.appeal_on_your_own.who.li2":   "A home owned by a corporation or an LLC has to be appealed by an attorney.",
		"guide.appeal_on_your_own.who.li3":   "The taxpayer or their attorney signs the complaint (Rule 16).",
		"guide.appeal_on_your_own.who.li4":   "A family member filing for an owner: no Board page says this is allowed, and Rule 1 points against it.",
		"guide.appeal_on_your_own.who.li5":   "If you file and an attorney has also filed for the same PIN, your complaint overrides theirs (Rule 10).",

		"guide.appeal_on_your_own.other_ways.p1": "You can also file the official Complaint Form in person at Room 601, 118 N. Clark St., or by mail, where the postmark is the filing date. Faxed forms aren't accepted, and each property needs its own complaint. <link>The forms guide</link> has the details.",
		"guide.appeal_on_your_own.other_ways.p2": "The Board's FAQ says filing is free and its staff will help with any part of an appeal. You can file at the Board even if you already appealed to the Assessor: <link>how the two differ</link>.",
	})
}
