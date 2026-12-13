package i18n

// /data: the Board of Review's appeal results by year and class, and the CSV
// downloads (which stay in English). {years} is a span of tax years,
// "2023–2025".
func init() {
	add(En, Catalog{
		"data.crumb.data": "Data",
		// The page's heading and the dataset's name.
		"data.title":       "Cook County Board of Review appeal results",
		"data.title_years": "Cook County Board of Review appeal results, tax years {years}",
		// The search title.
		"data.tab_title": "Cook County Board of Review appeal results, {years}",
		// The search description.
		"data.desc":       "Cook County Board of Review appeal results by year, class, township and neighborhood, self-filed and attorney-filed, with CSVs.",
		"data.desc_years": "Cook County Board of Review appeal results for tax years {years} by year and class, self-filed and attorney-filed, with CSVs by township and neighborhood.",
		// The selection caveat after the past-results one (frame.past_results).
		"data.caveat": "Owners choose whether to appeal, and attorneys choose which cases to take, so these rates describe the appeals that were filed. They don't compare owners with attorneys, or say what an appeal from any one home would get.",
		// The guides' one dated sentence. {year}: a tax year; {rate}: a share,
		// "62%"; {appeals}: a count.
		"data.outcome": "In tax year {year}, {rate} of the {appeals} Board of Review appeals that Cook County owners filed on their own for homes other than condos got a reduction.",
		// {rate}: a share, "62%"; {appeals}: a count.
		"data.lead":          "In Cook County's open data on Board of Review decisions for tax years {years}, {rate} of the {appeals} appeals that owners filed on their own for homes other than condos got a reduction.",
		"data.unavailable":   "The appeal tables aren't available right now. Please try again in a minute.",
		"data.by_year":       "By tax year, {years}",
		"data.by_class":      "By class",
		"data.by_class_help": "The Assessor's property classes, grouped. Our check covers the first group.",
		"data.tax_year":      "Tax year {year}",
		// The tables: a caption, column headings, and the class groups' row names.
		"data.table_caption": "Each cell: the share that got a reduction, of the appeals filed.",
		"data.col_tax_year":  "Tax year",
		"data.col_class":     "Class",
		"data.col_self":      "Filed on their own",
		"data.col_attorney":  "Filed by an attorney",
		"data.group.checked": "Houses and townhomes (classes 202–210, 234, 278, 295)",
		"data.group.flats":   "2–6 flats (classes 211, 212)",
		"data.group.other":   "Other residential classes, not condos",
		// A cell: "62% of 130". <rate> is in bold.
		"data.cell":    "<rate>{reduced}</rate> of {appeals}",
		"data.too_few": "too few for a rate",
		// The downloads.
		"data.files":                "Download the data",
		"data.file_townships#one":   "By township, {years} (CSV, {n} townships)",
		"data.file_townships#other": "By township, {years} (CSV, {n} townships)",
		"data.file_nbhds#one":       "By Assessor neighborhood, {years} (CSV, {n} neighborhoods)",
		"data.file_nbhds#other":     "By Assessor neighborhood, {years} (CSV, {n} neighborhoods)",
		"data.file_groups":          "By class group, {years} (CSV)",
		"data.file_classes":         "By class, {years} (CSV)",
		"data.files_help":           "One row per group, tax year and filer, with the number of appeals, how many the Board reduced, and the share. A row with fewer than 50 appeals has its reductions and share left blank. For the table by class above, use the class-group file: because of those blanks, the class file's rows don't add up to it. Each file starts with lines beginning with # that give the source and this caveat.",
		"data.method":               "Where the numbers come from",
		// "Decrease" is the Board's own word in the data. <link>: the county's dataset, in a new tab.
		"data.method_body": "Every Board of Review decision on a residential property other than a condo (classes 299 and 399), tax years {years}, from <link>Cook County's open data</link>, for properties in the Assessor's parcel data, which gives the township and neighborhood. A reduction is a Board decision of \"Decrease\", of any size. Filed on their own means the Board recorded the appeal as filed by the taxpayer; the rest, including a few with no filer recorded, count as filed by an attorney. A group with fewer than 50 appeals shows its count but no rate. These are the same appeals behind the home page's figure and each township's and neighborhood's page.",
		"data.cite":        "How to cite",
		// {title}: data.title_years.
		"data.cite_body": "AssessGap, \"{title},\" https://assessgap.com/il/cook/data, from Cook County's open data (Board of Review appeals). Please give the date you downloaded it.",
	})
}
