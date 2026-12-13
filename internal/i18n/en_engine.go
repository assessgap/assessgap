package i18n

// The engine's sentences (internal/comps), which the details page and the
// guided check show: the report's reasons, the please-verify checks, the
// record next to similar homes, the differences between homes, the tax-bill
// exemptions and why a property can't be compared. The engine writes the same
// English itself for the CLI and the PDF; internal/web's TestPhrasesMatchEngine
// fails if the two ever differ, so change a sentence in both places.
//
// Slots: a {pct} is a whole percent with its sign ("12%"); {rate}, {median}
// and other money figures come formatted ("$12.34", "$4,500"); {n} is a
// count that picks the plural form.
func init() {
	add(En, Catalog{
		// ---- The report's reasons, below the chart on the details page.
		// Too few similar homes: the whole result. {n} is how many were found.
		"engine.reason.too_few#one":   "We found only {n} similar home in your neighborhood. That's too few for a fair comparison.",
		"engine.reason.too_few#other": "We found only {n} similar homes in your neighborhood. That's too few for a fair comparison.",
		// {rate} and {median} are dollars of building assessed value per square
		// foot; {rel} is one of engine.rel.*.
		"engine.reason.rate#one":   "Your building is assessed at {rate} per sq ft. The median for {n} similar home in your neighborhood is {median}, so yours is {rel}.",
		"engine.reason.rate#other": "Your building is assessed at {rate} per sq ft. The median for {n} similar homes in your neighborhood is {median}, so yours is {rel}.",
		"engine.rel.in_line":       "in line with the median",
		"engine.rel.above":         "{pct} above the median",
		"engine.rel.below":         "{pct} below the median",
		// {search} is engine.search: how the similar homes were picked.
		"engine.reason.widened": "There weren't enough close matches, so we widened the search ({search}). The match is looser as a result.",
		// {land}, {value} and {less} are assessed values in dollars, not market
		// values or tax.
		"engine.reason.median_rate": "Assessed at the median rate, plus your land ({land}), your home would be at {value}, or {less} less than now.",
		// A past rate and its caveat, always together. {group} is one of
		// engine.group.*; {rate} is a whole number, before the percent sign.
		"engine.reason.past_rate":  "In 2025, homeowners who appealed on their own with a building {group} got a reduction about {rate}% of the time. That's what happened to past appeals, not a prediction for any one home.",
		"engine.group.0":           "at least 1% above the median and above three quarters or more of similar homes",
		"engine.group.1":           "at least 1% above the median but above fewer than three quarters of similar homes",
		"engine.group.2":           "within 1% of the median",
		"engine.group.3":           "more than 1% below the median but still above a quarter or more of similar homes",
		"engine.group.4":           "more than 1% below the median and above fewer than a quarter of similar homes",
		"engine.reason.thin#one":   "This rests on only {n} similar home.",
		"engine.reason.thin#other": "This rests on only {n} similar homes.",

		// ---- How the similar homes were picked (a lower-case phrase inside
		// the widened reason and the homes table's caption). {sf} is a percent.
		"engine.search":                        "same neighborhood, {who}, building sq ft within ±{sf}{age}{within}",
		"engine.search.age#one":                ", built within ±{n} year",
		"engine.search.age#other":              ", built within ±{n} years",
		"engine.search.within_mile":            ", within {miles} mile",
		"engine.search.within_miles":           ", within {miles} miles",
		"engine.search.class":                  "class {class}",
		"engine.search.one_story_homes":        "one-story homes",
		"engine.search.multi_story_homes":      "multi-story homes",
		"engine.search.townhome_homes":         "townhome homes",
		"engine.search.same_house_type":        "the same house type",
		"engine.search.lake_multi_story_homes": "homes of more than one story",

		// ---- Please-verify checks, under their row of "What the Assessor has
		// on file". Figures are from the county's records.
		"engine.flag.land":    "Please verify your land assessment. The Assessor has land AV of {land_av} on {land_sf} sq ft, or {rate} per sq ft. Similar homes' median is {median} per sq ft, and land is usually assessed at one rate across a neighborhood.",
		"engine.flag.bldg_sf": "Please verify your building square footage. The Assessor has {sf} sq ft. The median for {n} homes in your neighborhood with {rooms} rooms and {beds} bedrooms is {median} sq ft. If the record is wrong, fixing it may matter more than any comparison.",
		"engine.flag.beds":    "Please verify the room counts. The record has {beds} bedrooms but only {rooms} rooms in total.",
		"engine.flag.fbath":   "Please verify the bathroom count. The record has no full bathrooms.",
		"engine.flag.yrblt":   "Please verify the year built. The record has {year}.",
		// {baths} is engine.baths.*; {median} may have a decimal ("2.5").
		"engine.flag.baths":          "Please verify the bathroom count. The Assessor has {baths}. The median for {n} homes in your neighborhood with {rooms} rooms and {beds} bedrooms is {median} baths (a half bath counts as half).",
		"engine.flag.bsmt_fin":       "Please verify the basement finish. The Assessor has it as finished (a rec room), but {m} of the {n} similar homes with a basement have an unfinished one.",
		"engine.flag.air":            "Please verify central air. The Assessor has central air on record, but {m} of the {n} similar homes don't.",
		"engine.baths.full#one":      "{n} full bath",
		"engine.baths.full#other":    "{n} full baths",
		"engine.baths.half#one":      "{n} half bath",
		"engine.baths.half#other":    "{n} half baths",
		"engine.baths.full_and_half": "{full} and {half}",

		// ---- A home's recorded features, in lower case; the tables capitalize
		// the first letter.
		"engine.word.one_story":            "1-story",
		"engine.word.one_and_a_half_story": "1.5-story",
		"engine.word.two_story":            "2-story",
		"engine.word.three_plus_story":     "3+ story",
		"engine.word.split_level":          "split-level",
		"engine.word.frame":                "frame",
		"engine.word.masonry":              "masonry",
		"engine.word.frame_and_masonry":    "frame and masonry",
		"engine.word.stucco":               "stucco",
		"engine.word.full_basement":        "full basement",
		"engine.word.partial_basement":     "partial basement",
		"engine.word.slab":                 "slab",
		"engine.word.crawl_space":          "crawl space",
		// A basement's type before its finish: "full, finished".
		"engine.word.full":            "full",
		"engine.word.partial":         "partial",
		"engine.word.basement_finish": "{type}, {finish}",
		"engine.word.finished":        "finished",
		"engine.word.unfinished":      "unfinished",
		"engine.word.apartment":       "apartment",
		// Central air on record.
		"engine.word.yes": "yes",
		"engine.word.no":  "no",
		// No garage, or no fireplace.
		"engine.word.none": "none",
		// A garage's size: "2-car", "1.5-car".
		"engine.word.cars": "{n}-car",

		// ---- How a similar home differs from yours: short phrases joined with
		// " · ". In "{theirs} vs {yours}" the similar home comes first.
		"engine.diff.under_tenth_mile":      "under 0.1 mi away",
		"engine.diff.miles":                 "{miles} mi away",
		"engine.diff.vs":                    "{theirs} vs {yours}",
		"engine.diff.vs_finish":             "{theirs} basement vs {yours}",
		"engine.diff.class":                 "class {theirs} vs {yours}",
		"engine.diff.house_type":            "a different house type",
		"engine.diff.larger":                "{pct} larger",
		"engine.diff.smaller":               "{pct} smaller",
		"engine.diff.built_later#one":       "built {n} year later",
		"engine.diff.built_later#other":     "built {n} years later",
		"engine.diff.built_earlier#one":     "built {n} year earlier",
		"engine.diff.built_earlier#other":   "built {n} years earlier",
		"engine.diff.full_bath_more#one":    "{n} more full bath",
		"engine.diff.full_bath_more#other":  "{n} more full baths",
		"engine.diff.full_bath_fewer#one":   "{n} fewer full bath",
		"engine.diff.full_bath_fewer#other": "{n} fewer full baths",
		"engine.diff.half_bath_more#one":    "{n} more half bath",
		"engine.diff.half_bath_more#other":  "{n} more half baths",
		"engine.diff.half_bath_fewer#one":   "{n} fewer half bath",
		"engine.diff.half_bath_fewer#other": "{n} fewer half baths",
		"engine.diff.air_vs_none":           "central air vs none",
		"engine.diff.no_air_vs_air":         "no central air vs central air",
		"engine.diff.no_fireplace":          "no fireplace",
		"engine.diff.fireplaces#one":        "{n} fireplace",
		"engine.diff.fireplaces#other":      "{n} fireplaces",
		// {size} is engine.word.cars.
		"engine.diff.garage":    "{size} garage",
		"engine.diff.no_garage": "no garage",
		"engine.diff.none":      "No differences in the recorded features we compare",

		// ---- Why a property can't be compared: the heading or text of the
		// details page and step 1. "Assessor" and "Township Assessor" are
		// office names ({valuer}).
		"engine.unsupported.condo":           "We can't check condos yet.",
		"engine.unsupported.two_to_six_flat": "We can't check 2–6 flats yet.",
		"engine.unsupported.no_type":         "The county has no property type on record for this PIN, so there's nothing to compare it with.",
		"engine.unsupported.exempt":          "This property is tax-exempt, so there's nothing to compare.",
		"engine.unsupported.not_home":        "This isn't a home, so we can't compare it with homes. We check single-family homes and townhomes.",
		"engine.unsupported.other_kind":      "We check single-family homes and townhomes, not this kind of property.",
		"engine.unsupported.townhouse":       "We can't check townhouses yet.",
		"engine.unsupported.lake_multi":      "We can't check two-flats and other buildings with more than one home yet.",
		"engine.unsupported.lake_x":          "We check single-family homes. In the county's records, most homes of this house type are condos, townhouses or buildings with more than one home, so we can't compare it yet.",
		"engine.unsupported.lake_not_home":   "This isn't a home, so we can't compare it with homes. We check single-family homes.",
		"engine.unsupported.lake_no_type":    "The county has no house type on record for this PIN, so there's nothing to compare it with.",
		// Lake homes held from the comparison (comps.lakeHold): a township
		// whose size records are out of date, a size too small to be one, and
		// a home rebuilt since the county's size records stopped.
		"engine.unsupported.lake_cuba":         "We can't compare homes in {township} Township yet. We compare homes by their size in Lake County's GIS parcel records, and the county's size records for {township} haven't been updated since the township assessor stopped reporting to the county in 2019. When we checked 20 {township} homes against the township assessor's own records in December 2026, the county's size was smaller for 4.",
		"engine.unsupported.lake_small_sqft":   "We can't compare this home. The county's record gives it {sf} sq ft of living space, under the {min} sq ft we need to compare a home. Please verify your home's details with the {valuer}.",
		"engine.unsupported.lake_rebuilt_none": "We can't compare this home. The county has no building value on record for it in {since}, and has one in {year}. {township} Township's assessor stopped sending home records to the county in 2019, so the size on record may be out of date.",
		"engine.unsupported.lake_rebuilt_low":  "We can't compare this home. Its building value in {since} was under a fifth of its {year} value. {township} Township's assessor stopped sending home records to the county in 2019, so the size on record may be out of date.",
		"engine.unsupported.no_chars":          "No building characteristics on record for this PIN.",
		"engine.unsupported.multi_card":        "This property has more than one building on record. We can't check those yet.",
		"engine.unsupported.no_sqft":           "No building square footage on record for this PIN. Please verify your home's details with the {valuer}.",
		"engine.unsupported.no_av":             "No assessed value on record for tax year {year}.",
		"engine.unsupported.no_split":          "The {valuer}'s tax year {year} record for this PIN doesn't split the assessed value into building and land, so the building can't be compared with similar homes.",
		"engine.unsupported.no_nbhd":           "No {valuer} neighborhood on record for this PIN.",
		"engine.valuer.assessor":               "Assessor",
		"engine.valuer.township_assessor":      "Township Assessor",

		// ---- The homeowner exemption on one year's tax bill. {eav} is dollars
		// of equalized assessed value; {rate} is a percent with up to three
		// decimals, before the percent sign; {tax} is dollars and cents;
		// {source} is a dataset's name ("PTAXSIM 2025.0.0").
		"engine.exemption.on":      "Homeowner exemption of {eav} in equalized assessed value (EAV) on the {year} bill.",
		"engine.exemption.off":     "No homeowner exemption on the {year} bill. If this was your main home on January 1, {year}, you can apply for it through the Assessor's Certificate of Error process.",
		"engine.exemption.tax":     "At this property's {year} tax rate of {rate}%, the usual {eav} exemption comes to {tax} of tax.",
		"engine.exemption.not_yet": "{year} bills aren't in {source} yet.",
		"engine.exemption.no_bill": "No residential tax bill on record for this PIN for {year}.",
		// Why only the homeowner exemption is shown.
		"engine.exemptions.note": "Bills can also carry senior, disability and veterans exemptions. We don't show those for any home, because they'd reveal a household's age, disability or military service. If a bill missed one you qualified for, the Certificate of Error process covers the same tax years.",
		// Who each exemption the page never shows per home is for. The names
		// are the Assessor's.
		"engine.exemptions.senior.name":        "Senior exemption",
		"engine.exemptions.senior.who":         "homeowners 65 or older during the tax year, living in the home as their main residence.",
		"engine.exemptions.senior_freeze.name": "Senior freeze",
		"engine.exemptions.senior_freeze.who":  "seniors with household income under the Assessor's limit. It can hold the home's taxable value at an earlier year's level, and you renew it each year.",
		"engine.exemptions.disability.name":    "Persons with disabilities",
		"engine.exemptions.disability.who":     "homeowners with a disability, shown with documents such as a disability benefits award.",
		"engine.exemptions.veterans.name":      "Veterans with disabilities",
		"engine.exemptions.veterans.who":       "veterans with a service-connected disability certified by the U.S. Department of Veterans Affairs.",
		"engine.exemptions.returning.name":     "Returning veterans",
		"engine.exemptions.returning.who":      "veterans back from active duty in an armed conflict, for the year they return.",

		// ---- "What the Assessor has on file": each row's name, and the
		// record and the typical value next to it.
		"engine.onfile.label.bldg_sf":   "Building size",
		"engine.onfile.label.land_sf":   "Land size",
		"engine.onfile.label.rooms":     "Rooms",
		"engine.onfile.label.beds":      "Bedrooms",
		"engine.onfile.label.baths":     "Baths",
		"engine.onfile.label.bsmt":      "Basement",
		"engine.onfile.label.bsmt_fin":  "Basement finish",
		"engine.onfile.label.garage":    "Garage",
		"engine.onfile.label.air":       "Central air",
		"engine.onfile.label.frpl":      "Fireplaces",
		"engine.onfile.label.yrblt":     "Year built",
		"engine.onfile.sqft":            "{n} sq ft",
		"engine.onfile.baths_full":      "{full} full",
		"engine.onfile.baths_full_half": "{full} full, {half} half",
		"engine.onfile.no_basement":     "No basement",
		// Which homes the typical value comes from. {layout} is
		// engine.compared.layout; {m} of {n} homes have the typical value.
		"engine.compared.layout#one":           "in the neighborhood with {rooms} rooms and {n} bedroom",
		"engine.compared.layout#other":         "in the neighborhood with {rooms} rooms and {n} bedrooms",
		"engine.compared.rooms_unknown":        "rooms not on record",
		"engine.compared.no_other_home":        "no other home {layout}",
		"engine.compared.none_similar":         "no similar home has it on record",
		"engine.compared.only_similar#one":     "only {n} similar home has it on record",
		"engine.compared.only_similar#other":   "only {n} similar homes have it on record",
		"engine.compared.only_layout#one":      "only {n} home {layout} has it on record",
		"engine.compared.only_layout#other":    "only {n} homes {layout} have it on record",
		"engine.compared.median_similar#one":   "median of {n} similar home",
		"engine.compared.median_similar#other": "median of {n} similar homes",
		"engine.compared.median_layout#one":    "median of {n} home {layout}",
		"engine.compared.median_layout#other":  "median of {n} homes {layout}",
		"engine.compared.of_similar#one":       "{m} of {n} similar home",
		"engine.compared.of_similar#other":     "{m} of {n} similar homes",
		"engine.compared.of_layout#one":        "{m} of {n} home {layout}",
		"engine.compared.of_layout#other":      "{m} of {n} homes {layout}",

		// ---- Every Cook (and Lake) report's last line.
		"engine.disclaimer":      "This compares assessed values (AV) from public Assessor data. It isn't an appraisal, and it doesn't estimate what any home would sell for.",
		"engine.lake_disclaimer": "This compares assessed values (AV) from public Lake County data. It isn't an appraisal, and it doesn't estimate what any home would sell for.",
	})
}
