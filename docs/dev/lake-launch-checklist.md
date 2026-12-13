# Turning Lake County on, and off

The maintainer's steps. Lake County is built, merged and **off**: every `/il/lake` path (and the pre-move `/lake` ones) is the site's 404, nothing links to Lake, and no Lake email is sent. Turning it on serves Lake's pages (still `noindex` and out of the sitemap and nav: the public launch is a separate change) and lets the mail job send Lake's "dates posted" emails.

**The switch is one file on the server:** `/etc/assessgap/lake.env`, holding `ASSESSGAP_LAKE_DB=/srv/assessgap/data/lake.db`. Both units read it (`assessgap.service` and `assessgap-mail.service`, `EnvironmentFile=-/etc/assessgap/lake.env`). Without the file, Lake is off.

A broken or missing Lake file never takes Cook down: the server logs it, keeps Lake off, and `/healthz` answers 503 with a `lake:` line, so every deploy and sync health check stops on it.

## 1. Build lake.db (once; then the weekly refresh keeps it)

On the MBP, in the checkout the weekly refresh uses (its `data/` is where `ops/refresh-lake.sh` and `ops/deploy/sync-data.sh` look; run step 2 from the same checkout), at the commit production runs. If that checkout is one you don't write to by hand, build `lake.db` elsewhere and copy it into its `data/` once, or give `ops/refresh-lake.sh -data` a directory of its own. The Data Extracts and docket books are downloaded by hand from the county (behind a browser check); keep them outside the repo.

```sh
go build -o bin/ ./cmd/assessgap
bin/assessgap db lake-sync -raw data/raw-lake-$(date +%Y%m%d) -db data/lake.db     # about 225 GIS requests
bin/assessgap db import-lake-extract -db data/lake.db -file /path/to/LAKE_COUNTY_2024.xlsx
bin/assessgap db import-lake-extract -db data/lake.db -file /path/to/LAKE_COUNTY.xlsx   # 2025, the newest
bin/assessgap db import-lake-docket -db data/lake.db -year 2023 -file "/path/to/2023 BOR Docket Data.pdf"
bin/assessgap db import-lake-docket -db data/lake.db -year 2024 -file "/path/to/2024 BOR Docket Data_1.pdf"
bin/assessgap db import-lake-docket -db data/lake.db -year 2025 -file "/path/to/2025 BOR Docket Data.pdf"
bin/assessgap db lake-build -db data/lake.db
bin/assessgap db lake-validate -old data/lake.db.none -new data/lake.db               # first build: no comparison
bin/assessgap lake-check -db data/lake.db 0207401105                                  # a golden home answers
bin/assessgap db finalize -db data/lake.db
```

Expect about 222,500 parcels, 97% of homes usable, and "Data Extract 2025: … final values match GIS" near 99.8%. A fetch writes `data/raw-lake-YYYYMMDD`; to fetch again the same day (after a failure), remove that directory first.

## 2. Deploy the code and ship the file (Lake still off)

1. `ops/deploy/deploy.sh` as usual. It installs both units with the `lake.env` line and prints `lake: off` while there is no `/etc/assessgap/lake.env`.
2. `ops/deploy/sync-data.sh lake`: ships Lake's serving tables (`assessgap db serving-tables -county lake`: a 135 MB file, 29 MB gzipped, measured 2026-12-10 with the 2024 and 2025 extracts loaded) to `/srv/assessgap/data/lake.db` and restarts. Health must say `healthz 200`. Nothing a visitor sees changes.

## 3. Turn Lake on (the one step)

```sh
ssh assessgap-web 'sudo install -d /etc/assessgap && echo ASSESSGAP_LAKE_DB=/srv/assessgap/data/lake.db | sudo tee /etc/assessgap/lake.env >/dev/null && sudo chmod 644 /etc/assessgap/lake.env && sudo systemctl restart assessgap'
```

Then check, from the MBP:

```sh
curl -sS https://assessgap.com/healthz                       # ok (503 with a "lake:" line means turn it off, step 6)
SMOKE_LAKE=1 scripts/smoke.sh https://assessgap.com          # Lake's frame, landing, PIN routing, the check and PDF
ssh assessgap-web 'systemctl show assessgap -p MemoryCurrent' # against MemoryMax=600M; the MBP measured +5 MB at peak
```

Against the live site the smoke checks the Lake golden home's sale and similar homes against the frozen fixture as warnings, not failures, as it does Cook's figures; everything else (the frame, the routing, the steps, the PDF) must pass.

**If `/healthz` says `lake:` at any point, turn Lake off at once (step 6).** A Lake problem keeps Lake off but makes every health check, Cook's deploys and syncs included, stop on it until it is fixed or the switch file is gone. The mail sender sends Lake emails whenever the switch file names a Lake file that exists, so removing the switch also stops them.

