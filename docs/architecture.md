# Architecture

AssessGap is one Go binary (`assessgap`) with subcommands, plus a few developer tools. It reads public Cook County data into SQLite, compares a home with similar homes, and shows the result three ways: the website, the evidence report PDF and the CLI. The code is in two halves: the **core** (`core/...`), everything that turns county data into a comparison and an evidence report, which other apps can import; and the **site** (`internal/...`, `cmd/assessgap`), the website, its languages, the email signups and the command, built on the core ([dev/core-package.md](dev/core-package.md)). This page is the map. [AGENTS.md](../AGENTS.md) has the rules, [methodology.md](methodology.md) the comparison method, and [data-inventory.md](data-inventory.md) the datasets and columns.

## Data flow

```
Cook County open data (Socrata)          PTAXSIM (the Assessor's tax-bill SQLite file)
   │  socrata: paged CSV downloads, retries    │  ingest.ImportPTAXSIM: a few columns, read-only
   ▼                                           ▼
raw_<dataset> tables ── store.LoadRaw     raw_ptaxsim_* tables
   │  ingest.Build runs build.sql
   ▼
typed tables: parcel, assessment, res_char, sale, bor_appeal, nbhd_bor_stats,
              exemption, tax_rate, tax_year, data_source, …   (cook.db)
              (res_char_year, every year's characteristics, is for the
              backtest only and isn't shipped to the server)
   │  comps.Engine.Report(pin, year): pool → widening search → similarity → stats → reasons
   ▼
comps.Report  ──►  web (the guided check and the full report, via web/views)
              ──►  packet (evidence report PDF)
              ──►  cli (check text, check -json)
```

