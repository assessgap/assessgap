# Design: a second county (Lake County, IL)

Written 2026-12-09, for the Lake County build approved that day. Lake is county 2, so this follows the rule of three: split Cook into a core plus a Cook profile while adding Lake, and generalize only what Lake proves is shared. A third county is where the framework should settle; nothing here is meant to be final for it.

**The invariant:** Cook doesn't change. Cook's goldens, smoke output, URLs, titles and figures stay byte-identical through every step of the Lake build. A Cook golden diff is a bug until proven otherwise.

## What a county is made of

| Layer | Where | Cook | Lake |
|---|---|---|---|
| State facts (deadline day counts, PTAB, the Property Tax Code) | `internal/illinois` | `bor.PTABDays` reads it | the Board deadline rule, PTAB, the one-third level of assessment |
| The comparison's half of the profile | `comps.Scheme` | `comps.Cook`: the engine's rules as they were | `comps.Lake` (layer 3) |
| The rest of the profile: name, PIN format, stages, appeal bodies, calendar | `county.Profile` | `county.Cook` | `county.Lake` (layers 3–4) |
| The data adapter | `internal/ingest` (Socrata) | unchanged | `internal/lakeingest` (layer 2): ArcGIS REST, the optional Data Extract, the docket books |
| Pages | `internal/web` | unchanged | `/lake/...` pages behind one switch (layer 4) |

Dependencies: `illinois` is a leaf, and `bor` may import it. `county` imports `comps` and `illinois`; `web` imports `county`. Later layers add only the edges they use (`cli` and `packet` to `county`, `county` to `bor` for Lake's window states), each in `cmd/assessgap/imports_test.go`, which enforces the graph.

**Profiles are Go, not config files.** `docs/expansion-principles.md` says "profiles in config". Here a profile is a Go value (`county.Cook`, `comps.Cook`): each has functions (the class scheme, the unsupported wording) as well as data, the compiler and the goldens check every use, and with two counties a file format would be a framework built ahead of need. Revisit at county 3.

### The county profile

Split in two, because the engine (`comps`) must stay a leaf that every surface and tool can use:

- **`comps.Scheme`**, what the comparison needs:
  - the class scheme: which classes are compared (`InScope`, and the same filter as SQL), the widening group of a home (`Group`), and how a search step and a class difference are worded;
  - the assessment stage a report compares (`Stage`: the one it uses when the year has it, else the other; Cook certified, else mailed; Lake the Board's final value, else the township assessor's roll, with a pre-Board copy for the backtest);
  - the search rules (`Params`), including Lake's distance cap;
  - the tiers (`Tiers`): the two cut points (strong and possible), the least similar homes a strong tier needs (`Params.MinComps`), and the quoted rates (nil for a county without its own published backtest). Cook's rates are by Cook's five groups (`comps.Group`); a county whose backtest buckets homes differently adds its own shape when it has rates to quote, not before;
  - the comparison methods and extras the county's data supports: the record checks against peers, exemptions (Cook's PTAXSIM), neighborhood Board outcomes and recorded sales. Lake's recent qualified sale is added in layer 3;
  - the words that name who sets values ("Assessor", "Township Assessor"), the disclaimer and the land note.
