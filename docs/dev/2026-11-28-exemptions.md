# 2026-11-28: the missed-exemption check

Roadmap item 1 ([roadmap.md](../roadmap.md#1-missed-exemption-check)): show, for each tax year the Assessor's Certificate of Error process covers, whether a homeowner exemption was on the property's tax bill. An AI agent (Claude) did this work unattended; a person should check everything under [What to check by hand](#what-to-check-by-hand).

This file is the data spike (step 1) and the report for the stack.

## Data: PTAXSIM 2025.0.0

| | |
|---|---|
| What | The Assessor's open-source tax-bill database: one SQLite file. The `ptaxsim` R package reads it |
| Downloaded | 2026-11-28, from `https://ccao-data-public-us-east-1.s3.amazonaws.com/ptaxsim/ptaxsim-2025.0.0.db.bz2` (the link in the README at github.com/ccao-data/ptaxsim, default branch `master`) |
| File | 1,094,287,508 bytes compressed (S3 `Last-Modified` 2026-11-10), 9,993,310,208 bytes after `bzip2 -dk` |
| `metadata` table | `db_version` 2025.0.0, `created_at` 2026-11-10 17:18:26, `data_year_min` 2006, `data_year_max` 2025, author Kyra Sturgill (Assessor's office), source URLs for the file and the package |
| Tables | `pin`, `tax_code`, `eq_factor`, `agency`, `agency_info`, `agency_fund*`, `cpi`, `tif*`, `pin_tif_distribution`, `pin_geometry*`, `metadata` |

### License and attribution

- **The package** (the repository) is AGPL-3.0 (`LICENSE`, and `License: AGPL-3 + file LICENSE` in `DESCRIPTION`). `CITATION.cff` asks to cite it as "Cook County Assessor's Office, PTAXSIM".
- **The database** has no separate license. The README's disclaimer says the package and database "are for educational purposes only", are released "without any representations or warranties", that results "are not official, as they are hypothetical, and should not be relied upon for any business or commercial purpose", and that the Assessor "expressly disclaims any liability". It restricts nothing about copying or redistribution.
- **What the rows are.** The `pin` table is built from the Clerk's and Treasurer's records (`CLERKVALUES` and `TAXBILLAMOUNTS`): per-PIN tax code, assessed values, exemption amounts and the bill total. These are public records, and the same per-PIN facts are printed on every public tax bill. The Assessor has also published per-PIN residential exemption amounts on the county's open data portal before (`a536-gjbq`, archived).

**Decision: redistributing the derived per-PIN rows is allowed.** Under either reading it is clear:
1. if the database is public-record data with no license, nothing restricts copying it (and per-PIN facts aren't copyrightable);
2. if the AGPL covers the database too, the AGPL grants the right to copy and distribute it. Our use is "aggregation" (section 5): a few columns copied into a separate SQLite table and into test CSVs, alongside MIT code that doesn't link or modify PTAXSIM. We publish all our source anyway, which satisfies the AGPL's network clause even if it applied.

What we owe: attribution and the disclaimer's spirit. The report section and the methodology name PTAXSIM and the Assessor's office, link the repository, say the figures come from it and aren't official, and give the bill year. `testdata/fixture/ptaxsim_*` carry the same attribution in `testdata/README.md`.

### What we use

`pin` (primary key `year, pin`), one row per PIN per tax year:

| Column | Type | Meaning | We keep |
|---|---|---|---|
| `year` | int | tax year (the bill is paid the next year) | yes |
| `pin` | varchar(14) | PIN | yes |
| `class` | varchar(3) | the Clerk's class for that year | filter only (`2%`) |
| `tax_code_num` | varchar(5) | tax code: the set of taxing districts, joins `tax_code` | yes |
| `tax_bill_total` | double | the Treasurer's bill total | no (used only in the checks below) |
| `av_mailed`, `av_certified`, `av_board`, `av_clerk` | int | AV at each stage | `av_clerk` only (the value the bill used) |
| `exe_homeowner` | int | homeowner (general homestead) exemption, in EAV | yes |
| `exe_senior`, `exe_freeze`, `exe_disabled`, `exe_vet_returning`, `exe_vet_dis_lt50`, `exe_vet_dis_50_69`, `exe_vet_dis_ge70`, `exe_vet_dis_100`, `exe_wwii` | int | senior, senior freeze, persons with disabilities and veterans exemptions | **never copied** (see [Privacy](#privacy-sensitive-exemptions-are-never-copied)) |
| `exe_longtime_homeowner`, `exe_abate` | int | longtime homeowner exemption; abatements | not copied (version 1 is the homeowner exemption only) |

`tax_code` (primary key `year, agency_num, tax_code_num`): one row per taxing district in a tax code. `tax_code_rate` is the composite rate in percent (the sum of `agency_rate` over the code's districts), repeated on every row. We keep `year, tax_code_num, tax_code_rate`, one row per code. 2021–2023 rates have 3 decimals, as the Clerk publishes them; 2024 and 2025 have 6.

`eq_factor` (primary key `year`): `eq_factor_tentative` and `eq_factor_final`, the state equalizer. Bills use the final one: 3.0027 (2021), 2.9237 (2022), 3.0163 (2023), 3.0355 (2024), 3.03 (2025).

**Joins.** `pin.year = eq_factor.year`; `pin.year = tax_code.year AND pin.tax_code_num = tax_code.tax_code_num`. EAV = round(`av_clerk` × `eq_factor_final`). The bill is (EAV − all exemptions) × `tax_code_rate` / 100, and 0 when EAV − exemptions is under $150 (PTAXSIM's `tax_bill()` in `R/tax_bill.R`; class 239 farmland is taxed on AV and isn't residential).

**Years.** 2006–2025. A tax year's bills are paid the following year, so 2025 is the bill paid in 2026, and the database updates once a year after bills go out.

### The dollar figure, and a correction to the roadmap

The roadmap says the dollar effect is "the exemption amount times the equalizer times that tax code's rate". **That would be about three times too high.** The homeowner exemption is already an amount of *equalized* assessed value: it comes off EAV, after the equalizer. PTAXSIM's own code does exactly this (`tax_amt_exe := exe_total * agency_tax_rate`, with no equalizer), and the reconstruction below matches the Treasurer's bills only that way. So the figure is the exemption EAV × the tax code's rate.

For a year with no exemption on the bill, there is no amount for that PIN to multiply. What the data does give is the amount on other bills: in every year 2021–2025 the most common homeowner exemption was $10,000 of EAV (for example 962,727 PINs in 2025), then $5,000 (22,676), with about 37,000 other partial amounts and a few hundred above $10,000. So the report states a computation, not a claim about the home: "At this tax code's 2023 rate of 6.999%, $10,000 of EAV, the homeowner exemption on most bills that year, is $699.90 of tax." It is exact arithmetic on a published rate, and it is shown only when the home's EAV is at least that amount plus $150, so a full exemption could have come off the bill.

### Self-consistency checks

**Bills rebuilt from PTAXSIM's tables.** For 20 random fixture-area PINs with a 2025 bill (seed 20261128), every year 2021–2025 (100 PIN-years), (round(`av_clerk` × `eq_factor_final`) − all exemptions) × `tax_code_rate` / 100 against `tax_bill_total`:

- all 100 within $1, median difference $0.00, largest $0.07 (2024–2025 rows, where the rates have more decimals than the bill used);
- it holds for homes with no exemption, the homeowner exemption alone, and the homeowner exemption plus another (EAV − $18,000);
- countywide, class 2xx PINs with a bill: 99.9% within $1 in both 2022 (1,554,019 bills) and 2025 (1,562,147).

So `exe_homeowner`, `av_clerk`, the equalizer and the tax code rate are the numbers the Treasurer billed.

**Share of class 2xx PINs with a homeowner exemption** (PTAXSIM `pin`):

| Tax year | Class 2xx PINs | All 2xx | Condos (299) | Supported houses |
|---|--:|--:|--:|--:|
| 2010 | 1,580,283 | 62.4% | 48.3% | 74.9% |
| 2021 | 1,585,852 | 64.9% | 46.3% | 79.4% |
| 2022 | 1,586,938 | 63.7% | 44.3% | 78.5% |
| 2023 | 1,586,893 | 63.0% | 43.6% | 77.9% |
| 2024 | 1,587,722 | 63.3% | 43.3% | 78.4% |
| 2025 | 1,587,840 | 63.0% | 42.7% | 78.1% |

Stable from year to year, lower for condos (more of them are rented), and about four in five for houses. The Assessor publishes no current aggregate on the open data portal. The only one is archived: "Homeowner Exemptions, by Town Number/Township - 2010" (`p7tk-4qhq`). Its counts are **not** exemption counts: for every residential class they equal PTAXSIM's number of 2010 parcels in that class exactly (class 203: 350,880 and 350,880; 211: 156,513 and 156,513; 212: 14,028 and 14,028), with condos the one exception (380,629 against 452,528 parcels). It can't check exemption shares, so I didn't use it.

## The Certificate of Error window

One fetch of https://www.cookcountyassessoril.gov/certificates-error on 2026-11-28. The eligibility sentence reads:

> If a homeowner was eligible for a homestead exemption in tax years **2025, 2024, 2023**, and **2022** and the exemption was not applied to the paid property tax bill, a refund can be obtained through the Certificate of Error process.

The same page lists the exemptions covered (homeowner, senior, senior freeze, persons with disabilities, veterans with disabilities, returning veterans), says that applications can be denied, that documents must show the home "was the primary place of residence as of January 1" of the year, and that on approval "the Treasurer's Office issues a refund check".

**The window differs from the brief.** The brief and the roadmap say 2021–2025. The sentence says 2022–2025. The page's online-application buttons still read "Apply online for tax years 2023 through 2021", which looks like a label left from last year. I used the eligibility sentence, **2022–2025**, because a year the report lists as covered must be covered. It is one constant with its source and check date (`comps.CertificateOfError`), and the slim table keeps 2021 too, so widening it is a one-line change if the Assessor confirms 2021.

## Size on the server

A scratch copy of the slim tables (class 2xx PINs, tax years 2021–2025), measured with `dbstat` after `VACUUM`:

| Table | Rows | Size |
|---|--:|--:|
| `exemption` (PIN, year, tax code, AV, homeowner exemption) | 7,935,245 | 269 MB |
| `tax_rate` (year, tax code, composite rate) | 22,119 | 0.5 MB |

The tables the server serves today (`parcel`, `assessment`, `res_char`, `sale`, `nbhd_bor_stats` and their indexes) are about 2.04 GB in the full build, so the served database grows by about 13%, to about 2.3 GB. That fits the 25 GB disk, including the second copy `sync-data.sh` writes while it swaps. A report reads at most five rows by primary key, so memory doesn't change.

**Checked on a real build.** A copy of the full local database went through `db ptaxsim`, `db build` and `db validate` against the database in service: 7,935,245 exemption rows, `validation: ok`, and every existing table's row count unchanged. Before `VACUUM` the new table takes 403 MB in the build database (rows arrive out of key order); `sync-data.sh` dumps and vacuums, which gives the 269 MB above. A report for one PIN on the full database ran in under 0.1 s.

## What was built

A `gh stack`, bottom to top:

1. **`exempt-data`**: `assessgap db ptaxsim` copies the homeowner exemption, tax code and clerk AV of every class 2xx PIN from tax year 2021 on, the composite rates and the equalizers, read-only, and records the version, dates and PTAXSIM's own row count in `data_source`. `build.sql` types them into `exemption`, `tax_rate`, `tax_year` and `data_source`. The import refuses a copy whose rows or years differ from PTAXSIM's; `db validate` refuses a database whose exemption table differs from what was imported, or whose latest tax year went backwards. `ops/refresh.sh` runs the import (and stops if the PTAXSIM file is missing); `sync-data.sh` ships the new tables. The fixture gains PTAXSIM pages for its 3,852 PINs (16,972 rows), written with a new `-only` flag so no existing page changed.
2. **`exempt-engine`**: `comps.CertificateOfError` (the window, its source and check date) and `Engine.Exemptions`. `Report.Exemptions` is filled for every PIN, supported or not. A hand-checked case, synthetic edge cases, and the roadmap's phrases in the compliance test.
3. **`exempt-report`**: the "Exemptions on your tax bills" section on the report page and in the CLI, the general guidance on the other exemptions, and `docs/methodology.md`.

In the fixture, among class 2xx PINs with bills in all four years 2022–2025, 2,234 have the exemption every year and 382 lack it in some years but not all. Countywide, 702,262 of 1,602,275 residential PINs lack it in at least one of those years, 485,527 of them in all four. Most of those will be rentals, which aren't eligible: the report states the record and the rule, not a conclusion.

## Decisions

- **The window is 2022–2025, not 2021–2025.** See [above](#the-certificate-of-error-window). The Assessor's consolidated application form is named `certOfErrorAppForm_TY-2025-2021` (August 2026), so 2021 may still be accepted. I chose the sentence that describes eligibility, because listing a year as covered when it isn't would be the worse error. The data keeps 2021, so it's a one-line change.
- **The dollar line is a computation, not a claim.** It states what the most common homeowner exemption that year comes to at the tax code's rate, to the cent. It can't be the home's own exemption, because there wasn't one. It never uses the equalizer (the roadmap's formula would have been about three times too high).
- **Other exemptions never enter the database.** They aren't filtered at display time: the senior, freeze, disabled persons and veterans columns are never copied, so no bug or new surface can leak them. The dollar line ignores them too, which is why it is worded as a rate computation, not "your bill would have been".
- **Condos and other unsupported PINs get the section.** It was a small change (the section doesn't depend on the comparison), and condo owners benefit most. It shows under the "we can't check this property yet" card.
- **No PTAXSIM data means no section,** not "no exemption". That covers live mode and a server still on a database built before this change.
- **The evidence PDF is unchanged**, as the roadmap recommends: the appeal and the Certificate of Error are filed separately.
- **Brand.** No gap colors in the section. A year without the exemption gets an ink pill ("Not recorded"); a year with it, stone; a year without a bill, an outlined pill.
- **Fixture extraction.** The fixture tool gained `-ptaxsim` (a database the import loaded) and `-only` (write only the named datasets), so adding the PTAXSIM pages didn't rewrite the frozen county pages.

## What to check by hand

1. **The window.** Read the [Certificate of Error page](https://www.cookcountyassessoril.gov/certificates-error) and decide 2022–2025 or 2021–2025 (`comps.CertificateOfError`).
2. **The general guidance** in `comps.OtherExemptions`. It is written in general terms from the statutes as I understand them, not copied from the Assessor's pages, which I didn't fetch (one fetch of the Certificate of Error page only). In particular: the senior freeze description and the returning veterans "for the year they come home".
3. **The licence call** ([above](#license-and-attribution)): the database has no licence of its own; I judged redistribution of the slim rows allowed under either reading.
4. **One bill by hand.** For 13331030130000, tax year 2023, compare the Treasurer's bill (AV 17,000, EAV 51,277, rate 6.999%, $3,588.88, no homeowner exemption) with the report.
5. **The page on a phone** and with JavaScript off (it's server-rendered; the guidance is a `<details>` element). Screenshots are in the top PR.
6. **Before the first refresh after merging:** put the PTAXSIM file at `data/ptaxsim/ptaxsim.db` on the refresh machine, or `ops/refresh.sh` stops.

## Follow-ups

- **CI**: nothing is needed for the gate. Optionally, a yearly reminder (an issue template or a scheduled workflow) to re-check the window and download the new PTAXSIM after it updates; I can't change `.github/workflows/`.
- Automate the PTAXSIM download in `ops/refresh.sh` (check the README link's version monthly; download and `bzip2 -dk` when it changes) instead of doing it by hand.
- The longtime homeowner and home improvement exemptions, if they turn out not to be sensitive.
- The tax effect of an assessment reduction (methodology "Known gaps"), now that rates and equalizers are in the database. `comps/tax.go` has the formula, unused.
- A condo page (roadmap item 3) can reuse the section as it is.
- PTAXSIM rows follow each tax year's class: a PIN whose class wasn't 2xx in a year shows "no residential tax bill on record" for it. Rare, but worth a look if users report it.