- **Full build** (`assessgap db sync`, or `fetch`, `load`, `build`): every dataset goes to `data/raw/`, then `cook.db`. PTAXSIM is downloaded by hand once a year (about 10 GB; [data-inventory.md](data-inventory.md#ptaxsim-the-assessors-ptaxsim-tax-bill-database-not-socrata)), and `assessgap db ptaxsim` copies it in before `build`. A build without it (live mode, the synthetic test builder) gets empty exemption tables. `refresh` takes a snapshot of the old and new databases and refuses a new one that shrank or lost data (`db validate`), and `db finalize` makes it ready to serve. `ops/refresh.sh` runs those steps, and `ops/deploy/sync-data.sh` ships the served tables to the server.
- **Live mode** (`check -live`, `report -live`): `live.Fetcher` downloads only one home's neighborhood, loads it with the same `store.LoadRaw` and `ingest.Build` into an in-memory SQLite database, and runs the same `comps.Engine` on it. `assessgap live-eval` checks that both paths give identical reports.
- **The website** opens `cook.db` read-only and never calls the county API. Email signups go to a separate `app.db`.

**The data seam is the typed schema in `build.sql`, read through `*sql.DB`.** The report code (`comps`) doesn't know whether the database came from a full build, live mode, the test fixture or the synthetic test builder. So there is no Go "data source" interface: the SQL schema is the interface, and a new source only has to fill the same tables.

## Packages

### The core (`core/`)

Importable by any Go program; [dev/core-package.md](dev/core-package.md) lists the calls another app makes. It imports nothing from the site.

| Layer | Package | Job |
|---|---|---|
| Identity | `core` | The core's own version (`core.Version`): a hash of its embedded sources, so a program and a database build can name the core they ran ([dev/core-package.md](dev/core-package.md)) |
| Engine and facts | `core/comps` | The comparison: types (`types.go`), loading (`load.go`), selection (`select.go`), statistics and reasons (`analyze.go`), wording of differences (`describe.go`), scope (`scope.go`) |
| | `core/county` | Each county's profile: name, PIN format, stages, appeal bodies, calendar source, and its comparison scheme (`comps.Scheme`). [design/multi-county.md](design/multi-county.md) |
| | `core/illinois` | The state layer: what the Property Tax Code sets for every county (PTAB's 30 days, the Board deadline, the level of assessment), cited once |
| | `core/bor` | Cook's Board of Review calendar and filing facts, township names, Chicago time |
| | `core/assessor` | Assessor appeal windows and reassessment triads (sources in `docs/assessor-filing-facts.md`) |
| | `core/search` | PIN parsing, address lookup, homes first, the property type by Assessor class |
| | `core/address` | The unit in a street address: the property address's own ("... AVE 203"), or for the build a condo's from its owner's mailing address when that is the property's own street (`MailUnit`); the mailing address is never stored |
| | `core/format` | How figures and names read on every surface: money, rates, percents, the gap, baths, distance, addresses, PINs |
| Evidence report | `core/packet` | The evidence report PDF: one file per page (`summary.go`, `grid.go`, `steps.go`), the homeowner's answers as added sentences (`owner.go`), with its own minimal PDF writer (`pdf.go`) |
| Data | `core/store` | Opening SQLite (pragmas), loading raw CSV pages, and each database's build record (`build_info`: `StampBuild`, `ReadBuildInfo`) |
| | `core/ingest` | Dataset list, the columns we keep, `build.sql`, and condos' units from mailing addresses (`units.go`, after `build.sql`) |
| | `core/refresh` | Validation and finalizing of a rebuilt database |
| | `core/live` | One home's data from the API, for live mode: the fetch plan in `live.go` (`Fetch` and its three rounds), the dataset plumbing in `queries.go` |
| | `core/lakeingest` | Lake County's adapter: the GIS fetch, the optional Data Extract import (an allow-list of columns), `lake.sql` into the same typed tables, and `db lake-validate`'s checks |
| | `core/pdftext` | A small PDF reader with no dependency: each page's text (`tools/ptab`'s PTAB decisions) or where each character sits (Lake's docket books) |
| | `core/internal/socrata` | Socrata API client (only the core can import it) |
| | `core/internal/arcgis` | A public ArcGIS REST layer, page by page, only the fields asked for, with a request cap (Lake County's GIS; only the core can import it) |
| Tests | `core/fixture` | The frozen fixture databases, Cook's and Lake's, built from `testdata/` (test-only; other apps' tests may use it too) |

### The site (`internal/`, `cmd/`)

| Layer | Package | Job |
|---|---|---|
| Entry | `cmd/assessgap` | `main`: calls `cli.Main` |
| | `internal/cli` | Subcommands, flags, database paths, CLI text output, the evaluation commands (flags in `eval.go`; `backtest.go`, `sample.go`, `liveeval.go`, and the backtest's buckets in `buckets.go`) |
| Presentation | `internal/web` | HTTP server, routes, limits, the guided check (`flow.go`: `/il/cook/check/{pin}` and its screens, answers carried in the URL), the full report's view model (`/il/cook/check/{pin}/details`), the county registry and each county's routes (`counties.go`; every county under `/<state>/<county>/`, [dev/county-urls.md](dev/county-urls.md)), the 301s from pre-move URLs (`canonical.go`), the chart, township pages, signups |
| | `internal/web/views` | templ templates and the view structs they render (`types.go`) |
| | `internal/i18n` | The website's languages ([design/i18n.md](design/i18n.md)): the message catalog, plural rules, numbers and dates by language, and `Path`, the one function that puts a language in a URL. English is `format`'s output; the PDF, CLI and emails stay English |
| Signups | `internal/appdb` | Opening `app.db` (the website's own database: email signups and their send state), its schema and its migration |
| | `internal/signup` | The email signups' reads and writes in `app.db`: an address, a township and a reason, never a PIN; the outbox, the per-address guard, the counts |
| Email | `internal/mail` | The emails (`message.go`, plain text and HTML), signed link tokens (`token.go`), the Resend client (`resend.go`) and the job that sends what is due (`job.go`), run by `assessgap mail send` and by the website for a prompt confirmation |
| Tests | `internal/golden`, `internal/e2e` | The golden files, and end-to-end tests of the command run as a subprocess (test-only) |
| Tools | `tools/*` | Fixture rebuild, tuning, the methodology page's figures (`methodfigs`), share image, PR checks (not part of the binary) |
| Example | `examples/consumer` | A second app on the core alone, in its own Go module, so Go refuses any import of `internal/`. `scripts/check.sh` vets and tests it: it compares a golden home on the fixture and renders its evidence report. After a change to the root `go.mod`, run `go mod tidy` there too |

## Dependency rules

```
cmd/assessgap ─► cli ─► web ─► web/views
                  │      ├───► packet ─┐
                  ├──────┴───► mail ───┼─► county ─► comps, bor ─► illinois
                  │                    └─► comps, bor, assessor, search, format, signup   (leaves)
                  ├─► appdb ─► signup
                  ├─► live ─► ingest ─► store ─► socrata        (leaf)
                  └─► refresh ─► ingest
```

Everything right of `cli`, `web`, `web/views`, `mail`, `appdb` and `signup` is in the core.

**The core never imports the site.** A package under `core/` imports only other core packages, the standard library, `github.com/dustin/go-humanize` and `modernc.org/sqlite` (`TestCoreDependencies`), so a program built on the core needs nothing else. The HTTP clients (`socrata`, `arcgis`) are under `core/internal`, out of reach of other modules.

1. **Leaves import nothing from this module:** `comps`, `bor`, `assessor`, `search`, `address`, `format`, `socrata`, `illinois` in the core, `i18n` and `signup` in the site. The exceptions are `search`, which uses `format` for `FormatPIN` and `address` for a match's unit, and `bor`, which reads the state layer (`illinois`). `ingest`, `web` and `tools/fixture` use `address` too. `county` sits above the leaves: it imports `comps` and `illinois`. The engine must stay usable by any surface or tool, and `format` takes the engine's thresholds as arguments (`format.Gap(g, comps.InLine(g))`) rather than importing them.
2. **Presentation (`web`, `web/views`, `packet`) never imports the data side** (`store`, `ingest`, `refresh`, `live`, `socrata`). It reads a `comps.Report`, or the served tables through the `*sql.DB` it's given.
3. **The data side never imports presentation or `cli`.**
4. **Only `cli` imports `web`; only `web` imports `web/views`; only `cmd/assessgap` imports `cli`.** `web/views` imports `county` only for its pages' URLs (`Profile.Path`). `mail` imports `bor`, `county`, `format` and `signup`; `web` and `cli` use it. Only `cli` opens `app.db` (`appdb`). `fixture` and `golden` are imported only by tests; `e2e` holds only tests.
5. **`tools/*` may import only core packages** (`comps`, `ingest`, `store`, `pdftext`, `address`).
6. **County adapters are on the data side:** `lakeingest` imports `arcgis`, `pdftext`, `ingest` (for `SplitSQL`) and `store`, and nothing on the read side.
7. **`examples/consumer` imports only core packages.**

`cmd/assessgap/imports_test.go` enforces these as an allow-list per package, so a new import edge or a new package fails `go test` until the list (and this page) says so.

## Where things live

| What | Where |
|---|---|
| Core types (home, comparable, statistics, report) | `comps/types.go` |
| Comparison rules: search steps, weights, how many homes | `comps/select.go` (`DefaultParams`: steps, weights, `MinComps` 8, `MaxComps` 30) |
| Thresholds: in line (±1%), too few to compare (3), evidence counts, groups, land tolerance | `comps/analyze.go` (constants at the top). Surfaces ask `comps.InLine`, `AboveMedian`, `Stats.TooFewToCompare` and `Stats.StatesReduction`, never a literal. The backtest's buckets in `cli/buckets.go` keep their own numbers on purpose, so runs stay comparable across versions |
| The rates quoted to homeowners (backtest of 2025 decisions) | `comps/analyze.go` (`groupRates`, typed by hand) and `docs/methodology.md`. The website's pages (`/how-it-works`, `/methodology`) read every backtest figure from `web/methodology.json`, which `go run ./tools/methodfigs` generates from the committed outputs under `docs/dev`. `comps/rates_test.go` fails if the three disagree, and `tools/methodfigs`' test if the JSON is stale |
| The /methodology page's rules (search steps, weights, thresholds) | Read from `comps.DefaultParams`, `comps.CurrentThresholds` and `comps.ClassGroups` by `web/methodology.go`; it refuses to build if a rule changes that the page doesn't describe |
| Supported classes | `comps/scope.go` |
| Report text from the engine (reasons, flags, differences) | `comps/analyze.go`, `comps/describe.go` |
| What the Assessor has on file: the rows, their peers, the checks against peers and their thresholds | `comps/onfile.go` (`onFile`, `peerFlags`); backtest in `tools/tune/onfile.go` |
| The published routes to correct a record, with their check date | `bor/correct.go` (`CorrectionRoutes`; sources in `docs/bor-filing-facts.md` §9) |
| Filing windows, deadlines, portal URLs | `bor/bor.go` (one hand-edited session a year). `bor.StatusOf` decides the state and `State.Slug()` names it. Each surface words it: `web/window.go`, `cli/format.go` (`windowText`), `packet/steps.go` (`windowStep`) |
| Assessor appeal windows, triads and reassessment years | `assessor/assessor.go` (edit `Windows` when the Assessor's calendar changes). `assessor.StatusOf` decides the state |
| The "checked" date the site shows for those schedules | `ScheduleAsOf` in `bor` and `assessor`, or a later date from the optional `schedule-checked` file beside `app.db` (`web/checked.go`; who writes it is in `ops/deploy/assessgap.service`). Sitemap `lastmod`, calendar `DTSTAMP` and the CLI stay on the constants |
| The Certificate of Error window (tax years covered for missed exemptions) and its source | `comps/exempt.go` (`CertificateOfError`, one edit a year), with `Engine.Exemptions`. The report gets it for every PIN, supported or not |
| Datasets, columns kept, year floors | `ingest/ingest.go`; PTAXSIM's in `ingest/ptaxsim.go` |
| Typed schema | `ingest/build.sql` |
| SQLite pragmas | `store/open.go` |
| Website limits and timeouts | `web/server.go`, `web/limit.go`, `cli/serve.go` |
| Formatting of money, rates, percents, addresses, PINs | `core/format`. Each surface keeps only its own wording and its placeholder for an unknown value (`cli/format.go`, `web/report.go`, `packet/words.go`). `comps` keeps its own `money`/`pct`, which round slightly differently, for the reasons text |
| Database path rules (`-db`, `$ASSESSGAP_DB`, live by default) | `cli/source.go` |
| Goldens and fixture | `internal/golden/cases.go`, `testdata/` ([testdata/README.md](../testdata/README.md)) |

## How to add…

Counts are source files you edit, not counting generated files (`*_templ.go`, `app.css`) or goldens.

**A report field or data column** (say a new characteristic), about 9 files:
1. `ingest/ingest.go`: add the column to `Columns`. Live mode, the fixture tool and the synthetic builder all read this list.
2. `ingest/build.sql`: the typed table and its `INSERT … SELECT`. Inserts are positional, so keep the column at the same place in both.
3. `comps/types.go`, `comps/load.go`: the `Home` field and its JSON tag, and its place in `homeColumns` and `scanHome`. CLI JSON then has it.
4. `comps/describe.go`: in `Features` and the differences wording, if it describes the home.
5. `packet/grid.go`: a `columns` entry (widths must still add up to 720 pt).
6. `web/views/types.go`, `web/report.go` (`homeRow`), `web/views/report.templ`: the web grid.
7. Rebuild the fixture from a full database (`tools/fixture`) and update the goldens, explaining each change.

**Another email** (say "the Assessor has opened your township", once the Assessor's stage is in `core/bor` or its own package), about 4 files:
1. `mail/message.go`: a template and a `Render…` function; its golden in `mail/message_test.go`.
2. `signup/send.go`: a kind constant. `ClaimNotice` already claims one email per signup, kind and window; the window id for an Assessor stage could be `"<year>-assessor-<township>"`.
3. `mail/job.go`: in `notices`, when it is due (from the stage's dates, never guessed) and `message` to render it.
4. The site copy that promises it (`NotifyFormFor` in `web/views/pages.templ`) and Privacy. Each email kind added is one more a signup gets per window, so the "at most two" line changes with it.

**A nightly refresh:** the steps exist (`db sync`, `db validate`, `db finalize`, `ops/refresh.sh`, `ops/deploy/sync-data.sh`). What's missing is a scheduler entry and the hand-off from refresh to sync. The served tables are `web.ServingTables` (`assessgap db serving-tables`); `sync-data.sh` ships exactly those, the server checks them at startup and `/healthz` answers 503 naming any that are missing. The comparison's own tables (`comps.Tables`) are always among them. Each database carries its build record (`build_info`, shipped with the serving tables), and `/version` answers, as JSON, the core the server was built from and the build of each county database it serves.

**A page:** route in `web/server.go` for a site-wide page, or in its county's routes (`cookRoutes` in `web/counties.go`, `lakeRoutes`) under `county.X.Path(…)` for a county's page, the template in `web/views/pages.templ` (or a new `.templ`), `indexedPaths` in `web/seo.go` for the sitemap, the header or footer in `web/views/nav.go` and `nav.templ`, and `PAGES` in `ops/stats.py`.

**Another assessment stage or year:** a new year needs a new `bor` schedule. Data years roll forward on their own. A new stage (say Board of Review final values, already in `build.sql`) touches the "certified, else mailed" choice, which is each county's `comps.Scheme.Stage` (`comps/scheme.go`), and in SQL in `refresh/refresh.go` and `live/queries.go` (`subjectYear`), plus each surface's wording (`web/report.go`, `packet/summary.go`, `cli/check.go`).

**Another county:** see [design/multi-county.md](design/multi-county.md). Each county has its own database filled into the same typed tables by its own adapter, a `comps.Scheme` (class scheme, stage, tiers, which extras its data supports) and a `county.Profile` (PIN format, stages, appeal bodies, calendar). Cook's are `comps.Cook` and `county.Cook`; `comps.New(db)` is still Cook. Cook-only code that a county doesn't use stays where it is: `bor`, `assessor`, `live`, the guides and `/il/cook/data`. A county's pages are under its `Prefix` (`/il/lake`), built with `Profile.Path`, and its adapter's routes are added by `web`'s registry (`counties.go`).
