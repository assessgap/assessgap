# Test data

Two things live here: a frozen slice of real county data (`fixture/`) and the golden outputs computed from it (`golden/`). Together they make every homeowner-facing number reviewable: if a change moves a number, a file under `golden/` changes in the same pull request.

## `fixture/`: frozen county data

One CSV page per ingested dataset, with only the columns `build.sql` reads (`ingest.Columns`). Tests build it into SQLite with the same code as a real build (`ingest.Load`, then `ingest.Build`) through `internal/fixture`, so CI runs every test that needs a database, and the fixture exercises `build.sql` too.

| | |
|---|---|
| Neighborhoods | Assessor neighborhoods **27080** (Oak Park Township; 2026 values certified), **39082** (Worth Township; certified) and **71280** (Jefferson Township, Chicago; 2026 values mailed, not yet certified) |
| Rows | every row, in every dataset, for every PIN whose parcel or assessed-value record is in those neighborhoods: 3,851 parcels, 19,251 assessed values (2022–2026), 6,054 characteristic cards, 7,702 addresses, 1,510 sales, 604 condo cards, 3,416 Board of Review appeals (2021–2025), 3,181 Assessor appeals; and from PTAXSIM, 16,972 residential tax-bill rows (2021–2025) with the tax rates of the 75 tax-code-years they use and the five equalizers |
| Size | 5.2 MB of plain, diffable CSV |
| Taken from | a full local build (`assessgap db sync`) whose downloads were made on 2026-11-24. Rebuilt on 2026-11-25 from the same download to add the assessed values' building and land columns (`*_bldg`, `*_land`); no existing value changed. The `ptaxsim_*` pages were added on 2026-11-28 from PTAXSIM 2025.0.0 (downloaded that day), with `-only`, so no other page changed |
| Why these three | three townships with different AV stages (mailed vs certified), all three class groups, condos, two-flats, multi-building parcels, commercial and exempt parcels, and real Board of Review appeal history (288 to 977 appeals per neighborhood in 2023–2025) |

