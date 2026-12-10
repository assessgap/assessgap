# Turning Lake County on, and off

The maintainer's steps. Lake County is built, merged and **off**: every `/lake` path is the site's 404, nothing links to Lake, and no Lake email is sent. Turning it on serves Lake's pages (still `noindex` and out of the sitemap and nav: the public launch is a separate change) and lets the mail job send Lake's "dates posted" emails.

**The switch is one file on the server:** `/etc/assessgap/lake.env`, holding `ASSESSGAP_LAKE_DB=/srv/assessgap/data/lake.db`. Both units read it (`assessgap.service` and `assessgap-mail.service`, `EnvironmentFile=-/etc/assessgap/lake.env`). Without the file, Lake is off.

A broken or missing Lake file never takes Cook down: the server logs it, keeps Lake off, and `/healthz` answers 503 with a `lake:` line, so every deploy and sync health check stops on it.

## 1. Build lake.db (once; then the weekly refresh keeps it)

On the MBP, in the checkout the weekly refresh uses (its `data/` is where `ops/refresh-lake.sh` looks), at the commit production runs. The Data Extracts and docket books are downloaded by hand from the county (behind a browser check); keep them outside the repo.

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

Expect about 222,500 parcels, 97% of homes usable, and "Data Extract 2025: … final values match GIS" near 99.8%.

## 2. Deploy the code and ship the file (Lake still off)

1. `ops/deploy/deploy.sh` as usual. It installs both units with the `lake.env` line and prints `lake: off` while there is no `/etc/assessgap/lake.env`.
2. `ops/deploy/sync-data.sh lake`: ships Lake's serving tables (`assessgap db serving-tables -county lake`: a 135 MB file, 29 MB gzipped, measured 2026-12-10 with the 2024 and 2025 extracts loaded) to `/srv/assessgap/data/lake.db` and restarts. Health must say `healthz 200`. Nothing a visitor sees changes.

## 3. Turn Lake on (the one step)

```sh
ssh assessgap-web 'echo ASSESSGAP_LAKE_DB=/srv/assessgap/data/lake.db | sudo tee /etc/assessgap/lake.env >/dev/null && sudo chmod 644 /etc/assessgap/lake.env && sudo systemctl restart assessgap'
```

Then check, from the MBP:

```sh
curl -sS https://assessgap.com/healthz                       # ok (503 with a "lake:" line means turn it off, step 6)
SMOKE_LAKE=1 scripts/smoke.sh https://assessgap.com          # Lake's frame, landing, PIN routing, the check and PDF
ssh assessgap-web 'systemctl show assessgap -p MemoryCurrent' # against MemoryMax=600M; the MBP measured +5 MB at peak
```

Against the live site the smoke compares the Lake golden home's figures with the frozen fixture as warnings, not failures, as it does for Cook's.

The mail timer reads the same file on its next hourly run. No Lake email goes out until 2027 dates are entered (step 5).

## 4. Add Lake to the weekly refresh

In the operations repo's `ops/weekly-refresh.sh`, after Cook's smoke passes, add:

```sh
ops/refresh-lake.sh >> data/refresh-lake.log 2>&1 || fail "Lake refresh (see $work/data/refresh-lake.log); production untouched"
ops/deploy/sync-data.sh lake >> data/sync.log 2>&1 || fail "Lake sync (see $work/data/sync.log)"
if ! SMOKE_LAKE=1 scripts/smoke.sh https://assessgap.com >> data/smoke.log 2>&1; then
  mv data/lake.db data/lake.db.failed && ln data/lake.db.prev data/lake.db \
    && ops/deploy/sync-data.sh lake >> data/sync.log 2>&1 \
    && fail "Lake smoke failed; rolled back to the previous Lake data"
  fail "Lake smoke failed AND the rollback failed"
fi
```

`ops/refresh-lake.sh` fetches the GIS layer once (about 225 requests, half a second apart, capped at 300), carries over the imported extracts and docket books, rebuilds, validates against the current `lake.db` (no table shrinks more than 2%, the roll year doesn't go back), checks two golden homes, then swaps, keeping `lake.db.prev`. Each new Data Extract (once a year) and docket book is imported by hand as in step 1, then the next refresh carries it.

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

## 6. Roll back

- **Turn Lake off:** `ssh assessgap-web 'sudo rm /etc/assessgap/lake.env && sudo systemctl restart assessgap'`. Every `/lake` path is a 404 again and the mail job sends no Lake email. Signups stay in `app.db`.
- **Bad Lake data:** on the MBP, `mv data/lake.db data/lake.db.failed && ln data/lake.db.prev data/lake.db && ops/deploy/sync-data.sh lake`.
- **Bad code:** deploy the previous commit with `ops/deploy/deploy.sh` as for any change. Cook is unaffected by Lake's switch either way.

## Not part of this

The public launch (sitemap, nav, home page link, indexing), the sq ft spot check in the six non-reporting townships, and any display of Board outcome rates are separate decisions.
