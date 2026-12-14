# The core package: the comparison as a library

Status: design, 2026-12-13. The move follows in the PRs stacked on this one.

AssessGap is one Go binary today, and almost all of its code is under `internal/`, which Go lets nothing outside this repository import. This page splits it in two:

- **core** (`core/...`): everything that turns public county data into a comparison and an evidence report. Another app can import it.
- **the site** (`internal/...`): the website, its languages, the email signups and the `assessgap` command, built on top of core.

The goal is reuse: another app (a second AssessGap app, a tool, a test harness) can depend on the core alone and be its own standalone program, while this site stays one too. The two can read the same county database file for now. Where that stops being enough is the scaling boundary, and it is the core's line, not the site's.

The same line serves new counties ([design/multi-county.md](../design/multi-county.md)): a county is an adapter, a `comps.Scheme` and a `county.Profile`, all in core, plus its pages in the site.

This is a pure reorganization. No figure, page, PDF or CLI output changes; the goldens stay byte-identical.

## What is core and what is the site

The test for each package: does a second app that compares homes need it, and can it work without the website, the languages or the email? Decided package by package:

| Today | Goes to | Why |
|---|---|---|
| `internal/comps` | `core/comps` | The comparison engine: pool, search widening, similarity, statistics, thresholds, reasons, data checks, each county's `Scheme`. The thing being reused |
| `internal/county` | `core/county` | County registry and profiles (PIN format, stages, appeal bodies). Above `comps`. `Prefix`/`Path`/`IsCheckPath` are the county's public URL identity (`/il/cook`); they are a few lines, are used by the site's views and stay with the profile rather than splitting the registry in two |
| `internal/illinois` | `core/illinois` | The state layer, cited facts every county shares |
| `internal/bor`, `internal/assessor` | `core/bor`, `core/assessor` | Calendars, deadlines and correction routes are facts with sources, used by the evidence report's filing steps |
| `internal/search` | `core/search` | Looking up a PIN or an address in a county database |
| `internal/address` | `core/address` | Address normalization (the unit), used by the build and by search |
| `internal/format` | `core/format` | How figures read (money, percents, PINs); the evidence report and search need it. Languages other than English stay in the site (`internal/i18n`) |
| `internal/packet` | `core/packet` | The evidence report PDF and its comps grid. English only, like today |
| `internal/store` (opening SQLite, loading raw pages) | `core/store` | Opening a county database read-only with the right pragmas is the first call any app makes |
| `internal/store/app.go` (the app database) | `internal/appdb` | `app.db` holds email signups: site only. Splitting it out also drops `store`'s import of `signup` |
| `internal/ingest` (`build.sql`), `internal/refresh` | `core/ingest`, `core/refresh` | The typed schema is the contract between the data and the engine ([architecture.md](../architecture.md): "the SQL schema is the interface"). It belongs with the engine that reads it |
| `internal/lakeingest` | `core/lakeingest` | Lake County's adapter. New counties' adapters go beside it |
| `internal/live` | `core/live` | One home's data from the county API into the same schema, for the CLI's live mode |
| `internal/socrata`, `internal/arcgis` | `core/internal/socrata`, `core/internal/arcgis` | HTTP clients only the adapters use. Under `core/internal`, so they are not part of the public API |
| `internal/pdftext` | `core/pdftext` | Lake's docket-book reader; `tools/ptab` uses it too, so it can't be under `core/internal` |
| `internal/fixture` | `core/fixture` | The frozen public test databases (Cook and Lake), built through `ingest` and `lakeingest`. Public on purpose: another app's tests can run against the same fixture and the same golden PINs. Imported only from tests |
| `internal/web`, `internal/web/views` | stay | The website |
| `internal/i18n` | stays | The website's languages. The engine already hands the site language-neutral `comps.Phrase` values; translating them is the site's job |
| `internal/signup`, `internal/mail` | stay | Email signups and their sending |
| `internal/cli`, `cmd/assessgap` | stay | The command: subcommands, flags, database paths, its text output |
| `internal/golden`, `internal/e2e` | stay | The goldens are this site's outputs; the end-to-end tests run this command |
| `tools/*` | stay | Developer tools, built from this repository only |