**Provenance.** Everything here is public data from the Cook County open data portal ([datacatalog.cookcountyil.gov](https://datacatalog.cookcountyil.gov/)), published by the Cook County Assessor's Office and the Board of Review:

| Directory | Dataset |
|---|---|
| `parcel_universe` | Assessor - Parcel Universe (Current) (`pabr-t5kh`) |
| `addresses` | Assessor - Parcel Addresses (`3723-97qp`) |
| `assessed_values` | Assessor - Assessed Values (`uzyt-m557`) |
| `sales` | Assessor - Parcel Sales (`wvhk-k5uv`) |
| `res_chars` | Assessor - Residential Single and Multi-Family Improvement Characteristics (`x54s-btds`) |
| `condo_chars` | Assessor - Residential Condominium Unit Characteristics (`3r7i-mrz4`) |
| `bor_appeals` | Board of Review Appeal Decision History (`7pny-nedm`) |
| `ccao_appeals` | Assessor - Appeals (`y282-6ig3`) |
| `ptaxsim_pin`, `ptaxsim_tax_code`, `ptaxsim_eq_factor`, `ptaxsim_source` | Not the portal: the Assessor's [PTAXSIM](https://github.com/ccao-data/ptaxsim) database, version 2025.0.0 (`pin`, `tax_code`, `eq_factor` and `metadata`). `ptaxsim_source.pin_rows` is the fixture's own row count, so the build's drift check holds on the fixture |

**Terms.** The portal's dataset metadata names no licence (`license: null` for these datasets when checked on 2026-11-25); the data is published for public use under the portal's terms of use. Cite "Cook County Assessor's Office / Cook County Board of Review, via the Cook County open data portal". The PTAXSIM rows: the package is AGPL-3.0 and the database has no separate licence; cite "Cook County Assessor's Office, PTAXSIM". They are public-record facts (the Clerk's and Treasurer's per-PIN values, exemptions and rates); see [docs/dev/2026-11-28-exemptions.md](../docs/dev/2026-11-28-exemptions.md#license-and-attribution).

**Nothing personal.** The fixture holds parcel records only: PINs, property addresses, classes, assessed values, building characteristics, recorded sale prices, appeal outcomes and the homeowner exemption on each tax bill. The senior, senior freeze, disabled persons and veterans exemptions are never copied from PTAXSIM, here or into any database. It has no owner or taxpayer names. The one column that names people, the Assessor appeals' `agent_name` (attorneys and agents), is replaced with `AGENT` by the builder; nothing reads it. It has no mailing addresses: the addresses page's `mail_address_full` and `mail_address_city_name` are empty, except where a condo owner's mailing address is the property's own street and city plus a unit (`address.MailUnit`), where the builder writes the property street, `UNIT` and that unit, which builds the same `parcel.unit` (14 condos). The addresses page was rewritten on 2026-12-11 with `-only addresses` to add those two columns; its other columns are byte-for-byte as before.

**Rebuild** (deliberately; the fixture never changes when the county's data does):

```sh
go run ./tools/fixture -src path/to/full/cook.db -ptaxsim path/to/raw-ptaxsim.db -out testdata/fixture -nbhd 27080,39082,71280
go test ./internal/golden ./internal/web -run Golden -update
```

`-ptaxsim` names any database that `assessgap db ptaxsim` loaded (it needs only the `raw_ptaxsim_*` tables), and `-only ptaxsim_pin,ptaxsim_tax_code,ptaxsim_eq_factor,ptaxsim_source` rewrites just those pages. The builder opens the sources read-only and writes rows sorted by every column, so the same source gives byte-identical files. A rebuild **must** update the goldens in the same pull request, and the description must say why the data changed.

To poke at the fixture by hand, build it into a scratch database (any `data-*/` directory is git-ignored):

```sh
go run ./cmd/assessgap db load -raw testdata/fixture -db data-fixture/cook.db
go run ./cmd/assessgap db build -db data-fixture/cook.db
go run ./cmd/assessgap check -db data-fixture/cook.db 13331030130000
```

## `lake/fixture/`: Lake County's frozen data

Lake County, Illinois is county 2, built hidden behind a switch ([docs/design/multi-county.md](../docs/design/multi-county.md)). Its fixture has the same shape as Cook's: one CSV page per raw table, built into a database by the same code as a real build (`lakeingest.Load`, then `lakeingest.Build`) through `internal/fixture` (`fixture.OpenLake`).

| | |
|---|---|
| Neighborhoods | GIS neighborhoods **9457100** (Antioch Township, which reports characteristics to the county; the Data Extract has a style for each home) and **1504250** (Ela Township, one of the six that stopped reporting in 2019; characteristics from GIS only) |
| Rows | every land-use-40 parcel in those neighborhoods: 185 GIS rows (154 homes the engine compares, the rest condos, townhouses and homes without a house type), 176 Data Extract rows, the fetch record (`lake_meta`: roll year 2026) and the parcels' 20 lines in the Board of Review's 2023–2025 docket books |
| Taken from | the county GIS layer `WABParcels/MapServer/12`, fetched 2026-12-09, the county-wide Data Extract (`ASMT_YEAR` 2025) and the 2023–2025 docket books, as downloaded by the maintainer |
| Why these two | one township with styles and one without; one-story and multi-story homes; out-of-scope parcels; qualified sales in 2025 |

**Nothing personal.** The GIS pages hold only the fields `lakeingest.Fields` asks for: the PIN, the property's situs address, values, characteristics, neighborhood and parcel centroid. The layer's taxpayer names and mailing addresses, legal descriptions and document numbers are never requested. The extract pages hold only `lakeingest.ExtractColumns` (the style, the pre-Board roll, final values and the last two sales with the county's qualified-sale flag); the import never reads its other 231 columns. The docket pages hold the year, township code, PIN, case number, whether an agent is listed (1/0), the appeal type, the assessed values before and after with the change, and the land use code: the parser reads the appellant and agent columns only to see whether the agent cell is filled, and keeps no names. The Data Extract file and the docket books are never committed.

**Terms.** The county's open data terms of use: "Lake County, Illinois does not hold a copyright on this data. The County hereby grants any person the right to the data for personal use or business use." Whether they cover the GIS MapServer, and not only the Hub's parcel layer, is to be confirmed before launch (docs/design/multi-county.md, open risks). Cite "Lake County, Illinois GIS and Chief County Assessment Office".

**Rebuild** from a full `lake.db` (`assessgap db lake-sync`, then `db import-lake-extract` and `db lake-build`):

```sh
go run ./tools/lakefixture -src path/to/lake.db -out testdata/lake/fixture -nbhd 9457100,1504250
go test ./internal/golden -run Lake -update
```

**Golden homes** (`golden.LakeCases`), single-family homes in Antioch's 9457100, against the neighborhood's median building AV per sq ft on the 2026 roll ($53.82):

| Case | PIN | Why |
|---|---|---|
| `lake-above` | 02-07-401-105 | 28% above the neighborhood median; a one-story home with a qualified sale on 2025-01-17. Against its 8 similar homes: 7% above |
| `lake-near` | 02-07-401-098 | at the neighborhood median; two stories. Against its 16 similar homes: 5% above |
| `lake-below` | 02-07-401-022 | 17% below the neighborhood median; one story. Against its 20 similar homes: 29% below |
| `lake-ela-appealed` | 14-04-104-011 | Ela's 1504250: a township whose characteristics come from GIS only; a 2023 Board of Review complaint on record. Against its 18 similar homes: 13% below |
| `lake-cuba` | 99-00-000-001 | synthetic: a Cuba Township home, which the engine doesn't compare. It sits in Ela's 1504250 (no real neighborhood spans townships) so the tests can show it is no one's similar home |
| `lake-rebuilt` | 99-00-000-002 | synthetic: an Ela home whose 2024 building value (the fixture's earliest year) is under a fifth of 2026's, so held as rebuilt |
| `lake-rebuilt-none` | 99-00-000-004 | synthetic: an Ela home with no value for 2024, held as rebuilt |
| `lake-small-sqft` | 99-00-000-003 | synthetic: an Ela home with a 100 sq ft record, under the 300 sq ft floor |

All four synthetic homes are near twins of `lake-ela-appealed` in 1504250, so each would be one of its similar homes if it weren't held.

**Synthetic rows.** `page-synthetic.csv` in `lake_gis/` and `lake_extract/` holds four made-up homes for the cases the engine holds out (`comps.Lake`'s hold), which a real slice small enough to commit doesn't contain. Their PINs start with 99, which no Lake parcel does, and their streets are named `FIXTURE`. `tools/lakefixture` rewrites only `page-0000.csv`, so a rebuild keeps them.

## `golden/`: expected outputs

| Directory | What | Written by |
|---|---|---|
| `check/` | `assessgap check -json` for 35 cases (exit status, stderr, and every field of the report, including the homeowner exemption on each tax bill in the Certificate of Error window) | `internal/golden` |
| `pdf/` | the evidence report's text, for 5 PINs, prepared on a fixed date | `internal/golden` |
| `web/` | the report page's formatted figures (`web.toView`) for 8 report cases, with the date-dependent filing window and the chart geometry left out; and the township pages and index for 5 cases on fixed dates | `internal/web` |
| `lake/check/` | `assessgap lake-check -json` for the Lake golden homes | `internal/golden` |
| `lake/data/` | the typed rows Lake's adapter builds for each Lake golden home: parcel, assessed values by year and stage, characteristics and qualified sales | `internal/golden` |

Structured output is flattened to one `path = value` line per field, sorted, with floats rounded to 6 decimal places, so a diff names the field that changed. On a mismatch the test prints `case (PIN): field: old → new`.

The cases are listed, with the reason each was chosen, in `internal/golden/cases.go`. They cover: well above, slightly above, in line with and below the median; above but with few comparable homes; 1 and 4 comparable homes; every search widening level; one-story, multi-story, split-level and townhome classes; ties; each data check the fixture can reach (square footage, no full baths, more bedrooms than rooms, a land rate unlike similar homes'); a big lot whose total AV per sq ft is high but whose building is assessed below the median; recorded sales; no address; an earlier certified year; a PIN whose latest value is from 2023; condo, multi-building, two-flat, exempt and class 241 parcels; an unknown PIN; and a known PIN asked for a missing year.

Edge cases real data doesn't reach cleanly (0 or 2 comparable homes, an even-count median with exact hand-worked values, zero square feet, no characteristics row, unknown year built, no building/land split or a $0 building, unknown location) are tested with hand-written homes in `internal/comps/synthetic_test.go`, not here.

**Updating.** Only after a deliberate change:

```sh
go test ./internal/golden ./internal/web -run Golden -update
git diff testdata/golden
```

The `git diff` is the review artifact. Explain every changed number in the pull request's "Numbers impact" section.
