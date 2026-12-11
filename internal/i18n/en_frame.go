package i18n

// The frame: the header, the phone menu, the footer, the shared components'
// own words, the link previews, the 404s and the error pages.
func init() {
	add(En, Catalog{
		// The language links' navigation landmark, for screen readers.
		"frame.languages": "Languages",

		// The header's links (the desktop bar and the phone menu). The
		// landmark's name, for screen readers.
		"frame.nav.main":      "Main",
		"frame.nav.check":     "Check my home",
		"frame.nav.townships": "Appeal dates by township",
		// The same link in the desktop bar on a narrow screen, where the
		// full label would wrap: keep it one short word if you can.
		"frame.nav.townships_short": "Townships",
		"frame.nav.how":             "How it works",
		// Lake County's header links.
		"frame.nav.lake_check":     "Check a home",
		"frame.nav.lake_townships": "Townships",
		// The phone menu's button.
		"frame.menu": "Menu",

		// The footer's two link lists, headed "Site" and "About".
		"frame.footer.site":        "Site",
		"frame.footer.deadlines":   "All appeal deadlines",
		"frame.footer.guides":      "Guides to appealing",
		"frame.footer.methodology": "Methodology",
		"frame.footer.data":        "Appeal results data",
		"frame.footer.about_head":  "About",
		"frame.footer.about":       "About",
		"frame.footer.terms":       "Terms",
		"frame.footer.privacy":     "Privacy",
		// The link to the source code on GitHub.
		"frame.footer.source": "Free and open source",
		// "AssessGap LLC" is the company's legal name: keep it.
		"frame.footer.disclaimer": "AssessGap is a free, independent tool from AssessGap LLC. We're not affiliated with the Cook County Assessor, the Board of Review or any government office. We're not a law firm, we don't give legal advice, and nothing here is an appraisal.",

		// Read by screen readers after every link to another site.
		"frame.new_tab": "(opens in a new tab)",
		// The breadcrumbs' landmark, and the two crumbs many pages share.
		"frame.breadcrumb":      "Breadcrumb",
		"frame.crumb.home":      "Home",
		"frame.crumb.townships": "Townships",
		// A long page's list of its sections.
		"frame.on_this_page": "On this page",
		// The first link on every page, for keyboard users.
		"frame.skip": "Skip to content",
		// A Back link in the guided check.
		"frame.back": "Back",
		// The guided check's step bar: its name, and what a screen reader
		// says before each step's name ({n} and {total} are numbers).
		"frame.step.progress": "Progress",
		"frame.step.of":       "Step {n} of {total}:",
		// The side column beside a long page (its landmark's name).
		"frame.side.more": "More",

		// A link preview (Facebook, iMessage, …) for a page that has none of
		// its own, and the preview image's description.
		"frame.share.title":      "AssessGap: free Cook County property tax appeal check",
		"frame.share.desc":       "Free, open-source check that compares a Cook County home's assessed value with similar homes nearby, using public county data.",
		"frame.share.image_alt":  "AssessGap: Free, open-source Cook County property tax appeal check",
		"frame.share.lake_title": "AssessGap: free Lake County property tax appeal check",
		"frame.share.lake_desc":  "Free, open-source check that compares a Lake County, Illinois home's assessed value with similar homes nearby, using public county data.",

		// The email signup form's errors.
		"frame.notify.email_invalid": "That email address doesn't look right.",
		"frame.notify.no_township":   "We couldn't find this home's township. Sign up on your township's page instead.",

		// The 404 page: its tab title, heading and line.
		"notfound.title": "Not found",
		"notfound.h1":    "We couldn't find that page or PIN",
		"notfound.lead":  "Search for your home by address or PIN, or go to one of the pages below.",
		// The links under a 404 or the error page.
		"notfound.links.home": "Home page",
		// The 404 for a township name that doesn't exist. "crumb" is the
		// last breadcrumb; <link> leads to the townships page.
		"notfound.township.title": "Township not found",
		"notfound.township.crumb": "Not found",
		"notfound.township.h1":    "We couldn't find that township",
		"notfound.township.lead":  "Cook County has 38 townships. Pick yours below, or see <link>appeal dates by township</link>.",

		// The error page (500). {email} is the support address.
		"error.title": "Something went wrong",
		"error.h1":    "Something went wrong on our end",
		"error.lead":  "Please try again in a minute. If it keeps happening, email <link>{email}</link>.",
		// The page shown instead of the evidence report PDF for a home that
		// has none. {home} is its address. The heading above body says why.
		"error.no_report.title": "Evidence report · {home}",
		"error.no_report.body":  "The evidence report compares a home with similar homes nearby, so there's none for this one. You can still appeal: the Board's analysts pull their own similar homes for every appeal.",
		"error.no_report.back":  "See what you can do for this home",
	})
}