- **`county.Profile`**, what the pages and the procedure need: ID, name, URL prefix, PIN format (`PINFormat`: dash groups, and Cook's short form), the assessment stages and who sets each, the appeal bodies in order, the calendar's source and the sources pages cite.

`comps.New(db)` is still Cook; `comps.NewFor(db, scheme)` is any county. Every Cook surface keeps calling what it called before, so its output can't change.

### The Illinois state layer

What the Property Tax Code sets for every county, cited once in `internal/illinois`:
- PTAB appeals are due within 30 days of the Board's written decision (35 ILCS 200/16-160). Cook's `bor.PTABDays` now reads it.
- Outside Cook, a Board of Review complaint is due within 30 days of the township's publication (35 ILCS 200/16-55).
- Outside Cook, the level of assessment is 33⅓% of fair cash value (35 ILCS 200/9-145).

Lake's profile quotes its own Board's rules for how it applies these, with the rules' page numbers.

## Decisions

### 1. One database per county, not a county column

`cook.db` stays as it is; Lake gets `lake.db`, filled by Lake's adapter into the same core tables (`parcel`, `assessment`, `res_char`, `sale`, `bor_appeal`).

- **Memory on the 1 GB server.** SQLite's memory is per connection and grows with the pages a request touches, not with the file's size (`store.OpenReadOnly`: a 32 MB page cache per connection, the rest left to the OS file cache through mmap). A second file means a second pool of connections, so Lake's is smaller (`store.OpenReadOnlySmall`: at most 2 open, 1 idle), and Lake's heavy routes share Cook's limiter (`newBusy(4)` in `web/server.go`), so the two counties together never run more than 4 heavy requests. Worst case: Cook's 8 connections and Lake's 2 at 32 MB each, about 320 MB of page cache, against Cook's 256 MB today; idle, 3 connections, about 96 MB. Measured in layer 2: Lake's serving tables (`parcel`, `assessment`, `res_char`, `sale`, `lake_meta`, with their indexes) are a 111 MB file, 25 MB gzipped, for 222,546 parcels and three roll years; the server's memory with both loaded is in `docs/dev/2026-12-09-lake.md`. A county column wouldn't slow Cook's indexed lookups much (they go by PIN and by year and neighborhood), but it would add a county key to every primary key and query.
- **The sync-data table list (#153).** Cook's `web.ServingTables` doesn't change. Lake has its own short list (`web.LakeServingTables`, `assessgap db serving-tables -county lake`) and ships as its own file. Turning Lake on in production (2026-12-10, [the checklist](../dev/lake-launch-checklist.md)): `sync-data.sh lake` (or `all`, one restart) ships Lake's file; `/etc/assessgap/lake.env` with `ASSESSGAP_LAKE_DB` is the switch, read by both units; a missing or incomplete Lake file leaves Lake off and makes `/healthz` answer 503 with a `lake:` line, so Cook never goes down for it; `ops/refresh-lake.sh` rebuilds `lake.db` from the GIS layer and the imported extracts, for the weekly refresh in the operations repo.
- **Refresh.** The two counties refresh from different sources on different schedules: Cook weekly from Socrata, Lake from the county's GIS service plus a Data Extract and docket books downloaded by hand once a year. Separate files let `db validate` compare each county's snapshot with its own last one, and a failed Lake refresh can't hold back Cook's.
- **Backups.** County databases are rebuilt from public data and aren't backed up; `backup-app.sh` backs up `app.db` (signups), which stays one shared file. No change.
- **What a column would have bought:** cross-county queries. Nothing needs one: a home is in one county, and every comparison stays inside one county and year.
- **The seam already fits.** The engine reads one `*sql.DB`; the typed schema is the interface (`docs/architecture.md`). A Lake engine is `comps.NewFor(lakeDB, comps.Lake)`.

### 2. URLs: every county under `/<state>/<county>`, routed by prefix

Moved on 2026-12-12 ([county-urls.md](../dev/county-urls.md)): "every county behaves the same". Before, Cook's pages were at the root and Lake's under `/lake`; every old URL answers one 301 to its new home.
- Cook's pages are under `/il/cook`: `/il/cook/check/<14 digits>`, `/il/cook/townships/<slug>`, the deadlines, guides and `/il/cook/data`. Site-wide pages (`/`, `/search`, `/how-it-works`, `/methodology`, About, Terms, Privacy) stay at the root.
- Lake's pages are under `/il/lake`: `/il/lake` (search), `/il/lake/check/<10 digits>` and its steps and PDF, `/il/lake/townships` and `/il/lake/townships/<slug>`.
- `county.Profile.Prefix` and `Path` build every county URL; `web`'s registry (`servedCounty`) adds each county's routes under its prefix.
- **Prefix, not PIN shape.** Routing `/check/<pin>` by length would be ambiguous: Cook's search used to read a 10-digit PIN as a Cook parcel without its unit (`search.ParsePIN` adds `0000`). So `/il/cook/check/<10 digits>` stays a 404, and a Lake PIN is only ever looked up under `/il/lake`.
- **The shared search box (decided 2026-12-10).** Lake PINs start with the same digits as Cook's (01 to 33), so a Lake owner who typed their 10-digit PIN into Cook's search landed on a stranger's Cook home ending in 0000. Now the website never reads 10 digits as a Cook parcel: Cook's search (the box, its dropdown and the townships search) and `/il/cook/check/<10 digits>` say "That isn't a full Cook County PIN" and that a Cook PIN has 14 digits, and with Lake on, when the 10 digits are a Lake home, "That looks like a Lake County PIN" with a link to its Lake check. A Cook owner who types only the first 10 digits of their PIN is asked for all 14, the cost of never showing anyone a stranger's home. The CLI still reads the short form (`county.Cook.PIN.ShortSuffix`); it prints the address it found. Lake's search sends a 14-digit PIN to Cook.
- **One search box for every public county (2026-12-12, [county-urls.md](../dev/county-urls.md)).** With `-lake-public` (default off) the site-wide search covers Lake too: `search.Find` runs in each county's database, a 10-digit PIN is looked up only in Lake and a 14-digit one only in Cook, and the lists merge with homes whose street is what was typed first, each county's own order kept. Each row names its county after its city, so the same address in both counties (Barrington, Palatine) is two rows told apart; one match in all counties together still opens its check. Lake's own box (`/il/lake/search`) stays Lake's alone. `web`'s registry marks each county enabled and public.
- **Township names collide.** Cook has a township named Lake (`/il/cook/townships/lake`). Each county's townships are under its own prefix, so the names never meet.

### 3. One switch, off by default

Lake is on only when the server is started with a Lake database: `assessgap serve -lake data/lake.db` (or `ASSESSGAP_LAKE_DB`). Without it:
- every `/il/lake` route, and the old `/lake` ones, answers the site's 404;
- Lake is in no sitemap, header, footer, search suggestion or link;
- the server never opens a Lake file.

With it on, Lake's pages are still `noindex` and out of the sitemap until the maintainer launches them; launch is a separate change. `scripts/smoke.sh` checks Lake only when asked to (`SMOKE_LAKE=1`, against a server started with `-lake` on the Lake fixture), and checks that `/il/lake` is a 404 otherwise. Lake's pages share Cook's limiter for heavy requests, and their paths' PINs are masked in the request log like Cook's. Lake's pages have their own frame (`views.LakeLayout`, 2026-12-10): the brand leads to `/il/lake`, the menu has Lake's check and townships, and the footer names Lake's offices in the disclaimer and Lake's data and rules as sources. A 404 under `/il/lake` is Lake's while Lake is on and the site's own while it is off. Cook's frame is `Layout`, unchanged: both render through one `frame`, and Cook's pages were checked byte for byte against the build before.

### 4. Addresses: the situs address, for search and display only

The county GIS layer has the property's situs address. Lake uses it the way Cook uses its property addresses: to find a home by address and to name it on its pages. The layer's taxpayer name and mailing address, legal description and document numbers are never requested (the fetcher asks for a fixed field list); the Data Extract's personal columns are dropped as the file is read, before anything is stored.

### 5. The rule of three: what is generalized, and what isn't

Generalized now, because Lake needs it:
- **the class scheme** (`comps.Scheme`): Cook's classes and groups as they were; Lake's GIS house type, grouped one-story vs other. The spike compared on the extract's style where it had one and the house type elsewhere; Lake uses the house type everywhere, so the build doesn't depend on the extract and every neighborhood uses one code. The cost: house types are finer than styles, so fewer homes find 8 at the strictest step (the spike: 80.9% from GIS alone, against 85.1%), and the search widens a little more often. The adapter writes its scope decision into the class: a style or a house type that isn't a single-family home becomes a word the engine reads as out of scope, so `InScope` stays a function of the class;
- **the PIN format** (`county.PINFormat`): Cook 2-2-3-3-4 with its 10-digit short form; Lake 2-2-3-3;
- **the assessment stages** (`comps.Stage`, `county.Stage`): Cook mailed → certified → Board; Lake township assessor's roll → Board final;
- **the comparison-method switch** (`comps.Scheme`'s flags and `Tiers`): Cook's rates and peer checks on; for Lake, no rates, no peer checks, the recent-sale fact on.

Not generalized (Cook-only code that Lake doesn't use, left where it is):
- `internal/bor` and `internal/assessor`: Cook's Board groups and Assessor calendar. Lake's 18 township windows are a small table in `county.Lake`; a common calendar type can wait for county 3.
- `internal/live`, `internal/search`'s address spellings, the guides, `/data`, the neighborhood pages and the emails' wording.
- Cook's guided check (`web/flow.go`) and evidence report steps. Lake gets its own short path (layer 4) built from the shared `ui.templ` components, because Lake's procedure differs at almost every step (no Assessor stage, Smartfile, the township grid).

## Open risks, and when each is settled

From the spike's risks:
- **Where GIS gets characteristics for the 6 non-reporting townships** (36% of homes), and how current they are: unknown. Before launch, spot-check a few parcels by hand against the township assessors' own records (a browser, never a scraper), or ask the county's GIS office.
- **The terms for the MapServer.** The county's Hub terms grant reuse; whether they cover this service isn't confirmed. Confirm before launch (an email to GIS); the build can go ahead.
- **One neighborhood source.** GIS and the extract disagree on the neighborhood for 27.5% of Warren's homes. Lake uses GIS's (`nghbr_num`), because GIS is the primary source and the one every home has.
- **2027 is a reassessment year.** Values, and maybe neighborhood codes, change. Re-run the coverage checks (`db lake-validate` does part of it) as soon as GIS shows the 2027 roll.
- **Lake's tiers** were set from the 2023–25 backtest on 2026-12-10 ([methodology](../methodology.md#lake-county-illinois-hidden-until-launch)). The six non-reporting townships were scored on today's GIS records, so the sq ft question above also bears on them.

## Lake's data, in short

From `claude-directed-app/docs/research/2026-12-lake-spike.md` (2026-12-08), which has the measurements:

- **Primary source:** the county GIS layer `WABParcels/MapServer/12`, live and free: building and land AV for two roll years, above-grade living sq ft (the Board's AGLA), year built, stories, house type, baths, lot size, neighborhood, parcel centroid (in degrees), the last two sales. It also covers the 6 townships whose assessors stopped reporting characteristics to the county in 2019.
- **Years:** GIS `_taxyr` is the prior year's final values (after the Board); `_assyr` is the current roll. On 2026-12-08 that was 2025 final and the 2026 roll.
- **Optional enrichment:** the county Data Extract (downloaded by hand once a year, behind Cloudflare) adds the style, the qualified-sale flag and the pre-Board values (for the backtest). The build works without it.
- **Board outcomes:** the docket books (PDF, by hand) give one line per PIN: case, appeal type, agent present, AV before and after. Stored without names, shown nowhere (layer 5).

## Lake's comparison, in short (layer 3)

- Building AV per sq ft of above-grade living area against similar homes in the same GIS neighborhood, the Board's own key metric (2026 Rules, p. 9).
- Neighborhoods can be large (15% of homes are in one with more than 500), so every search step but the last admits only homes within a distance cap.
- **Tiers are Lake's own.** Cook's rank score didn't predict Lake outcomes (AUC 0.49 in the spike); gaps of 10% or more did. `assessgap lake-backtest` on the Board's 2023, 2024 and 2025 complaints confirmed the 10% cut in every year (2026-12-10), so the tiers are no longer provisional; [methodology](../methodology.md#lake-county-illinois-hidden-until-launch) has the evidence.
- **No Cook rates for Lake, ever.** `comps.Lake` has no rates; a Lake report quotes none.
- **A recent qualified sale** (where the Data Extract is loaded) is stated as a fact: the price, the date and that the county marks it qualified, with the Board's rule on sales (2026 Rules, p. 6). No arithmetic is done with it. The one-third level of assessment is stated once, with its source, where the page explains how Lake assesses, never beside the sale: the 2026 roll carries 2023 values forward with township multipliers, so a third of a recent price isn't what the roll means to state, and putting the two side by side reads as a market-value verdict. The maintainer signs off on this wording.

## Layers of the build

1. This design, `comps.Scheme`, `county.Profile` and `internal/illinois`, with Cook running through them unchanged.
2. Lake data: the GIS fetcher, the optional extract import, `db build` and validation for Lake, a small fixture and 3 golden homes.
3. Lake's comparison: `comps.Lake`, its tiers (provisional until the 2026-12-10 backtest), the recent-sale fact, the backtest command.
4. Lake pages behind the switch: the guided check, a township page pattern, the evidence report.
5. Lake Board outcomes: the docket parser (`db import-lake-docket`, through `internal/pdftext`) into `bor_appeal`, data only: year, PIN, case, appeal type, agent listed or not, AV before, change and after, land use. It reproduces the spike's line counts for 2023–2025 exactly (36,508 lines; 0 that don't add up) and feeds `lake-backtest`; a Lake outcomes table needs the maintainer's approval.
