# Methodology

AssessGap compares a home's **building assessed value per square foot of building area** with similar homes nearby in the same Cook County Assessor neighborhood. That is an assessment-uniformity comparison. It does not estimate what any property would sell for, and it is not an appraisal.

All data is public, from the [Cook County open data portal](https://datacatalog.cookcountyil.gov/): parcel universe (including each parcel's location), addresses, assessed values (total, building and land), residential characteristics, sales, and Assessor and Board of Review appeal outcomes.

## Why the building, not the total

We compare the building part of your assessment, per square foot, because the Assessor values land separately at a neighborhood rate.

Every assessed value has two parts: the **building** (improvement) and the **land**. The Assessor values land at a rate per square foot of land, usually one flat rate per neighborhood. Dividing the *total* by building square feet would make a home on a bigger lot look over-assessed even when its building is assessed at the same rate as its neighbors'. That is also what professionals file: Property Tax Appeal Board decisions compare the improvement assessment per square foot of living area.

Land is checked on its own: if the subject's land AV per square foot of land differs from the similar homes' median by more than 1%, the report asks the owner to verify it.

## Which homes are supported
Classes 202–210, 234, 278 and 295 (single-family homes and townhomes). Condos (299) are not supported: a condo unit's assessed value is the building's value times the unit's percentage of ownership, so in about 95% of buildings every unit is assessed at the same rate and a unit-to-unit comparison finds nothing. Two-to-six-flats, multi-building PINs, PINs without building square footage and PINs whose record doesn't split the value into building and land (or shows a $0 building, or a split that doesn't add up to the total within $1; none did in 2026) are also unsupported, and the report says why.

## Finding similar homes
| Step | Rule |
|---|---|
| Subject value | The certified value for the year if the Assessor has certified the township, otherwise the mailed value. The building and land split comes from the same stage. The report says which. |
| Pool | Every supported single-building home with square footage, an assessed value and a building/land split (building > $0) in the same Assessor neighborhood and year. |
| Search | Same class, building size within ±25%, built within ±15 years. If that finds fewer than 8 homes, widen step by step: same class group (one-story, multi-story, townhome; never across groups), then ±35% / ±25 years, then ±50% / ±40 years. The report says how far it widened. Same neighborhood and same class group are never relaxed. |
| Distance | Straight-line (haversine) miles between the parcel centers in the parcel universe. |
| Similarity | Score = 4·min(1, miles) + 1·\|Δsqft\|/sqft + \|Δyears\|/15 + 0.5·\|Δbaths\| + 0.5·min(1, \|Δland\|/land) + 0.5 for each mismatch in residence type or exterior wall + 0.25 if the class differs. An unknown location counts as 1 mile. The 30 most similar are kept; among equally similar homes, the nearer comes first. Within the size and age bands above, nearness counts most. |
| Statistics | Median building AV per sq ft of the similar homes; the subject's gap from that median; how many of the similar homes have a building assessed lower per sq ft (strictly lower); the value at the median rate (median × the subject's building square feet + the subject's own land AV). |
| Lower-assessed homes | The most similar homes (up to 6) whose building AV per sq ft is below the subject's. They decide the tiers below and are listed by the CLI; since 2026-12-08 the website lists the evidence report's 3 most similar homes instead (#140). |
| Data checks | Building square footage far from similar neighbors, more bedrooms than rooms, zero full baths, a year built that is missing, before 1800 or after the report's tax year, a land rate more than 1% from the similar homes' median, and (since 2026-11-30) baths, a finished basement or central air recorded where most similar homes have less: shown as "Please verify" in [What the Assessor has on file](#what-the-assessor-has-on-file). |

The weights, the number of homes kept and the tiers below were chosen on 2026-11-26 with an honest time split: rules were tuned on Board of Review appeals from tax years 2023 and 2024 only, and the chosen rule was then checked once on tax year 2025, which the search never saw. A second search on 2026-12-02, with recent sales and other signals, found nothing that beat it on 2025. See [docs/dev/2026-11-26-tune.md](dev/2026-11-26-tune.md), [docs/dev/2026-12-02-tune2.md](dev/2026-12-02-tune2.md) and [Backtest](#backtest) below.

## The evidence grid
For the subject and each similar home the report shows: address and PIN, distance, class, stories, construction (exterior wall), building sq ft, year built, bedrooms and baths, basement and finish, central air, fireplaces, garage, land sq ft, building AV, land AV, total AV and building AV per sq ft. Characteristics are the Assessor's published words, reworded plainly ("Formal Rec Room" → "finished"); a bare numeric code is never shown.

**The evidence report (PDF)** shows the subject beside its 3 most similar homes, in similarity order, whether their buildings are assessed lower or higher, and then the other similar homes. Each row also gives the Assessor neighborhood and whether the home's building is assessed lower, higher or the same per sq ft as the subject's. Below the grid it states the median, the range of the 3 most similar homes and whether the subject is above, within or below that range. Since 2026-12-06 it no longer lists only lower-assessed homes: Property Tax Appeal Board decisions judge a home against the range of the comparables most like it, and both boards weigh their own comparables beside the owner's ([docs/dev/2026-12-06-ptab-backtest.md](dev/2026-12-06-ptab-backtest.md)). The website's details page lists and shades the same 3 homes, so the page, the PDF and the filing steps name the same ones (#140).

"Differences from your home" lists, for each of the 3 most similar homes on the website's details page and in the PDF, and for each lower-assessed home in the CLI, only differences in the features Property Tax Appeal Board decisions weigh when they compare homes (as reasons for less weight, or as adjustments): distance (whenever both locations are known), class, stories, construction, living area (5% or more), age (10 years or more), full and half baths, basement type and finish, central air, fireplaces and garage. It states facts only.

## What the Assessor has on file
Every supported report has a table of the characteristics the Assessor records for the home, each next to what's typical for its peers. It states the record and the peers' records; it never says a record is right or wrong. CLI JSON: `on_file`.

| Row | Typical value | Peers |
|---|---|---|
| Building size | median | same layout |
| Land size | median | similar homes |
| Rooms, bedrooms | most common | similar homes |
| Baths (full and half) | most common | same layout |
| Basement, garage, central air, fireplaces | most common | similar homes |
| Basement finish | most common | similar homes with a full or partial basement ("No basement" for a slab or crawl space) |
| Year built | median | similar homes |

- **Similar homes** are the report's own (up to 30), the ones in its grid. **Same layout** is the group the square-footage check has always used: supported single-building homes in the neighborhood and class group with the same rooms and bedrooms. Size and baths follow the layout; rooms and bedrooms can't use it, since it matches on them.
- The typical value needs at least 3 peers with the value on record; otherwise the row shows the record alone and says how many peers have it. Each row says how many peers it rests on ("median of 30 similar homes", "20 of 30 similar homes"). A median is rounded for display. Among equally common values the lower is shown (fewer baths, a smaller garage, less basement).
- **Please verify.** Every data check above is shown on its row. The three checks against peers added on 2026-11-30 need at least 10 peers:
  - **Baths:** full baths plus half a bath per half bath at least 1.5 above the same-layout median;
  - **Basement finish:** recorded as finished (a recreation room) while at least 75% of similar homes with a basement are unfinished;
  - **Central air:** recorded while at least 75% of similar homes have none.

  Each was chosen by a backtest on Board of Review decisions, tuned on tax years 2023–24 and checked once on 2025: self-filed appeals of flagged homes got a reduction more often than others (2025: 67.8% vs 60.3% for baths, 68.2% vs 60.0% for finish, 70.2% vs 60.2% for air), also within the report's groups. Rules that didn't (basement type, garage, land square footage, fireplaces, rooms, bedrooms, and every "less than peers" direction) aren't checked. The baths check is the weakest: within the report's groups it adds almost nothing. See [docs/dev/2026-11-30-onfile.md](dev/2026-11-30-onfile.md).
- **How to correct a record.** Below the table, the published routes, as each agency's own page stated them on 2026-11-30 ([bor-filing-facts.md](bor-filing-facts.md#9-correcting-a-recorded-characteristic)): the Assessor's year-round "Correct Property Characteristics" filing, a Board of Review appeal on the grounds of a factual error while the township is open, and a Certificate of Error for a bill already issued. They live in one place, `bor.CorrectionRoutes`.
- The evidence report PDF keeps its "Please verify" list and has no table: it is the appeal's evidence, not a record review.

## How we describe results
We state facts and don't tell anyone whether to appeal. Internally, a report is in one of three tiers, which only controls styling and whether the guided check goes on to the filing steps. The evidence report is offered for every home with 3 or more similar homes (`packet.Available`, since 2026-12-07, #57), because it lists the most similar homes, lower and higher:

- at least 1% above the median, and higher than at least three quarters of the similar homes, with 8 or more similar homes and at least 3 assessed lower;
- at least 1% above the median with at least 3 assessed lower;
- everything else.

Each report quotes the backtest rate for its group. The gap comes first, because every report states it, so a home the report calls in line or below the median is never quoted an above-median rate. Then the share of similar homes with a building assessed lower per sq ft (strictly lower) splits the above- and below-median groups. In the backtest, a home's rank among its similar homes separated reductions from no change better than its gap did. The rates are for each group as a whole; a home near a group's edge did a little worse or better.

## Backtest
We run the method on in-scope Board of Review appeals that ended in a decrease or no change, using the certified value the Board started from (the value at the stage appealed), and compare with the actual outcome. Win = any reduction.

**How the method was chosen (2026-11-26).** About 50 candidate rules (for example, distance and size weights, the number of homes kept, size and age bands, required matches, and how the subject is compared with the group) were scored on tax years 2023 and 2024 only (368,881 PIN-years). A rule had to do better in both years and across groups of townships. The chosen rule was then scored once on tax year 2025 (219,816 PIN-years), which the search never saw.

**Each year on its own records (since 2026-12-02).** Every figure below scores each tax year on that year's characteristic records (square footage, rooms and so on). Until 2026-12-02 every year was scored on today's (2026) records, which include corrections made after the appeals were decided. A retest that changed nothing else found that today's records made the method look slightly worse, not better ([docs/dev/2026-12-02-tune2.md](dev/2026-12-02-tune2.md)).

| Tax year 2025 (appeals with 3+ similar homes) | AUC on 2025 records [95% interval] | On today's records, as published before |
|---|--:|--:|
| Self-filed (68,092 appeals) | **0.819** [0.813, 0.824] | 0.817 |
| Attorney (150,400) | **0.780** [0.773, 0.786] | 0.777 |

AUC is the chance that a randomly chosen appeal that got a reduction ranked higher than one that didn't (0.5 = chance). Intervals come from resampling neighborhoods ([holdout.md](dev/tune-2026-12-02/holdout/holdout.md)).

Against the method used before 2026-11-26 (gap from the median, 20 homes, distance 1 per mile), both on today's records: self-filed 0.789 → 0.817, a gain of +0.028 (95% interval +0.025 to +0.030); attorney 0.751 → 0.777. On the tuning years that gain was +0.031, so nearly all of it held on unseen data ([2026-11-26 holdout](dev/tune-2026-11-26/holdout.md)). On the tuning years, each on its own records, the method scores 0.834 (self-filed, 112,030 appeals).

By the report's groups, tax year 2025 ([backtest-2025.txt](dev/tune-2026-12-02/backtest-2025.txt)):

| Building AV/sq ft vs similar homes | Self-filed: share of appeals | Got a reduction | Attorney: share | Got a reduction | Self-filed, 2023–24 |
|---|--:|--:|--:|--:|--:|
| at least 1% above the median, higher than at least ¾ of them | 19.7% | 92.3% | 17.4% | 82.3% | 93.0% |
| at least 1% above the median, higher than fewer than ¾ | 19.1% | 84.2% | 17.4% | 71.6% | 82.8% |
| within 1% of the median | 13.2% | 67.2% | 14.2% | 52.8% | 64.5% |
| more than 1% below, higher than at least ¼ | 20.8% | 51.9% | 21.7% | 40.3% | 47.5% |
| more than 1% below, higher than fewer than ¼ | 27.3% | 24.2% | 29.2% | 18.5% | 19.5% |

The 2023–24 column is the same rule on the tuning years, each on its own records ([backtest-2023-24.txt](dev/tune-2026-12-02/backtest-2023-24.txt)); 2025 ran a few points higher below the median. The two upper tiers, where the guided check goes on to the filing steps (and which alone were offered the evidence report before 2026-12-07), cover 38.7% of 2025 self-filed appeals (36.8% with the previous method), and those in the top tier got a reduction 92.3% of the time (89.2% with the previous method).

By the gap from the median, 2025, self-filed (the same comparison):

| Building AV/sq ft vs similar homes' median | Self-filed n | Got a reduction | Avg cut |
|---|--:|--:|--:|
| below −10% | 9,744 | 21.6% | 8.8% |
| −10% to −5% | 10,071 | 31.9% | 7.5% |
| −5% to 0% | 17,076 | 54.2% | 6.8% |
| 0% to 5% | 16,265 | 81.1% | 6.9% |
| 5% to 10% | 7,271 | 91.0% | 7.9% |
| 10% to 20% | 4,725 | 90.4% | 9.8% |
| 20% to 30% | 1,327 | 89.0% | 12.5% |
| 30% or more | 1,620 | 84.4% | 18.9% |

What it shows: homes assessed higher than most of their nearest similar homes got reductions far more often, in every year and for both kinds of filer. A bigger gap mostly means a bigger cut.

Caveats:
- These are outcomes for people who chose to appeal, who usually had a reason to. They are not a prediction for any one home.
- Characteristics are the appeal year's records; locations are the latest on record. The county can still revise a year's record after the appeal, and we can't see when it did. The please-verify lifts below were measured on today's records.
- For 18 of the 2025 appeals (all reductions, 6 self-filed), the county's published 2025 "certified" value already equals the Board's result. Leaving them out changes every AUC above by less than 0.0001.
- A Board decrease can come from reasons other than uniformity (vacancy, sales, errors); we don't split by reason.
- Reports mostly use mailed 2026 values; the backtest used certified values.
- The previous method's distance weight was chosen on 2024–2025 data, so in the 2025 check it had a small head start.

The website's [/methodology](https://assessgap.com/methodology) page shows these results, and the measured lift of each please-verify check ([2023–24](dev/onfile-2026-11-30/tune-2023-24.md), [2025](dev/onfile-2026-11-30/holdout-2025.md)), from `internal/web/methodology.json`. That file is generated from the committed outputs by `go run ./tools/methodfigs`, and a test fails if it goes stale.

Reproduce with `go run ./cmd/assessgap backtest -years 2025` against a full database built since 2026-12-02 (`-tsv` writes one line per appeal; `-records latest` scores on today's records, as before). It needs the build's `res_char_year` table, which keeps every year's records from 2023. The intervals come from `docs/dev/tune-2026-12-02/holdout.sh` (see the dev log).

## Exemptions on your tax bills
Every report, for any residential PIN (condos and other properties we can't compare included), has a section on the homeowner exemption. It doesn't depend on the comparison.

- **Which years.** The tax years the Assessor's [Certificate of Error](https://www.cookcountyassessoril.gov/certificates-error) process covers for a homestead exemption that wasn't applied to a bill: **2022–2025**, as the Assessor's page stated it on 2026-11-28. The window is one constant with its source (`comps.CertificateOfError`), edited when the page changes.
- **Data.** The Assessor's [PTAXSIM](https://github.com/ccao-data/ptaxsim) tax-bill database (version 2025.0.0, bills through tax year 2025), built from the Clerk's and Treasurer's records. It updates once a year after bills go out, and the section names the version and the latest bill year. PTAXSIM's figures aren't official; the tax bill is. Rebuilt from PTAXSIM's own tables, bills match the Treasurer's totals within $1 for 99.9% of residential bills ([dev log](dev/2026-11-28-exemptions.md#self-consistency-checks)).
- **Each year says one of four things:** a homeowner exemption is on the bill (with its amount); no homeowner exemption is recorded, with the Certificate of Error sentence ("If this was your main home on January 1, …"); no residential bill for the PIN is on record that year; or the year's bills aren't in PTAXSIM yet.
- **The dollar line.** For a year without a homeowner exemption, the report states a computation: the homeowner exemption on most bills that year (the most common amount in PTAXSIM, $10,000 of equalized assessed value in every year 2021–2025) times the tax code's composite rate that year. For example, at a 6.999% rate, $10,000 of EAV is $699.90 of tax. A Cook County bill is (EAV − exemptions) × the composite rate, so EAV taken off the bill lowers it by exactly that. There is no equalizer in it: the exemption is already an amount of EAV. The line is left out when the rate isn't on record or the bill's EAV is under the exemption plus $150 (below $150 of taxable EAV a bill is $0). It is not a statement that the home had the exemption coming, or that a refund is due.
- **What is never shown.** The senior, senior freeze, persons with disabilities and veterans exemptions reveal a household's age, disability or military service, and anyone can open a report by typing an address. They are never copied into our database, so no report can show them, present or absent. The section gives general guidance on who each is for and links the Assessor's pages instead. The longtime homeowner and home improvement exemptions aren't shown yet either.
- **Live mode** (`check -live`) has no PTAXSIM data and shows no exemption section. The evidence report PDF stays about the Board of Review appeal and has no exemption section: the two are filed separately.

## Known gaps
- No dollar estimate of the tax effect of an assessment reduction yet. PTAXSIM now gives the rates and equalizers it needs (2021–2025); the estimate itself isn't built.
- The comparison, the evidence report and the guided check's filing steps are for the Board of Review. For the Assessor stage (since 2026-12-06) the site shows each township's posted Assessor window, its reassessment triad and past Assessor appeal outcomes by year ([sources](assessor-filing-facts.md)), but no Assessor filing steps.
- Assessor appeal outcomes on the township pages are by assessment year for the classes we check, from `ccao_appeal`: a reduction is a certified value below the mailed one, years under 10 decided appeals are suppressed, and there is no split by who filed (the dataset's agent field is free text and mostly blank).

## Lake County, Illinois (hidden until launch)

Lake County is the second county ([design/multi-county.md](design/multi-county.md)). Everything above describes Cook. Lake differs as follows, and is `comps.Lake` in code.

- **Data.** The county GIS layer's current roll (building and land AV, above-grade living sq ft, house type, stories, year built, baths, neighborhood, parcel centroid), plus, where the county's Data Extract is loaded, the style, the pre-Board roll and qualified sales. Above-grade living area is the "AGLA" of the Board's 2026 Rules: "the key metric in these cases focuses on the building value per AGLA" (p. 9).
- **Which homes.** Single-family homes: land use 40, a GIS house type that isn't mostly condos, townhouses or multi-unit buildings, and, where the extract has a style, a single-family style. One building per parcel.
- **Homes held out because their size record can't be trusted** (`comps.Lake`'s hold, from a December 2026 spot-check of the six non-reporting townships' sizes against the township assessors' own records). A held home gets a plain reason instead of a comparison, and it is never a similar home for anyone else, so its size can't move a median.
  - **Cuba Township, every home.** The county's sizes there are a snapshot from about 2018: 4 of 20 randomly drawn Cuba homes had a county size 6–47% below the township assessor's, each one making the home look assessed higher than it is. The page says so and still gives the filing steps and dates. (Grant: 2 of 20; Ela, Libertyville, Shields and Vernon: none of 20 each.)
  - **Homes whose building value is new since the freeze, in all six townships.** A single-building home with no building value on record for the earliest year in the database (2023), or one under a fifth of the year's value, with a building value over $20,000 now. Such a value is newer than the county's size record, which can then be an earlier building's: the rule catches all 6 rebuilt homes the spot-check found with a size too small. On the 2026 roll it matches 147 homes (Cuba 15, Ela 17, Grant 31, Libertyville 32, Shields 29, Vernon 23). Most of them (98 of the 131 outside Cuba) have no 2023 record at all, which a new or renumbered parcel also gives, so the page states only what the record shows. The rule doesn't catch additions made between 2018 and 2023.
  - **A size under 300 sq ft, anywhere in Lake** (single-building homes; a parcel with more than one building isn't compared anyway). On the 2026 roll, 9 of 178,837 single-family homes with a size are under 300 sq ft (1, 1 and 100 among them); from 320 the sizes run on without a gap. A near-zero size had put one home about 5,000 times its median.
- **Finding similar homes.** The same steps, weights and counts as Cook, with three differences: the class is the GIS house type, the widened steps keep one-story homes apart from homes of more than one story, and every step but the last admits only homes within 1 mile, because some Lake neighborhoods are large.
- **Tiers, set from three years of Board outcomes.** Lake's top tier is a gap of 10% or more above the median, with at least 8 similar homes and 3 assessed lower; the next is a gap of 1% or more with 3 assessed lower. The tiers decide only styling and the wording of the link to the filing steps; every compared home gets the evidence report. They were set with `assessgap lake-backtest` on the Board's 2023, 2024 and 2025 complaints together (2026-12-10; the figures below are the 2026-12-12 rerun with the held homes above left out, which didn't change the tiers), and the cut points were chosen to be simple, the same every year, and resting on at least 50 complaints in every cell:
  - **How the backtest works.** Each year's single-PIN residential complaints (land use 40, cases with one PIN, each PIN once a year) are compared on the roll the Board heard (the township assessor's, before the Board) and on that year's characteristic records, as the Board saw the home. A complaint counts as reduced when the AV after the Board is lower. For 2024 and 2025 the roll and the records come from that year's Data Extract.
  - **2023 has no extract** (the county publishes none). Its roll is rebuilt from the 2024 extract's 2023 final values, with every home on the 2023 docket set back to the value the docket says the Board heard, its land as final (`-reconstruct`). Its characteristics are the 2024 extract's (`-records 2024`). The rebuild was tested on 2024 and 2025, where the real roll exists: it matches the real total for 99.8% or more of homes and 100% of docket homes, and the docket homes' building value for 98% or more; the tier results move by less than half a point for all complaints, and by less than a point for self-filers.
  - **The six non-reporting townships** (Cuba, Ela, Grant, Libertyville, Shields, Vernon) have no characteristics in the extract, so their homes (40–43% of the scored complaints; Cuba's are held out) are compared on today's GIS records in every year. Elsewhere the extract's records match today's GIS for about 99% of homes, so the choice of records barely moves the results (2025's top tier: 30.7% on that year's records and on today's).
  - **Held homes are left out**, as on the site: Cuba's 512, 349 and 290 complaints (2023, 2024, 2025), and 4 and 2 homes with a new building value in 2024 and 2025 (none in 2023: the rule needs a year after the earliest). No scored home's size is under 300 sq ft. Before they were (2026-12-10), the top tier's rates were 30.8%, 33.5% and 30.5%, against 19.7%, 22.6% and 23.3% for the rest.

  | Tax year | Scored | Top tier (gap ≥ 10%) | Reduced, top tier | Reduced, the rest | Self-filed, top tier | Reduced, self-filed top tier | Reduced, the other self-filed |
  |---|---|---|---|---|---|---|---|
  | 2023 (rebuilt roll, 2024 records) | 7,033 | 1,445 | 32.2% | 20.2% | 342 | 33.3% | 21.3% |
  | 2024 | 5,751 | 1,186 | 33.4% | 22.9% | 275 | 31.3% | 20.7% |
  | 2025 | 5,798 | 1,253 | 30.7% | 23.6% | 245 | 32.2% | 20.9% |

  The rate rises steadily with the gap in every year (gaps of 20% or more: 36–39%). The 15% and 20% cuts give higher rates on fewer homes, with no step that would justify picking one over 10%. Cook's share rule (above three quarters of similar homes) moved the top tier's rate by a point or less in each year, so Lake doesn't use it. Cook's rank score separates Lake's outcomes no better than the gap itself (AUC 0.49–0.56 for both). The possible tier isn't a prediction: homes 1–10% above the median were reduced 17–25% of the time, and homes at or below it 18–28%. It marks the fact that a home is above the median, the line every surface uses, as for Cook. The outputs, one file per run, are in [dev/lake-2026-12-12/](dev/lake-2026-12-12/) (before the held homes were left out: [dev/lake-2026-12-10/](dev/lake-2026-12-10/)).
- **No rates.** A Lake report quotes no reduction rate, and the site shows none of the backtest's figures. Cook's rates never apply to Lake.
- **Recent sale.** Where the extract is loaded, a Lake report states the home's latest sale the county marks qualified, if it falls in the window the Board's rule names: a sale "within twelve (12) months of the January 1" assessment date (2026 Rules, p. 6). It states the price and date only. Nothing is computed from it.
- **Record checks.** Only a year built the record can't mean. Lake's records have no room count, which Cook's size check needs, and GIS leaves bedrooms and baths blank for most homes in some townships.