Three things are not moved, on purpose:

- **Lake County's evidence report wording** (`web.LakePacket`, which fills a `packet.County`) stays in the site: it reuses the website's English catalog for one sentence (`lakeGridNonReporting`). Moving it means copying that sentence or moving the catalog entry, which is a wording change. A second app gets Cook's report from `packet.Render` and can render Lake's with `packet.RenderCounty` and its own `packet.County`. Revisit when an app needs Lake's PDF word for word.
- **The serving-table lists** (`web.ServingTables`, `OptionalServingTables`, `LakeServingTables`) stay in the site: they are what the website reads, including its own township and search tables.
- **The comps grid on the web page** is a templ view (`report.templ`) and stays. The grid a second app renders is the PDF's (`packet`).

## One module, public packages under `core/`

Two options:

1. **One module** (`github.com/assessgap/assessgap`), with the core's packages public under `core/`.
2. **A second module** in the repository (`core/go.mod`, module `github.com/assessgap/assessgap/core`).

**Decision: one module, now.** The deciding points:

- **A consumer's dependency set is already minimal with one module.** Go builds only the packages a program imports, and since Go 1.17 a module's `go.mod` lists only what the packages it uses need (graph pruning). A program importing `core/...` compiles and requires `github.com/dustin/go-humanize` and `modernc.org/sqlite` (and its own dependencies), nothing from templ or `golang.org/x/image`. The site's own modules don't appear in its `go.mod` or `go.sum` (`examples/consumer`'s show it). Two costs remain: it downloads this repository's source zip (about 22 MB unpacked, mostly dated run logs in `docs/dev` and `testdata/`; the core's code is 0.5 MB), and the site's `go.mod` sets minimum versions for modules both use (`golang.org/x/sys`, through SQLite). A test (`TestCoreDependencies`, below) keeps it that way.
- **A second module breaks `go install …@latest`.** The README tells people to `go install github.com/assessgap/assessgap/cmd/assessgap@latest`. With a nested module, the root `go.mod` needs either a `replace ./core` (and `go install pkg@version` refuses any module with a `replace`) or a published `core` version required before every change can use it, which splits one atomic change into two releases and lets the CLI that people install build against a different core from the one CI tested.
- **Versioning stays one line.** One tag series for the repository. A consumer pins a tag or a commit (`go get github.com/assessgap/assessgap@<commit>`), and its `go.sum` makes that exact.
- **It can still be split later without changing an import path.** The packages' paths (`github.com/assessgap/assessgap/core/comps`) are exactly the paths a future `core/go.mod` would give them, so no Go file changes. The split itself then costs what this decision avoids now: the root module must require a published core version (tag `core/vX.Y.Z` first, then release the site against it), and a consumer must move to the core module and to a root version without `core/` at the same time, or Go reports the packages as ambiguous. Worth it if the site's dependencies or download ever weigh on a consumer, or the core needs a release cycle of its own.

What enforces the line, so it doesn't erode:

- `cmd/assessgap/imports_test.go` keeps one allow-list for every package in the repository, core and site. No core package may import a site package (`internal/...`), and the allow-list fails on any new edge.
- A new check in the same test: a core package may import only the standard library, other core packages and the two modules above (`TestCoreDependencies`).
- `examples/consumer` is a separate module that imports only `core/...` (through a `replace` to this checkout) and runs in `scripts/check.sh`. It builds the fixture database, compares a golden home and renders its evidence report, and fails if any of it needs the site. Being a separate module, it can't reach `internal/` even by accident: Go refuses the import.

## The API a second app calls

Everything exported under `core/` is importable, but only the calls below are the supported entry points. The rest is exported because the site and the tools use it across packages; it can change with any PR.

| Step | Call |
|---|---|
| Pick a county | `county.Cook`, `county.Lake`, `county.Counties`; `Profile.Scheme` is its comparison, `Profile.PIN` its PIN format (`Parse`, `Format`, `Valid`) |
| Open its database (read-only) | `store.OpenReadOnly(path)` (or `OpenReadOnlySmall` for a small server) |
| Find a home | `search.ParsePIN(q)` (Cook), `Profile.PIN.Parse(q)`, `search.Find(ctx, db, q)` for an address |
| Compare | `comps.NewFor(db, profile.Scheme).Report(ctx, pin, year)` (year 0: the latest); `comps.New(db)` is Cook |
| Similar homes and their statistics | `Report.Comps`, `Report.Evidence`, `Report.Stats`, `Report.Search`; `packet.Closest(r)` for the most similar |
| Thresholds | `comps.InLine`, `comps.AboveMedian`, `Stats.TooFewToCompare`, `Stats.StatesReduction`, `comps.CurrentThresholds`; never literals |
| Evidence report and its grid | `packet.Available(r)`, then `packet.Render(w, r, generated)` (Cook) or `packet.RenderCounty(w, r, generated, c)`; `packet.Text`/`TextCounty` give its text. The site renders Cook's with `packet.RenderFor(w, r, generated, packet.Owner{…})`: the homeowner's answers from the guided check, and `Owner.BoardChecked`, the day the site last checked the Board's calendar (its `schedule-checked` file). Another app supplies its own, or gets `bor.ScheduleAsOf` on page 3 |
| Filing windows | Cook: `bor.StatusOf`, `assessor.StatusOf`. Lake: `county.LakeWindowOf`, `county.LakePosted` (the posted dates in `county.LakeWindows`) |
| Tests | `fixture.Open(tb)`, `fixture.OpenLake(tb)` (or `Path`/`LakePath`) with the golden PINs in `testdata/golden`. The fixture finds `testdata/` from its source file's path, so its tests can't run under `-trimpath` |
| Building a database | Cook: `ingest.Select` (or `ingest.Datasets`), `ingest.Fetch(ctx, ingest.NewClient(…), …)`, `ingest.Load`, then optionally `ingest.ImportPTAXSIM` (without it the exemption tables are empty), then `ingest.Build`. Lake: `lakeingest.Load` + `lakeingest.Build`. The CLI's `db` commands wrap these. The Socrata types they pass around are under `core/internal`, so another app can pass them along but not name them |
| Which data and which core | `store.ReadBuildInfo(ctx, db)`: the database's build record (below); `core.Version()`: the core this program was built from. The site answers both at `/version` |
| Which tables the comparison needs | `comps.Tables(profile.Scheme)` |

Exported but shaped by the site, so not entry points: `comps.Phrase` and the `Kind…` constants (the engine's sentences as message keys, which the site's catalog in `internal/i18n` translates; `Report.Reasons` has the English), `packet.Owner` and `packet.RecordDetails` (the guided check's answers, keyed as the website's links carry them), `county.Slug` and `county.LakeTownship` (township names in URLs), and `Profile.Prefix`, `Profile.Path` and `county.IsCheckPath`.

Unexported, and staying so: the SQL the engine runs (`homeColumns`, the pool and widening queries), the similarity weights' internals, the PDF writer (`packet`'s `doc`/`pager`), the HTTP clients (`core/internal`). Wording a homeowner reads in the report (`Report.Reasons`, the PDF's sentences) is output, not API: it follows [writing.md](../writing.md) and can change, with a golden diff.

**The database is the other half of the contract.** The engine reads the typed tables `core/ingest/build.sql` (and Lake's `lake.sql`) create. An app reading a database built by the site must run a core from the same commit as the build, or one where `core/ingest` and `core/lakeingest` haven't changed since: the tables are shaped by their SQL and by the Go that fills some of them (condos' units, the columns kept). Today the site builds the database and the deploy ships it; a second app on the same server should pin the commit the deploy runs. A schema version stamp in the database, which the engine checks on open, would make a mismatch an error instead of a wrong number; it is a follow-up, not part of this move, because it changes the database. The database the deploy ships holds only the tables the website reads (`web.ServingTables`, a site list), and `comps.Tables(scheme)`, the tables the comparison reads, is always among them (`web.ServingTables` adds any it doesn't list), so the site can't stop shipping one a second app on that file needs. `TestTables` holds `comps.Tables` to the engine's queries both ways on each county's fixture.

**Build records.** Every county database records its build in a one-row `build_info` table that `ingest.Build` and `lakeingest.Build` write last (`store.StampBuild`) and `store.ReadBuildInfo` reads: a random build ID (new for every build, so two files with the same ID are copies of one build), the county's key (`il/cook`, `il/lake`: `Profile.Key()`), the assessment table's first and last year, the build time (UTC), and the core that ran the build step (`core.Info`: tree, module version, commit and whether the checkout had uncommitted changes; fetch and load may have run under another). The table ships inside the serving database (`web.OptionalServingTables`, `LakeOptionalServingTables`; optional, so a file built before builds recorded one still serves). A database without one gives `store.ErrNoBuildInfo`. The fixture's are fixed (ID `fixture-cook`/`fixture-lake`, built 2026-01-01, core tree `fixture`) so that nothing built from it changes with the time or the code of the build.

**The core's identity.** `core.Version().Tree` is `sha256:` and the SHA-256 of the core's sources, the Go and SQL files under `core/` except tests, `testdata` and names starting with `.` or `_`. The `core` package embeds those files and hashes them once, on first use. Two programs with the same tree were built from the same core source, however they were built, and a change outside `core/` doesn't change it. It doesn't cover the Go toolchain or the dependencies' versions (SQLite's among them); `go.sum` pins those for a build from this repository. It is the value to compare. The alternatives were weaker. The VCS revision Go stamps (`debug.ReadBuildInfo`) is missing from `go run`, `go test`, `-buildvcs=false` and source-archive builds. It names the whole repository, so a docs-only commit changes it although the core didn't. And it is the consuming app's revision when the core is a dependency. The module version is empty under a `replace` directive. A generated hash file would conflict in every pair of core PRs. The embedded sources cost about 0.7 MB of binary, read once. `core.Info` still carries the module version and revision for people to read. A clean checkout (no uncommitted changes) reproduces the tree:

```sh
git ls-files core | grep -E '\.(go|sql)$' | grep -Ev '(^|/)[._]|/testdata/|_test\.go$' | LC_ALL=C sort | xargs shasum -a 256 | shasum -a 256
```

`TestTreeIsDisk` checks the embedded files are the ones on disk and that `core/` holds no other kind of source (say, data a package embeds) the tree would miss; `TestTreeHash` pins the format. The `core` package embeds the test files too (embed can't leave them out), so editing any file under `core/` rebuilds the packages that import `core` (`store` and everything above it), and reruns their tests.

**Versions.** The core is `v0`: no compatibility promise yet. A PR that changes or removes one of the entry points above says so under "Risk and rollback", so a consumer pinning a commit knows what to look at when it moves. Tagging `v1` (or splitting `core/go.mod` and tagging `core/v1.0.0`) is the owner's call when a second app depends on it.

## How the move is staged

Each PR moves packages with `git mv`, rewrites import paths and references in docs and scripts, and changes nothing else. Every layer passes `scripts/check.sh` with no golden diff.

1. This design.
2. The leaves: `illinois`, `bor`, `assessor`, `format`, `address`, `pdftext`. The import rule learns the `core/` prefix and `TestCoreDependencies`.
3. The engine and read side: `comps`, `county`, `search`, `packet`. Their production code imports only core packages already; their tests still use the site's fixture until the next step.
4. The data side: `store` (its app database split out into `internal/appdb`), `ingest`, `lakeingest`, `refresh`, `live`, `fixture`, and `socrata`, `arcgis` into `core/internal`. These two go last because Go lets only packages under `core/` import `core/internal/...`, so they move with their last importer (`live`).
5. `examples/consumer`, its step in `scripts/check.sh`, and the architecture page rewritten around the line.

Each layer is checked by byte-comparing pages and evidence PDFs for the golden PINs, Cook and Lake, languages off and on, against a server built from `main`.
