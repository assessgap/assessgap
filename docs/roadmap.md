# Roadmap

_Last updated 2026-12-06._

Paid appeal services sell exactly this work. Every item uses public data in bulk, and every one stays inside the rules in [AGENTS.md](../AGENTS.md): accurate numbers, facts only, privacy, no per-request county API calls, and the small server.

## Shipped since 2026-11-28

| What | PR | Notes |
|---|---|---|
| [Missed-exemption check](#1-missed-exemption-check) (item 1) | #23 | "Exemptions on your tax bills", from PTAXSIM, on the report and in the CLI |
| [What the county has on file](#2-what-the-county-has-on-file) (item 2), the record check | #34 | The record table, the please-verify checks and "How to correct a record" |
| Guide pages (`/guides`) and a page per Assessor neighborhood | #115 | For what homeowners search; each neighborhood page has its appeal outcomes |
| The guided check | #49, #95 | One screen per step, ending at the Board's filing steps |
| The Assessor stage: [/deadlines](../internal/web/views/deadlines.templ), calendar files, each township's Assessor window, triad and past Assessor outcomes | this stack (2026-12-06) | Facts in [assessor-filing-facts.md](assessor-filing-facts.md); no new data |

## Next

| # | Feature | Who it helps | Data | Size |
|---|---|---|---|---|
| 3 | [Condos](#3-condos-class-299) | About 457,000 condo units we turn away today | `condo_chars` (have), `bor_appeals` (refilter) | A spike, then one or two runs |
| 4 | [Two-to-six-flats and mixed use](#4-two-to-six-flats-and-mixed-use-classes-211-and-212) | Small multi-family owners we turn away today | `res_chars` (have) | One run |
| 5 | 2027 Assessor windows for the City | About half the county's homes, in the City's 2027 reassessment | the Assessor's calendar (watched daily) | One edit of `internal/assessor` per posting |

Each feature is its own branch off `main`: they don't depend on each other, so they aren't a stack. Number 4 can run alongside any other. Items 1 and 2 below are kept as the record of what was planned.

## 1. Missed-exemption check

**Why.** A missing homeowner exemption usually costs more than an over-assessment, and a homeowner can recover it for past years. The Assessor's [Certificate of Error](https://www.cookcountyassessoril.gov/certificates-error) process covers homestead exemptions not applied to tax years 2021 through 2025, and the Treasurer then refunds the money. This is a fact we can state, not a judgment call: either the exemption is on the bill or it isn't.

**What the homeowner sees.** The report gets a section, "Exemptions on your tax bills", with one row per tax year in the Certificate of Error window:
- whether a homeowner exemption was applied that year;
- for each year without one, a neutral line: "No homeowner exemption is recorded for tax year 2023. If this was your main home on January 1, 2023, the Assessor's Certificate of Error process covers missed exemptions for that year." It links to the Assessor's page;
- the dollar effect for that year, if we can compute it to the cent from published data: the exemption amount times the equalizer times that tax code's rate. Show it only if a golden and a hand-checked case cover it.

The CLI report shows the same facts.

**Sensitive exemptions stay off the page.** Senior, senior freeze, disabled persons and veterans exemptions reveal a household's age, disability or service, and anyone can open a report by typing an address. The Assessor suppresses that detail even in aggregate data. So the report never shows those exemptions for a property, whether present or absent. Instead it gives general guidance: who qualifies for each, and that the Certificate of Error process covers them too. Version 1 shows only the homeowner exemption for each property. The longtime homeowner and home improvement exemptions can come later if they turn out not to be sensitive.

**Data.** [PTAXSIM](https://github.com/ccao-data/ptaxsim) is the Assessor's open-source tax-bill database: one SQLite file on the Assessor's public S3 bucket. Version 2025.0.0 was updated 2026-11-10. Its `pin` table holds each property's exemption amounts per tax year, and other tables hold tax codes, rates and equalizers. It is a bulk download, so there's no per-request API load. The plan:
- download it on the refresh machine;
- check its license and attribution terms;
- copy only the columns we need into a slim `exemptions` table in `cook.db` (PIN, year, homeowner exemption amount, and what the dollar estimate needs);
- record the PTAXSIM version and download date in the build metadata, as we do for Socrata datasets.

It updates once a year, after bills go out, so the section says which bill year the data covers.

**Scope line.** The report states what's recorded and what the published procedure is. It never says "you're owed", "you qualify", "you're eligible for a refund" or a "chance of" anything. Add those phrases to `internal/golden/compliance_test.go`. Keep the Certificate of Error window (tax years) in code with its source link, as `internal/bor` does for the Board of Review calendar, so it's one edit each year.

**Tests.**
- Extend the fixture with PTAXSIM rows for its PINs. Include at least one PIN with a homeowner exemption every year and one missing it for some years.
- The goldens cover the section's text and any dollar figure.
- Write one hand-checked dollar case: a PIN whose bill we reconstruct by hand from PTAXSIM's own tables, with the arithmetic in a comment.
- Write a build test that fails if the slim table's row count or year range drifts from what PTAXSIM reports.

**Done when.**
- The section is on the report page, in the CLI and in the docs. `docs/methodology.md` explains it.
- `docs/data-inventory.md` lists the new source.
- The database size growth on the server is measured and stated in the PR.
- Screenshots per the visual-proof rule are in the PR.

**Open questions.**
- Should the evidence PDF stay appeal-only? Recommendation: yes, keep the exemption section off it, since the two are filed separately.
- Should we email signups when PTAXSIM shows a missing exemption? No: signups give us an email, not a PIN, and we don't want to start linking the two.

## 2. What the county has on file

**Why.** A wrong recorded square footage, bathroom count or basement is one of the most common reasons an appeal wins, and correcting a record can matter more than any comparison. Today we flag only a few obvious errors (`characteristicFlags` in `internal/comps/analyze.go`).

**What the homeowner sees.** A table, "What the Assessor has on file", always shown: building and land square feet, rooms, bedrooms, full and half baths, basement and its finish, garage, central air, fireplaces and year built. Next to each value is what's typical for similar homes in the neighborhood. The existing please-verify flags move into this table, and a few are added for values far from the neighborhood norm (baths, basement, garage). Below the table, "How to correct a record" gives the published routes: an Assessor appeal or a Board of Review appeal with evidence, and the Certificate of Error process for past years where it applies. Check each route against the agencies' own pages before writing it.

**Data.** `res_chars` is already ingested. Check which of these columns `build.sql` keeps today and add any missing ones.

**Tests.** Backtest any new flag before shipping it: in `bor_appeals`, do flagged homes get reductions more often than unflagged ones? Ship only flags that carry signal, so the table doesn't become noise. The goldens cover the table.

## 3. Condos (class 299)

**Why.** About 457,000 condo units: the largest group we turn away.

**The hard part.** [Methodology](methodology.md#which-homes-are-supported) explains it. The Assessor values a condo building, then splits the value across units by each unit's percentage of ownership. In about 95% of buildings every unit is assessed at the same rate, so a unit-to-unit comparison finds nothing. The comparison that could work is building to building: is this building assessed higher per square foot than similar condo buildings nearby (year built, number of units, size)? Square footage is thin, though: building square footage is filled for 47% of units and unit square footage for 32%.

**Plan.**
1. **Spike (no site changes).**
   - Rebuild `bor_appeals` with condos included.
   - Try two building-level metrics: AV per building square foot where it's known, and AV per unit within buildings of similar size.
   - Backtest them on 2023–24 Board of Review outcomes for class 299, then check on a 2025 holdout, as we did for houses.
   - Report the coverage (share of units we could compare) and the AUC.
2. **Decide.**
   - If the AUC is at least 0.65 on the holdout and the method covers at least 40% of units, build the comparison.
   - Otherwise, ship a facts-only condo page instead. It would show:
     - the unit's share of the building;
     - how the building's assessment changed from last year;
     - how condo appeals work (often filed for the whole building by the association);
     - the missed-exemption check from item 1, which works the same for condos.
3. **Build.** A condo report that reads like the house report but compares buildings, says so plainly, and lists the comparable buildings rather than units.

Item 1 serves condo owners before item 3 ships, so build item 1's exemption section so it doesn't depend on the comparison report.

## 4. Two-to-six-flats and mixed use (classes 211 and 212)

**Why.** These are small multi-family owners, often owner-occupied, whom we turn away today.

**Plan.**
- Add a multi-family class group to `internal/comps/scope.go`.
- Compare only within it, never against single-family homes.
- Match on apartment count (`char_apts`) as well as size and age.
- Start with 211, and with 212 only where there are no commercial units (`char_ncu` = 0), since a commercial unit changes how the property is valued.

**Tests.** A backtest on class 211 outcomes, as for houses, plus synthetic engine cases for the new group. Ship each class only if its backtest separates reductions from no-change about as well as it does for houses. Otherwise say why in the PR and stop.
