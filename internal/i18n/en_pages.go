package i18n

// How it works, About, Terms and Privacy.
func init() {
	add(En, Catalog{
		// How it works.
		"pages.how.title":         "How it works",
		"pages.how.desc":          "How AssessGap compares a Cook County home's assessment with similar homes nearby, step by step, using the county's public data.",
		"pages.how.lead":          "In Cook County, your property tax bill depends on your home's assessed value. The Assessor sets it with a model that values every home in the county, and the Board of Review hears appeals from owners who think theirs is too high.",
		"pages.how.compare.title": "What we compare",
		// {size}: "±25%"; {age}: pages.how.age; {max_comps}: a count;
		// <link>: to the methodology's rules.
		"pages.how.compare.body": "One ground the Board of Review accepts is <em>lack of uniformity</em>: similar homes nearby are assessed lower than yours. We look up homes in your Assessor neighborhood with the same property class (or the same broad group), similar size (within {size} of your square footage) and similar age (within {age}). Then we keep the {max_comps} closest matches. Distance counts most, then size, age, bathrooms, lot, style and exterior. <link>The exact rules</link>.",
		// An age range around the home's: "±15 years".
		"pages.how.age#one":        "±{n} year",
		"pages.how.age#other":      "±{n} years",
		"pages.how.compare.parts":  "Your assessed value has two parts, the building and the land. We compare the building, per square foot, because the Assessor values land separately at one rate for the neighborhood. Comparing the total would make a home on a bigger lot look over-assessed even when its building is assessed like its neighbors'. If your building is well above the median of similar homes, that's the kind of evidence a uniformity appeal uses.",
		"pages.how.compare.land":   "We check the land separately. If your land rate per square foot differs from similar homes', the report points it out so you can check it with the Assessor.",
		"pages.how.compare.ptab":   "For each similar home we list the details the Property Tax Appeal Board weighs when it compares homes: distance, design, construction, living area, age, bathrooms, basement, central air, fireplaces and garage, and how each one differs from yours.",
		"pages.how.describe.title": "How we describe the comparison",
		// {min}: the fewest similar homes for the evidence report.
		"pages.how.describe.body": "We don't tell you whether to appeal. The report shows how your building compares with the median of similar homes, how many of them are assessed lower, and how appeals went for homes in the same place among similar homes (near the top, in the middle, near the bottom). We offer the free evidence report (a PDF) for any home with {min} or more similar homes. It lists the most similar of them, whether assessed lower or higher.",
		"pages.how.tested.title":  "How we tested it",
		// The backtest. {tuning_appeals}, {holdout_appeals}: counts;
		// {tuning_years}: pages.how.years; {holdout_year}: a year;
		// {in_line}: "1%"; {strong_share}, {low_share}: pages.how.share.*;
		// {above_rate}, {below_rate}: "92%"; {past}: the sentence that these
		// are past results, not a prediction.
		"pages.how.tested.body": "We chose how to pick and compare similar homes using {tuning_appeals} Board of Review appeals from {tuning_years}, then tested the result once on {holdout_appeals} appeals from {holdout_year} that the choice never used. Of homeowners who appealed on their own in {holdout_year} with a building at least {in_line} above the median of similar homes, and higher than at least {strong_share} of them, about {above_rate} got a reduction. With a building more than {in_line} below the median, and higher than fewer than {low_share} of them, about {below_rate} did. {past}",
		// Two tax years: "2023 and 2024".
		"pages.how.years": "{first} and {second}",
		// Shares of the similar homes, in "higher than at least … of them".
		"pages.how.share.three_quarters": "three quarters",
		"pages.how.share.a_quarter":      "a quarter",
		"pages.how.share.half":           "half",
		"pages.how.methodology":          "Methodology",
		"pages.how.if_not.title":         "If an appeal doesn't work",
		"pages.how.if_not.body":          "Each tax year you can appeal to the Assessor and then to the Board of Review. If the Board of Review doesn't lower your assessment, you can appeal to the state Property Tax Appeal Board. And you can appeal again the next year.",
		"pages.how.dont.title":           "What we don't do",
		"pages.how.dont.value":           "We don't estimate what your home would sell for.",
		"pages.how.dont.file":            "We don't file anything for you or represent you.",
		"pages.how.data.title":           "Where the data comes from",
		"pages.how.data.body":            "Everything comes from Cook County's public open data portal: parcel characteristics, assessed values, sales and Board of Review appeal outcomes. We update our copy as the county publishes new data. If the county's data about your home is wrong, our comparison will be too, so check the details we show.",
		"pages.how.faq.title":            "Common questions",
		"pages.how.faq.worth.q":          "Does this tell me what my home is worth?",
		"pages.how.faq.worth.a":          "No. We compare assessed values between similar homes. That is a uniformity comparison, which is one of the grounds the Board of Review accepts. We never estimate what a home would sell for.",
		"pages.how.faq.why.q":            "Why would my assessment be out of line?",
		"pages.how.faq.why.a":            "The Assessor values hundreds of thousands of homes with a model. Some homes end up assessed higher per square foot than near-identical neighbors. The Board of Review exists to correct that.",
		"pages.how.faq.official.q":       "Is this the Assessor's or the Board of Review's website?",
		"pages.how.faq.official.a":       "No. AssessGap is independent. We use the county's public open data, and you file with the Board of Review yourself.",
		"pages.how.faq.when.q":           "When can I appeal?",
		// <link>: to the township list.
		"pages.how.faq.when.a": "The Board of Review opens each township for at least 30 days, on its own schedule. See <link>appeal dates by township</link>, or leave your email on your township's page and we'll send you its dates.",
		"pages.how.check":      "Check my home",
		"pages.how.dates":      "Appeal dates by township",

		// About.
		"pages.about.title":       "About",
		"pages.about.desc":        "Who runs AssessGap, a free and open-source Cook County property tax appeal check, how to check our work and how to reach us.",
		"pages.about.lead":        "We compare a Cook County home's assessment with similar homes nearby, using the county's public data, and build the evidence report for a Board of Review appeal. AssessGap LLC runs the site. It's built by one independent developer.",
		"pages.about.check.title": "How to check our work",
		// <link>: the methodology page; <code>: the code on GitHub (opens in
		// a new tab).
		"pages.about.check.body":    "The <link>methodology page</link> has the rules we use to pick similar homes and how we tested them against past appeals. The code is <code>open source on GitHub</code>.",
		"pages.about.contact.title": "Contact",
		// {email}: the support address.
		"pages.about.contact.body": "Email {email}. If a number on your report looks wrong, include the PIN and we'll check it against the county's data.",

		// Terms of use.
		"pages.terms.title": "Terms of use",
		"pages.terms.desc":  "AssessGap's terms of use: what the site is and isn't, your decisions, no warranty, acceptable use and how to contact us.",
		// {date}: when the page last changed.
		"pages.terms.updated":        "Last updated {date}.",
		"pages.terms.lead":           "AssessGap is run by AssessGap LLC (\"we\"). By using AssessGap you agree to these terms.",
		"pages.terms.what.title":     "What AssessGap is",
		"pages.terms.what.body":      "AssessGap is an information tool. It compares assessed values of similar homes using public Cook County data. It is not a law firm, does not provide legal advice, does not represent you before any government body, and is not an appraisal or an opinion of any property's value. AssessGap is not affiliated with the Cook County Assessor, the Board of Review or any government office.",
		"pages.terms.yours.title":    "Your decisions",
		"pages.terms.yours.body":     "Whether to appeal, and everything you file, is your decision and your responsibility. You can file an appeal yourself at no cost without using AssessGap. Results depend on public data that may contain errors, and appeal outcomes are never guaranteed.",
		"pages.terms.warranty.title": "No warranty",
		"pages.terms.warranty.body":  "AssessGap is provided \"as is.\" To the extent the law allows, we disclaim all warranties and are not liable for any indirect or consequential damages.",
		"pages.terms.use.title":      "Acceptable use",
		"pages.terms.use.body":       "Don't scrape the site in bulk, interfere with it, or use it for anything unlawful.",
		"pages.terms.contact.title":  "Contact",
		// {email}: the support address.
		"pages.terms.contact.body": "Questions: {email}.",

		// Privacy.
		"pages.privacy.title": "Privacy",
		"pages.privacy.desc":  "What AssessGap collects and why: server logs kept about 30 days, reminder emails, and no third-party analytics or tracking cookies.",
		// {date}: when the page last changed.
		"pages.privacy.updated":       "Last updated {date}.",
		"pages.privacy.collect.title": "What we collect",
		"pages.privacy.collect.logs":  "<strong>Searches and pages you view.</strong> Our server logs record each request: the page's address, your IP address, the details your browser sends with it (such as its type and language) and the page you came from. In a report page's address we replace the PIN with a placeholder, but a PIN or street address can still appear in a logged address, for example one you typed into the search box. We use the logs for troubleshooting, blocking abuse and counting usage, and delete them after about 30 days. The email signup, confirm and unsubscribe pages aren't logged. The property data itself is public county record.",
		"pages.privacy.collect.email": "<strong>Your email address, if you sign up for reminders</strong>, with the township and the kind of reminder. We never store a PIN or street address with your email.",
		"pages.privacy.collect.sent":  "<strong>Emails you send us</strong>, so we can answer them.",
		"pages.privacy.collect.none":  "We don't use advertising trackers or third-party analytics, and we don't set tracking cookies.",
		// The emails we send are in English (for now).
		"pages.privacy.emails.title":  "The emails we send",
		"pages.privacy.emails.what":   "First, one email with a link to confirm your address. We send nothing else until you confirm, and if you don't within 30 days, we delete your address. After that, for a township, at most two emails each time the Board of Review opens it for appeals: one when it opens, and one 7 days before it closes. For a property type we can't check yet, nothing is sent automatically.",
		"pages.privacy.emails.resend": "Resend (resend.com), a US email service, sends them for us. It receives your email address and what each email says: the township, its dates, and links to confirm or unsubscribe. It never receives a PIN or a street address. Resend keeps its own record of the emails it sends, under its own privacy policy. Our emails have no tracking images, and their links go straight to this site or the Board of Review.",
		"pages.privacy.unsub.title":   "Unsubscribing",
		"pages.privacy.unsub.body":    "Every email has a link to unsubscribe. It deletes your address from our list at once, for every township. We keep a scrambled code made from it (not the address itself) for a year, so no one can sign it up again, you included: to get emails again within the year, write to us. Our nightly backups are kept for about a month, so a deleted address leaves them within about a month.",
		"pages.privacy.use.title":     "What we do with it",
		"pages.privacy.use.body":      "We use your email only for the emails you asked for. We don't sell it, and we share it only with Resend, to send them.",
		"pages.privacy.delete.title":  "Deleting your data",
		// {email}: the support address.
		"pages.privacy.delete.body": "Email {email} and we'll delete your email and anything tied to it.",
	})
}
