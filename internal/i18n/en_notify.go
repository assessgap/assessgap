package i18n

// The email signup form and its answers (notify.*), and the pages a
// confirm or unsubscribe link opens (mail.*). The emails themselves are in
// English; these pages describe those English emails.
func init() {
	add(En, Catalog{
		// The signup form. A form for one list labels its field with what
		// that list sends.
		"notify.ask.township": "Email me my township's appeal dates",
		"notify.ask.lake":     "Email me when this township's dates are posted",
		"notify.ask.other":    "Email me when this property type is supported",
		// File it while the township is open and its "7 days left" email is
		// still to come: its dates are on the page already. {township}: a
		// township's name.
		"notify.ask.township_remind":    "Email me a reminder before {township} Township closes",
		"notify.choice.township_remind": "A reminder before {township} Township closes",
		// A form offering two lists: a heading, then one checkbox each.
		"notify.choose":          "Email me:",
		"notify.choice.township": "My township's appeal dates",
		"notify.choice.condo":    "When you can check condos",
		"notify.choice.other":    "When you can check this property type",
		// The email field's label, for screen readers.
		"notify.email": "Email address",
		// The form's button.
		"notify.submit": "Notify me",
		// The line under the form, built from these sentences in order: the
		// first, one for each list offered, then the last.
		"notify.sends.first":           "First a link to confirm.",
		"notify.sends.lake":            "Then one email a year, when the county posts this township's dates. Nothing else is sent.",
		"notify.sends.township":        "Then at most two emails each time your township is open for appeals: one with its dates, and one 7 days before it closes.",
		"notify.sends.township_of_two": "Appeal dates: at most two emails each time your township is open for appeals, one with its dates and one 7 days before it closes.",
		"notify.sends.other":           "There's no date for this, and nothing is sent automatically. If we add it, we'll write once.",
		"notify.sends.condo_of_two":    "Condos: there's no date for this, and nothing is sent automatically. If we add it, we'll write once.",
		"notify.sends.other_of_two":    "This property type: there's no date for this, and nothing is sent automatically. If we add it, we'll write once.",
		"notify.sends.last":            "Every email has a link to unsubscribe.",
		// The form's errors.
		"notify.error.choose_one":  "Choose at least one of the emails.",
		"notify.error.address":     "That email address doesn't look right.",
		"notify.error.no_township": "We couldn't find this home's township. Sign up on your township's page instead.",
		// The answer to every signup.
		"notify.thanks.title": "Check your email for a link to confirm.",
		"notify.thanks.body":  "It usually comes within an hour. If we sent you one in the last day, use that one. Until you confirm, we send nothing else.",
		// The page around the answer, and the form's region name when it has
		// no heading.
		"notify.page_title": "Email updates",
		"notify.region":     "Email updates",

		// Under each mail page.
		"mail.back":  "Back to AssessGap",
		"mail.dates": "Appeal dates by township",
		// The confirm link's page.
		"mail.confirm.title":  "Confirm your email",
		"mail.confirm.asked":  "You asked for:",
		"mail.confirm.button": "Confirm",
		// After confirming.
		"mail.confirmed.title": "Your email is confirmed",
		"mail.confirmed.unsub": "Every email has a link to unsubscribe.",
		// The unsubscribe link's page.
		"mail.unsub.title":        "Stop all emails from AssessGap",
		"mail.unsub.body":         "This stops every email to your address and deletes it from our list. For a year, the signup form can't add this address again.",
		"mail.unsub.button":       "Unsubscribe",
		"mail.unsubscribed.title": "You're unsubscribed",
		"mail.unsubscribed.body":  "We deleted your address from our list. You won't get any more emails from us.",
		// {email}: the support address.
		"mail.unsubscribed.again": "To get emails again within a year, write to {email}.",
		// An unsubscribe link we can't read: how to stop the emails first (#193).
		// {email}: the support address.
		"mail.unsub_invalid.title": "This unsubscribe link doesn't work",
		"mail.unsub_invalid.stop":  "To stop our emails, use the unsubscribe link in any email from us, or write to {email}.",
		"mail.unsub_invalid.why":   "The link may be cut off.",
		// A confirm link we can't read.
		"mail.invalid.title": "This link doesn't work",
		"mail.invalid.body":  "It may be cut off. A confirm link also stops working after 30 days, when we delete signups that weren't confirmed.",
		// {email}: the support address.
		"mail.invalid.help": "To sign up again, use the form on your township's page. To stop our emails, write to {email}.",

		// Each signup the confirm page lists ("You asked for:"), as the
		// confirmation email lists it. {township}: a township's name (data,
		// in English); {date}: a long date; {year}: Lake's tax year.
		"mail.item.condo":          "Condos: we can't check them yet, and there's no date. Nothing is sent automatically for this. If we add condos, we'll write once.",
		"mail.item.unsupported":    "Your property type: we can't check it yet, and there's no date. Nothing is sent automatically for this. If we add it, we'll write once.",
		"mail.item.lake_due":       "{township} Township, Lake County: one email with its {year} dates, which the county has posted. The last day to file is {date}.",
		"mail.item.lake_closed":    "{township} Township, Lake County: its {year} filing window closed on {date}.",
		"mail.item.lake_waiting":   "{township} Township, Lake County: one email when the county posts its {year} dates.",
		"mail.item.open":           "{township} Township is open for appeals until {date}: an email with its dates, and one 7 days before it closes.",
		"mail.item.open_last_week": "{township} Township is open for appeals until {date}: one email with its dates.",
		"mail.item.upcoming":       "{township} Township opens for appeals on {date}: an email when it opens, and one 7 days before it closes.",
		"mail.item.not_posted":     "{township} Township: an email when the Board of Review opens it for appeals, and one 7 days before it closes.",

		// What a confirmed township signup gets next, on the confirmed page.
		// {township}: a township's name; {date}: a long date.
		"mail.next.closes_tonight": "{township} Township's filing closes today, {date}. We send only between 8 a.m. and 8 p.m., so there's no email for this window.",
		"mail.next.open_last_week": "{township} Township is open for appeals until {date}. We'll email its dates soon (we send between 8 a.m. and 8 p.m.). That's the only email for this window.",
		"mail.next.open":           "{township} Township is open for appeals until {date}. We'll email its dates soon (we send between 8 a.m. and 8 p.m.), and once more 7 days before it closes.",
		"mail.next.upcoming":       "{township} Township opens for appeals on {date}. We'll email you that day or soon after, and 7 days before it closes.",
		"mail.next.not_posted":     "The Board of Review hasn't posted {township} Township's next dates. We'll email you when it opens the township, and 7 days before it closes.",
	})
}
