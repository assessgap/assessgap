package i18n

// Neighborhood pages (/townships/<township>/<code>) and the list of them on
// a township's page. A neighborhood is one of the Cook County Assessor's
// neighborhoods: {code} is its five-digit code, {township} its township's
// name and {place} the places on its parcel records ("Oak Lawn",
// "Chicago (ZIP 60655)"), all of which stay in English.
func init() {
	add(En, Catalog{
		"nbhd.crumb": "Neighborhood {code}",
		"nbhd.h1":    "{place} property tax appeals",
		// <link>: jumps to the search box further down the page.
		"nbhd.intro":            "Board of Review appeals in Cook County Assessor neighborhood {code}, {township} Township. The Assessor groups nearby homes into neighborhoods like this one, and our check compares your home with homes in the same one. Not sure this is yours? <link>Check my home</link> and the check uses your home's own neighborhood.",
		"nbhd.appeals.heading":  "Homeowners who appealed on their own, {years}",
		"nbhd.appeals.appeals":  "Appeals",
		"nbhd.appeals.reduced":  "Got a reduction",
		"nbhd.appeals.sentence": "{reduced} of {appeals} appeals filed by homeowners here without an attorney got a reduction.",
		// {reduced}: a share, "41%".
		"nbhd.appeals.attorney":     "Appeals filed by attorneys: {appeals}, and {reduced} got a reduction.",
		"nbhd.when.heading":         "When you can file",
		"nbhd.when.township":        "{township} Township's dates and how to file",
		"nbhd.when.guide_own":       "How to appeal on your own",
		"nbhd.when.guide_statement": "The written statement",
		// The Board's portal, while the township's dates aren't posted.
		"nbhd.when.preregister": "Pre-register with the Board",
		"nbhd.check":            "Check my home",
		// The township's Board of Review window. {days_left}: "14 days left".
		"nbhd.window.open":        "{township} Township is open for Board of Review appeals until {date} ({days_left}).",
		"nbhd.window.upcoming":    "{township} Township opens for Board of Review appeals on {open} and closes on {close}.",
		"nbhd.window.closed":      "{township} Township's {year} Board of Review window closed on {date}. The Board opens it again next session.",
		"nbhd.window.unscheduled": "The Board of Review hasn't posted {township} Township's dates yet. You can pre-register on its portal before it opens.",
		// A folded section's summary.
		"nbhd.fold_summary": "The numbers, and where the homes are",
		// Two tables: appeals by who filed, then where the homes are.
		"nbhd.table.filers_caption": "Board of Review appeals by who filed",
		"nbhd.table.filed_by":       "Filed by",
		"nbhd.table.appeals":        "Appeals",
		"nbhd.table.reduced":        "Reduced",
		"nbhd.table.avg_cut":        "Average reduction",
		"nbhd.table.row_owners":     "Homeowners on their own",
		"nbhd.table.row_attorneys":  "Attorneys",
		"nbhd.table.places_caption": "Where the houses and townhomes in this neighborhood are",
		"nbhd.table.place":          "Place on the parcel record",
		"nbhd.table.homes":          "Homes",
		"nbhd.table.share":          "Share",
		"nbhd.table.zip":            "ZIP {zip}",
		"nbhd.table.no_muni":        "No municipality on the record",
		"nbhd.notes.appeals":        "Board of Review decisions from the county's open data, tax years {years}, for residential properties other than condos in this neighborhood. An appeal is one property in one tax year, so a home that appealed twice counts twice. The average reduction counts only appeals that got one, as a share of assessed value.",
		// {homes}: a count, "1,234".
		"nbhd.notes.places": "Places are from the Assessor's parcel records for the {homes} houses and townhomes here. A place with under a tenth of them isn't listed.",
		// The links at the foot of the page, for screen readers.
		"nbhd.more_nav": "More in this township",
		"nbhd.back":     "Neighborhoods in {township}",
		"nbhd.guides":   "Guides",

		// A neighborhood's name where it has no better one, built from its
		// parcel records. {zips}: "60625, 60630". {place}: "Oak Lawn".
		"nbhd.place.zip":          "ZIP {zips}",
		"nbhd.place.zip_area":     "ZIP {zip} area",
		"nbhd.place.code":         "Neighborhood {code}",
		"nbhd.place.with_zip":     "{place} (ZIP {zips})",
		"nbhd.place.chicago_area": "Chicago {zip} area",
		"nbhd.place.area":         "{place} area",
		// The last two of a list of places: "Oak Lawn, Hometown and Chicago Ridge".
		"nbhd.place.and": "{list} and {last}",
		// Search titles, longest first; the shortest that fits is used.
		"nbhd.title.long":  "{place} property tax appeals, neighborhood {code}",
		"nbhd.title.short": "{place} tax appeals, neighborhood {code}",
		"nbhd.title.code":  "Neighborhood {code} property tax appeals",
		// Search descriptions. {appeals}: a count; {years}: "2023–2025".
		"nbhd.desc.long":  "{place}, {township} Township, Cook County, neighborhood {code}: {appeals} self-filed Board of Review appeals in {years}, and the share that were reduced.",
		"nbhd.desc.short": "{place}, {township} Township, Cook County, neighborhood {code}: {appeals} self-filed Board of Review appeals in {years}.",

		// The list on a township's page. {n}: at least 50.
		"nbhd.list.intro":     "How appeals went in each Assessor neighborhood with at least {n} appeals by homeowners on their own, by the places on its parcel records.",
		"nbhd.list.row#one":   "Neighborhood {code} · {appeals} appeal",
		"nbhd.list.row#other": "Neighborhood {code} · {appeals} appeals",
		"nbhd.list.summary":   "Neighborhoods in {name} ({n})",
	})
}