The mail timer reads the same file on its next hourly run. No Lake email goes out until 2027 dates are entered (step 5).

## 4. Add Lake to the weekly refresh

In the operations repo's `ops/weekly-refresh.sh`, after Cook's smoke passes, add:

```sh
lake_rollback() {
  mv data/lake.db data/lake.db.failed && ln data/lake.db.prev data/lake.db \
    && ops/deploy/sync-data.sh lake >> data/sync.log 2>&1 \
    && fail "$1; rolled back to the previous Lake data (bad build kept as data/lake.db.failed)"
  fail "$1 AND the rollback failed: turn Lake off (docs/dev/lake-launch-checklist.md, step 6)"
}
ops/refresh-lake.sh >> data/refresh-lake.log 2>&1 || fail "Lake refresh (see $work/data/refresh-lake.log); production untouched"
ops/deploy/sync-data.sh lake >> data/sync.log 2>&1 || lake_rollback "Lake sync failed"
SMOKE_LAKE=1 scripts/smoke.sh https://assessgap.com >> data/smoke.log 2>&1 || lake_rollback "Lake smoke failed"
```

Put it after Cook's own sync and smoke, so a Lake failure can't roll Cook back. Each sync restarts the site once (the `/data` page reloads its tables for a minute or two); to restart once a week, run both refreshes first and then `ops/deploy/sync-data.sh all`.

`ops/refresh-lake.sh` fetches the GIS layer once (about 225 requests, half a second apart, capped at 300), carries over the imported extracts and docket books, rebuilds, validates against the current `lake.db` (no table shrinks more than 2%, the roll year doesn't go back), checks two golden homes, then swaps, keeping `lake.db.prev`. Each new Data Extract (once a year) and docket book is imported by hand as in step 1, then the next refresh carries it.

**The yearly roll-over.** The GIS layer doesn't name its roll year, so it is set in code (`lakeingest.RollYear`, 2026). When the county rolls the layer to 2027 (each summer), the weekly Lake refresh fails its validation, safely (production keeps the last good file), until `RollYear` is changed and deployed and the new year's Data Extract is imported. Then re-run the coverage checks the design doc lists (2027 is expected to be a reassessment year).

## 5. Enter the 2027 dates (when the county posts them)

Only from the county's posted page (`county.LakeDatesURL`), never from a past year's pattern. In `internal/county/lake.go`:

```go
var LakeWindows = map[int]map[string]LakeWindow{
	2027: {
		"Antioch": {Published: LakeDate("2027-07-26"), Deadline: LakeDate("2027-08-25")}, // example dates, not real
	},
}
```

`go test ./internal/county` checks every entry (a Lake township, both dates, at most 31 days apart). Deploy. Pages show the window, and on the next daytime run each confirmed signup for that township gets one "dates posted" email. A date corrected later sends nothing more: the email links to the township page and the county's own dates page.

## 5b. Put Lake in the site-wide search (when the owner decides)

`-lake-public` (`ASSESSGAP_LAKE_PUBLIC=1`, default off; docs/dev/county-urls.md) puts Lake's homes in the home page's and `/search`'s one search box beside Cook's: a Lake address or 10-digit PIN opens its Lake check, each result names its county ("Antioch, Lake County"), and the home page's title, the search hint and the footer name both counties. Lake's pages stay `noindex` and out of the sitemap; that is the launch below. It needs Lake on (step 3); without it the switch only logs a warning.

```sh
ssh assessgap-web 'echo ASSESSGAP_LAKE_PUBLIC=1 | sudo tee -a /etc/assessgap/lake.env >/dev/null && sudo systemctl restart assessgap'
SMOKE_LAKE=1 SMOKE_LAKE_PUBLIC=1 scripts/smoke.sh https://assessgap.com
```

To take Lake back out of the search, remove that line from `lake.env` and restart.

## 6. Roll back

- **Turn Lake off:** `ssh assessgap-web 'sudo rm /etc/assessgap/lake.env && sudo systemctl restart assessgap'`. Every `/il/lake` path is a 404 again and the mail job sends no Lake email. Signups stay in `app.db`.
- **Bad Lake data:** on the MBP, `mv data/lake.db data/lake.db.failed && ln data/lake.db.prev data/lake.db && ops/deploy/sync-data.sh lake`.
- **Bad code:** deploy the previous commit with `ops/deploy/deploy.sh` as for any change. Cook is unaffected by Lake's switch either way.

## Not part of this

The public launch (sitemap, nav, home page link, indexing), the sq ft spot check in the six non-reporting townships, and any display of Board outcome rates are separate decisions.
