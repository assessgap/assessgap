package i18n

// Lake County, Illinois's pages (internal/web/lake.go, views/lake*.templ):
// its frame, /lake, its search, its townships, the two check screens and its
// error pages. "Lake County Board of Review", "Smartfile", "Township
// Assessor's Office", "Lake County Comparable Property Grid" and "Property
// Tax Appeal Board" are official names: keep them in English (with a
// translation in parentheses the first time on a page). Township names are
// data and stay English.
func init() {
	add(En, Catalog{
		// The county's name: beside the brand in the header and footer, a
		// breadcrumb, the footer's heading.
		"lake.county": "Lake County",
		// The header's and footer's link to the search on /lake.
		"lake.check_home": "Check a home",
		// A link and heading: the list of Lake's townships.
		"lake.townships": "Townships",
		// A home with no address: its 10-digit PIN ("PIN 02-07-401-105").
		"lake.pin": "PIN {pin}",

		// The footer.
		// A link to the county's page of each township's filing dates (the
		// county posts them, Rules II.F).
		"lake.footer.dates": "Filing dates by township",
		// A link to the Board of Review's rules (a PDF); {year} is their year.
		"lake.footer.rules": "The Board's {year} rules",
		// {year} is the year of the Board's rules the steps follow.
		"lake.footer.sources":    "Assessed values, building records and sales are from Lake County's public data: the county's GIS parcel layer and its Data Extract. The filing steps follow the Lake County Board of Review's {year} rules.",
		"lake.footer.disclaimer": "AssessGap is a free, independent tool from AssessGap LLC. We're not affiliated with Lake County, its Board of Review, the Chief County Assessment Office, any township assessor or any government office. We're not a law firm, we don't give legal advice, and nothing here is an appraisal.",

		// /lake: the tab title, the search engines' description, the page.
		"lake.home.title":   "Lake County property tax appeal check",
		"lake.home.desc":    "Compare a Lake County, Illinois home's assessment with similar homes nearby.",
		"lake.home.heading": "Lake County, Illinois",
		"lake.home.lead":    "Compare your home's building assessment per square foot with similar homes in your neighborhood, from the county's public data.",
		// For screen readers: the search's section.
		"lake.home.check_label": "Check a Lake County home",
		// 35 ILCS 200/16-55 is the Illinois law that sets the deadline; keep it.
		"lake.home.appeals": "Appeals go to the Lake County Board of Review. Each township has its own dates: appeals are due 30 days after its assessments are published (35 ILCS 200/16-55).",
		// After lake.home.appeals, and on /il/lake/townships: whether the
		// county has posted any township's dates for {year}, the coming session.
		"lake.home.dates_none": "The county hasn't posted any township's {year} dates yet. Each township's page offers an email when they're posted.",
		"lake.home.dates_some": "Each township's page has its {year} dates, or an email when the county posts them.",

		// The search form.
		"lake.search.label":  "Your Lake County address or 10-digit PIN",
		"lake.search.button": "Check",
		"lake.search.hint":   "Single-family homes. The 10-digit PIN on your tax bill works too, with or without dashes.",
		// The search's results page.
		"lake.search.title": "Search Lake County",
		// A Cook County PIN typed in Lake's search; the link opens it in Cook's check.
		"lake.search.cook": "That's a 14-digit Cook County PIN. <link>Check it in Cook County</link>",
		// {q} is what the reader typed.
		"lake.search.none": "No Lake County home matches \"{q}\". Try the street number and name, or the 10-digit PIN on your tax bill.",

		// The check's two screens: their names in the step bar and the tab title.
		"lake.check.stand": "Where you stand",
		"lake.check.file":  "How to appeal",
		// The main button on the first screen, for a home above similar homes.
		"lake.check.next": "Next: how to appeal in Lake County",
		// The same button for any other home, and on the PDF's no-report page.
		"lake.check.see_how": "See how appeals work in Lake County",
		// Back to the search; also the second screen's last button.
		"lake.check.another": "Check another home",
		// A link to the home's township page: "Ela Township".
		"lake.check.township": "{township} Township",
		// The first screen's link to the home's township page (its filing
		// window, the email signup, the rules): "Ela Township's appeal page".
		"lake.check.township_page": "{township} Township's appeal page",
		// The home's values as the county has them: dollar amounts and square feet.
		"lake.check.record": "Assessed at {av} (building {building}, land {land}). {sqft} sq ft of living area above ground.",
		// Which values the page compares. {year} is the roll year.
		"lake.check.year_published": "These are the {year} assessed values the township assessor published, before any Board of Review change.",
		"lake.check.year_board":     "These are the {year} assessed values after the Board of Review.",
		// Added when those values' appeals are past: {year} is theirs, {next} the coming one.
		"lake.check.year_next": "Appeals of {year} values were due in {year}. The next appeal is of the {next} assessments, once each township's are published, and these figures will change then.",
		// For screen readers: the card with the home's recent sale.
		"lake.check.sale_label": "This home's recent sale",
		// The recent sale, as a fact: {price}, {date}; {year} is the year of the
		// appeal the page points to.
		"lake.check.sale": "This home sold for {price} on {date}, a sale the county's records mark as qualified. The Board of Review considers an arm's-length sale within 12 months of January 1, {year}, as possible evidence of a home's value.",
		// The same for a sale on record that falls before the window of the
		// appeal the page points to ({year}).
		"lake.check.sale_outside": "This home sold for {price} on {date}, a sale the county's records mark as qualified. This sale was more than 12 months before January 1, {year}, the date the Board's rule uses for the {year} appeal.",

		// The township's filing window. {township} is its name, {year} the
		// session's year, dates are written out.
		// The county, not the Board, posts the dates (Rules II.F).
		"lake.window.unposted": "The county hasn't posted {township} Township's {year} filing dates.",
		"lake.window.notify":   "Get an email when they're posted",
		"lake.window.upcoming": "{township} Township's assessments are to be published on {published}; the last day to file is {deadline}.",
		"lake.window.open":     "{township} Township is open for Board of Review appeals until {deadline}.",
		"lake.window.closed":   "{township} Township's {year} filing window closed on {deadline}.",

		// The second screen: how to appeal.
		"lake.file.heading": "Appeal at the Lake County Board of Review",
		"lake.file.homes":   "Your home's most similar homes",
		// Each similar home's rate ({rate}, dollars per sq ft) against the reader's home.
		"lake.file.home_higher": "{rate}, assessed higher per sq ft",
		"lake.file.home_lower":  "{rate}, assessed lower per sq ft",
		"lake.file.home_same":   "{rate}, assessed the same per sq ft",
		"lake.file.intro":       "Your home isn't assessed higher per square foot than most similar homes, so this comparison doesn't show it assessed above them.",
		"lake.file.report":      "Your evidence report",
		// {closest} is "3 most similar homes"; {lower} is "2 of 3 assessed lower per sq ft than yours".
		"lake.file.report_text": "A PDF setting your home beside its {closest} ({lower}), with these steps.",
		"lake.file.download":    "Download the PDF",

		// The Board's published steps (from its 2026 rules). {township} is
		// "Ela Township".
		"lake.steps.grid":      "Choose your comparable homes",
		"lake.steps.grid_text": "In Smartfile you build the Lake County Comparable Property Grid: the Board asks for at least 3 comparable homes, and the grid takes 5. You type each home's PIN, and the grid fills in its details from the county's records.",
		// The same step in the six townships the Rules (p. 3) set apart. The
		// words in “ ” quote the Rules; {township} is "Ela Township". The
		// evidence report uses the English text too.
		"lake.steps.grid_text_nonreporting": "The Board asks for at least 3 comparable homes. Most townships use Smartfile's Lake County Comparable Property Grid, which fills in each home's details from the county's records. For {township}, the Board's rules say appeals filed in Smartfile “rely on preparing a comparable property grid found at the respective township assessor website.” The rules give no address for that site. The Chief County Assessment Office and your Township Assessor's Office help with e-filing.",
		"lake.steps.grid_ours":              "What we add is the choice of homes: below are the homes in your neighborhood most similar to yours, the same ones as in your evidence report, whether assessed lower or higher. You choose which to enter.",
		"lake.steps.talk":                   "Talk with your township assessor",
		"lake.steps.talk_text":              "The Board's rules advise talking with your Township Assessor's Office before you file. The deadline doesn't move for it.",
		"lake.steps.file":                   "File on Smartfile by your township's deadline",
		"lake.steps.file_text":              "Appeals are filed online on the Board's Smartfile portal, one case per property: a property with several PINs is one case. The deadline is 30 days after {township}'s assessments are published. The Board requires your evidence when you file.",
		// The link to the Board's online filing portal (its name).
		"lake.steps.smartfile": "Smartfile",
		"lake.steps.after":     "After you file",
		// {days} is the number of days to appeal to the state board (30).
		"lake.steps.after_text": "You can ask for a decision on the evidence alone, or a hearing by phone, video or in person. The Board can confirm, lower or raise an assessment. It decides at the hearing and sends its written decision after the township's hearings end. If you disagree, you can appeal to the state Property Tax Appeal Board within {days} days of that written decision.",
		"lake.steps.rules":      "The Board's 2026 rules (PDF)",
		// On a township's page; {township} is "Ela".
		"lake.nonreporting": "{township} is one of six townships whose appeals rely on a comparable property grid from the township assessor's website, the Board's rules say.",
		// The one township whose homes the engine doesn't compare
		// (comps.LakeStaleTownship).
		"lake.township.not_compared": "We can't compare homes in {township} yet: the county's records of home sizes there are out of date for some homes. The filing dates and steps still apply.",

		// /il/lake/townships and each township's page. {name} is the township's name.
		"lake.townships.title": "Lake County townships",
		"lake.township.title":  "{name} Township, Lake County",
		// {year} is the filing session's year.
		"lake.township.window": "Board of Review filing window, {year}",
		"lake.township.dates":  "The county publishes each township's assessments on its own date, and appeals are due 30 days after it. Each township's dates are on the county's <link>filing deadlines page</link>.",
		// 35 ILCS 200/9-145 is the Illinois law; keep it.
		"lake.township.level": "Lake County assesses homes at one-third of their fair cash value (35 ILCS 200/9-145).",
		// {level} is the sentence above; the link is the Board's page that states it.
		"lake.township.level_page": "{level} <link>The Board's appeal page</link> says the same.",
		// The link is the Board's rules (a PDF).
		"lake.township.rules":  "Appeals follow the Board of Review's <link>2026 rules</link>.",
		"lake.township.notify": "Get an email when the dates are posted",

		// Lake's 404, error, email-signup result and no-report pages.
		"lake.notfound.title":   "Not found",
		"lake.notfound.heading": "We couldn't find that page or PIN",
		"lake.notfound.text":    "Search for a Lake County home by address or PIN, or pick a township.",
		"lake.error.title":      "Something went wrong",
		"lake.error.heading":    "Something went wrong on our end",
		// {email} is the support address, as a link.
		"lake.error.text":   "Please try again in a minute. If it keeps happening, email <link>{email}</link>.",
		"lake.notify.title": "Email updates",
		"lake.links.home":   "Lake County home page",
		// {name} is the home's address.
		"lake.noreport.title": "Evidence report · {name}",
		"lake.noreport.text":  "The evidence report compares a home with similar homes nearby, so there's none for this one. Where and how to file with the Board of Review is the same for every home.",
	})
}
