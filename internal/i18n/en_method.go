package i18n

// The /methodology page: how similar homes are picked and how the method did
// on past Board of Review appeals. Every {slot} that holds a figure gets it
// already formatted for the language (a count, a percent, a decimal such as
// the AUC "0.819"); {year} is a tax year such as 2025, {years} two tax
// years, written by method.years_and or as "2023–24".
func init() {
	add(En, Catalog{
		// The page's tab title, heading and meta description.
		"method.title": "Methodology",
		"method.h1":    "How we pick similar homes, and how the method did on past appeals",
		"method.desc":  "How AssessGap picks similar homes, and how the method did against past Board of Review decisions.",
		// {appeals}: how many appeals the test year had, "123,456".
		"method.lead": "How we pick the similar homes in your report, and how the method did on {appeals} past Board of Review appeals. We compare assessed values only. We never estimate what a home would sell for.",

		// The "On this page" links to the page's sections.
		"method.toc.compare":   "What we compare",
		"method.toc.similar":   "Picking similar homes",
		"method.toc.accuracy":  "How it did",
		"method.toc.checks":    "Please-verify checks",
		"method.toc.limits":    "Limits",
		"method.toc.reproduce": "Check it yourself",

		"method.compare.title":         "What we compare",
		"method.compare.two_parts":     "Your assessed value has two parts, the building and the land. We compare the building: its assessed value divided by its square footage, for your home and for each similar home.",
		"method.compare.why_not_total": "Why not the total? The Assessor values land separately, usually at one rate per square foot of land for the whole neighborhood. Dividing the total by the building's size would make a home on a bigger lot look over-assessed even when its building is assessed at the same rate as its neighbors'. Property Tax Appeal Board decisions compare the building part per square foot too.",
		// {tolerance}: a percent, "1%".
		"method.compare.land": "We check the land on its own. If your land is assessed at a rate per square foot more than {tolerance} away from the similar homes' median, the report asks you to verify it.",

		"method.similar.title": "How similar homes are picked",
		"method.similar.start": "We start with every home in your Assessor neighborhood, for the same tax year, that we can compare: single-family homes and townhomes with one building on the parcel, a building size on record, and an assessment split into building and land. Then we search in steps, starting narrow:",
		// The list of search steps, for screen readers.
		"method.similar.steps_label": "Search steps, narrowest first",
		// Between two search steps. {n}: the fewest similar homes a step must find.
		"method.similar.widen": "Fewer than {n} homes? Widen:",
		// A search step's heading; {n} is 1, 2, 3…
		"method.similar.step": "Step {n}",
		// {class}: method.step.same_class or same_group; {size}: "±25%"; {age}: method.step.age.
		"method.similar.step_rule":     "{class}, building size within {size}, built within {age}",
		"method.similar.never_relaxed": "Two rules are never relaxed: the same neighborhood and the same class group. When the search widens, the report says so, because the match is looser. The class groups follow the Assessor's own split:",
		// {name}: method.class_group.*; {classes}: the county's class codes, "202, 203, 204, 234".
		"method.similar.class_group": "<strong>{name}</strong>: classes {classes}",
		// {max}: how many similar homes are kept; {miles}: points per mile, "4"; {size}: method.points ("1 point").
		"method.similar.score":        "Among the homes a step finds, each gets a score for how different it is from yours (lower is more alike), and we keep the {max} most alike. Nearness counts most: {miles} points per mile apart, against {size} per 100% difference in building size from yours. When two homes score the same, the nearer one comes first.",
		"method.similar.exact_score":  "The exact score",
		"method.similar.points_added": "Points added for each difference from your home:",
		// <code> is a file name in the code; <link> opens the full rules on GitHub (keep the file name).
		"method.similar.left_out": "A home with fewer than {min} similar homes isn't compared at all: the report says there are too few. Parcels with more than one building, without a building size, or without a building and land split are left out, both as your home and as similar homes. The code is <code>internal/comps/select.go</code>; the full rules are in <link>docs/methodology.md</link>.",
		// {in_line}: a percent, "1%"; {min} and {min_evidence}: counts of homes.
		"method.similar.report_states": "The report then states the median building rate of those homes, how far yours is from it, and how many of them have a building assessed lower per square foot than yours. Any home with {min} or more similar homes gets the free evidence report, which lists the most similar of them, lower and higher. When yours is at least {in_line} above the median and at least {min_evidence} of them are assessed lower, the guided check goes on to the filing steps; otherwise the filing steps are one link away.",

		"method.accuracy.title": "How the method did on past appeals",
		"method.accuracy.ran":   "We ran the method on past Board of Review appeals for the homes it supports, using the values the Board started from, and checked it against what the Board decided: a reduction of any size, or no change.",
		// {tuning_years}: method.years_and; {year}: the test year.
		"method.accuracy.chose": "We chose the rules (the weights above, how many homes to keep, how to compare) using {tuning_appeals} appeals from {tuning_years} only. Then we tested them once on {holdout_appeals} appeals from {year}, which the choice never saw. Every {year} figure below comes from that test.",
		// {per100}: a whole number out of 100; {auc}: a decimal, "0.819".
		"method.accuracy.take_two":   "Take two {year} appeals filed by homeowners, one the Board reduced and one it didn't. The method ranked the reduced one higher {per100} times out of 100. Picking at random gets 50. (Statisticians call this the AUC: {auc}.) It describes appeals as a whole, not how any one home will do.",
		"method.accuracy.auc_detail": "The AUC in detail",
		// AUC figures are decimals ("0.819"); {low} to {high} is a 95% interval.
		"method.accuracy.auc_holdout": "Self-filed, {year} ({n} appeals with {min}+ similar homes): {rank} (95% interval {low} to {high}, resampling neighborhoods). Filed by an attorney ({att_n} appeals): {att_rank} ({att_low} to {att_high}).",
		"method.accuracy.auc_records": "Each home is scored on its {year} building record. Until December 2026 we scored every year on today's records and showed {pro_se} (self-filed) and {attorney} (attorney).",
		// Gains are signed decimals, "+0.028".
		"method.accuracy.auc_previous":   "Against the method used before November 2026, on today's records: {latest} against {previous} self-filed, a gain of {gain} (95% interval {gain_low} to {gain_high}); attorney {att_latest} against {att_previous} ({att_gain}, interval {att_gain_low} to {att_gain_high}).",
		"method.accuracy.auc_tuning":     "On the tuning years, self-filed ({n} appeals, each year on its own records): {rank}.",
		"method.accuracy.five_groups":    "Each report quotes the reduction rate for one of five groups, based on how far your building rate is from the median and how many similar homes are assessed lower. For homeowners who appealed on their own in {year}:",
		"method.accuracy.groups_caption": "Self-filed Board of Review appeals, tax year {year}, by the report's groups.",
		// Column headings of the groups table.
		"method.accuracy.col_rate":    "Your building's rate vs similar homes",
		"method.accuracy.col_appeals": "Appeals",
		"method.accuracy.col_reduced": "Got a reduction",
		// {past_results}: the site's one caveat after a past-appeal rate (a sentence).
		"method.accuracy.homes_above":   "{past_results} Homes assessed above most of their nearest similar homes got reductions far more often, in every year we tested and for both kinds of filer.",
		"method.accuracy.attorneys":     "Appeals filed by attorneys got reductions less often in every group, in the same order:",
		"method.accuracy.filer_caption": "Reduction rates by who filed, with the tuning years for comparison.",
		// Column headings of the second table; {years} is a tax year or "2023–24".
		"method.accuracy.col_group":      "Group",
		"method.accuracy.col_self_filed": "Self-filed {years}",
		"method.accuracy.col_attorney":   "Attorney {year}",
		// Under an attorney rate: how many appeals it's out of.
		"method.accuracy.of_n": "of {n}",
		// {share}: a percent; {n} of {of}: counts.
		"method.accuracy.offered": "The guided check would have gone on to the filing steps for {share} of {year} self-filed appeals ({n} of {of}).",

		"method.checks.title": "The \"please verify\" checks",
		// {tuning_rate} and {holdout_rate}: percents.
		"method.checks.lead": "Some reports ask you to verify a detail the Assessor has on file. We measured each check on self-filed appeals: the share of flagged appeals the Board reduced, divided by the share of the rest. That's the lift. A lift of 1 means no difference, and below 1 means flagged appeals were reduced less often. For reference, {tuning_rate} of all self-filed appeals were reduced in {tuning_years} and {holdout_rate} in {year}.",
		// <lift> shows a lift figure in bold; lifts are decimals ("1.23"), rates percents.
		"method.checks.lift":     "Lift <lift>{tuning_lift}</lift> in {tuning_years} ({tuning_flagged} flagged; {tuning_rate} reduced, against {tuning_other} of the rest) and <lift>{holdout_lift}</lift> in {year} ({holdout_flagged} flagged; {holdout_rate} against {holdout_other}).",
		"method.checks.too_rare": "Too rare to measure: {tuning_flagged} flagged appeals in {tuning_years} and {holdout_flagged} in {year} (we need at least {min} in each period to state a lift).",
		"method.checks.added":    "We added the last three checks (bathrooms, basement finish, central air) because flagged appeals were reduced more often in both periods, under rules we wrote down before opening the {year} results. The two older checks don't go with more reductions: building size comes out close to 1, and land rate below it (those homes are often on unusual lots). We show them anyway. A please-verify check is about whether the county's record of your home is right, not about winning an appeal.",

		"method.limits.title":     "Limits",
		"method.limits.records":   "Each year's test uses that year's building records (square footage, rooms and so on). The county can still revise a year's record later, so a correction made after an appeal may show up in it. The please-verify checks above were measured on today's records.",
		"method.limits.certified": "The test used the certified values the Board started from. Reports mostly use the values the Assessor mailed for the current year, which can change before the Board sees them.",
		"method.limits.sample":    "People who appeal usually have a reason to, so the homes behind these rates aren't a random sample of homes.",
		"method.limits.why":       "The Board doesn't record why it reduced a value. A reduction can come from something other than uniformity (a vacancy, a recent sale, a record error), and we can't separate those out.",

		"method.reproduce.title": "Check it yourself",
		// <link> opens the code on GitHub.
		"method.reproduce.open_source": "AssessGap is <link>free and open source</link>. Every figure on this page is read from these results files in the repository, and a test fails if the page and the files disagree:",
		"method.reproduce.rerun":       "To rerun the backtest, download the whole county's public data (about 45 minutes and 9 GB), then run it for each period:",
		"method.reproduce.tune":        "The please-verify tables come from the tuning tool, on the same download:",
		// Each tag opens a log on GitHub (in English).
		"method.reproduce.logs": "The county keeps updating its records, so a fresh download can differ slightly from the committed results. How the rules were chosen, every rule we tried and the ones that didn't work are in <tune>the tuning log</tune>, <retest>the retest on each year's records</retest> and <onfile>the please-verify log</onfile>.",

		// The links at the page's end.
		"method.check_my_home": "Check my home",
		"method.how_it_works":  "How it works",

		// The search steps.
		"method.step.same_class": "Same class",
		"method.step.same_group": "Same class group",
		// "built within ±15 years".
		"method.step.age#one":   "±{n} year",
		"method.step.age#other": "±{n} years",
		// A distance in the score: "1 mile".
		"method.miles#one":   "{n} mile",
		"method.miles#other": "{n} miles",
		// Points of the similarity score.
		"method.points#one":   "{n} point",
		"method.points#other": "{n} points",
		// A multiple: "1.5 times" the median.
		"method.times": "{n} times",
		// Two tax years: "2023 and 2024".
		"method.years_and": "{a} and {b}",

		// The class groups (the county's split of home classes).
		"method.class_group.one_story":   "one-story",
		"method.class_group.multi_story": "multi-story",
		"method.class_group.townhome":    "townhome",

		// The similarity score, term by term: what differs, then its points.
		// {w} is a number of points; {cap} is method.miles.
		"method.score.distance":        "Distance between the two homes",
		"method.score.distance_points": "{w} per mile, counted up to {cap} (a home with no location on record counts as {cap})",
		"method.score.size":            "Building size",
		"method.score.size_points":     "{w} per 100% difference",
		"method.score.age":             "Age",
		"method.score.age_points":      "{w} per {scale} years apart",
		"method.score.baths":           "Bathrooms",
		"method.score.baths_points":    "{w} per bathroom of difference (a half bath counts as half)",
		"method.score.lot":             "Lot size",
		"method.score.lot_points":      "{w} per 100% difference, at most {w}",
		"method.score.stories":         "Number of stories (residence type)",
		"method.score.stories_points":  "{w} if different",
		"method.score.wall":            "Exterior wall",
		"method.score.wall_points":     "{w} if different",
		"method.score.class":           "Property class, within the same group",
		"method.score.class_points":    "{w} if different",

		// Shares of similar homes, as words, used in {share} and {most} below.
		"method.share.three_quarters": "three quarters",
		"method.share.a_quarter":      "a quarter",
		"method.share.half":           "half",

		// The five groups a report quotes: how far the building rate is from
		// the median ({pct}: a percent), then how many similar homes are lower.
		"method.group.above":       "At least {pct} above the median",
		"method.group.within":      "Within {pct} of the median",
		"method.group.below":       "More than {pct} below the median",
		"method.group.share_least": "higher than at least {share} of them",
		"method.group.share_fewer": "higher than fewer than {share} of them",

		// The please-verify checks: a name, then the rule (the page adds a
		// period). {peers}: a count of homes; {most}: method.share.*.
		"method.flag.bldg_sf.name":  "Building size",
		"method.flag.bldg_sf.rule":  "Building square footage more than {times} the median of at least {peers} homes in the neighborhood with the same rooms and bedrooms, or less than that median divided by {factor}",
		"method.flag.land.name":     "Land rate",
		"method.flag.land.rule":     "Land assessed value per square foot of land more than {tolerance} from the similar homes' median",
		"method.flag.beds.name":     "Bedrooms and rooms",
		"method.flag.beds.rule":     "More bedrooms than rooms in total",
		"method.flag.fbath.name":    "Full bathrooms",
		"method.flag.fbath.rule":    "No full bathroom on record",
		"method.flag.yrblt.name":    "Year built",
		"method.flag.yrblt.rule":    "Missing or implausible",
		"method.flag.baths.name":    "Bathrooms",
		"method.flag.baths.rule":    "At least {n} more baths (a half bath counting half) than the median of at least {peers} homes in the neighborhood with the same rooms and bedrooms",
		"method.flag.bsmt_fin.name": "Basement finish",
		"method.flag.bsmt_fin.rule": "A finished basement on record, where at least {most} of at least {peers} similar homes with a basement have an unfinished one",
		"method.flag.air.name":      "Central air",
		"method.flag.air.rule":      "Central air on record, where at least {most} of at least {peers} similar homes have none",

		// What each committed results file holds (beside its file name).
		"method.source.holdout_backtest": "Tax year {year}: reduction rates by group, AUC, how often the guided check goes on to the filing steps",
		"method.source.tuning_backtest":  "Tax years {years} (the tuning years): the same tables",
		"method.source.holdout_auc":      "Tax year {year}: the AUC on that year's building records and on today's, with intervals",
		"method.source.previous_auc":     "Tax year {year}: the current method against the previous one, on today's records",
		"method.source.flags_tuning":     "Please-verify checks, tax years {years}",
		"method.source.flags_holdout":    "Please-verify checks, tax year {year}",
	})
}
