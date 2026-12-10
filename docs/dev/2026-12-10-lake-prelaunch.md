# 2026-12-10: Lake County, ready to launch except for the dates

A headless run on the MBP took Lake County from "built hidden" (#166–#171, merged and deployed with Lake off) to ready to turn on, apart from the 2027 dates the county hasn't posted. One `gh stack` of five layers (#172–#176). Lake stays **off** by default; nothing about Lake shows on the public site until the maintainer turns it on ([the checklist](lake-launch-checklist.md)).

**Cook doesn't change.** No Cook golden moved in any layer. Cook's pages were compared byte for byte (16 pages, Lake on, before and after the frame change), and `scripts/smoke.sh` passes against the fixture with Lake off (39 GETs) and on (`SMOKE_LAKE=1`, 50 GETs). The one intended Cook change is layer 3's: a 10-digit PIN on Cook's search no longer opens the Cook home ending in 0000.

## What shipped, by layer

1. **The 2023–25 backtest; Lake's tiers set** (#172). `lake-backtest` compares each year's Board complaints on that year's characteristic records (`res_char_year`, from three more allow-listed Data Extract columns: living area, stories, year built) and, for 2023, on a pre-Board roll rebuilt from the 2024 extract's 2023 final values and the docket (`-reconstruct`, `-records 2024`). Tiers chosen, "provisional" removed (below). `docs/methodology.md`'s Lake section and the `lakeStrongGap` comment carry the evidence.
2. **A Lake site frame and the `/lake` landing page** (#173). `views.LakeLayout`: the brand leads to `/lake` with "Lake County" beside it, the menu has "Check a home" and "Townships", and the footer names Lake's offices in the disclaimer and Lake's data and the Board's rules as sources. Lake's own link previews (pointing at `/lake`, no image), 404, error, no-report and signup-result pages. `/lake` has a `#check` anchor, a hint (10 digits, dashed or not, or the address) and one line on when appeals are due. Lake has no guides yet, so the menu has none. Cook's frame renders through the same `frame` and `header`, byte for byte as before.
3. **The PIN mix-up** (#174). Cook's search read 10 digits as Cook's "…0000" and a full-page search went straight to that home: a Lake owner typing their PIN landed on a stranger's Cook home (the "before" screenshot shows it). Now Cook's search (the box, its dropdown, its own list, the townships search) and `/check/<10 digits>` never read 10 digits as a Cook parcel. With Lake off: "That isn't a full Cook County PIN. A Cook County PIN has 14 digits. Type all 14 from your tax bill." With Lake on and the 10 digits a Lake home: "That looks like a Lake County PIN" and a link to its Lake check (from the townships search, its Lake township page). Tests both ways; no Cook golden changed. The CLI still reads the short form (it's Cook's own tool and prints the address it found).
4. **Lake reminder emails in the mail job** (#175). `assessgap mail send` sends a Lake township's confirmed signups one "dates posted" email (publication date, last day to file, Smartfile, the township page, the county's dates page) once that township's dates are in `county.LakeWindows`: daytime only, claimed once per signup and year with an idempotency key, the RFC 8058 one-click unsubscribe, counts-only logs, no PIN anywhere, and only with the site's Lake switch on. Dates are entered with `county.LakeDate("2027-08-25")` and checked by `TestLakeWindows`. Tests run on made-up dates; with none entered, nothing sends.
5. **Deploy plumbing** (#176). `ops/deploy/sync-data.sh [cook|lake|all]` (no argument is Cook, as the weekly cron calls it); `/etc/assessgap/lake.env` (`ASSESSGAP_LAKE_DB`) as the one switch, read by the site and the mail sender; a missing or incomplete Lake file leaves Lake off and `/healthz` 503 with a `lake:` line instead of stopping the server; `ops/refresh-lake.sh` for the weekly refresh; `SMOKE_LAKE=1` checks for the frame, the landing page and the PIN routing; `docs/dev/lake-launch-checklist.md`.

## The backtest (aggregates only)

Single-PIN residential complaints (land use 40, cases with one PIN, each PIN once a year), each home on the roll the Board heard and on that year's records. "Reduced" is a lower AV after the Board. No rate is shown on the site.

| Tax year | Scored | Top tier (gap ≥ 10%) | Reduced, top tier | Reduced, the rest | Self-filed, top tier | Reduced | Reduced, other self-filed |
|---|---|---|---|---|---|---|---|
| 2023 (rebuilt roll, 2024 records) | 7,535 | 1,580 | 30.8% | 19.7% | 384 | 32.0% | 21.2% |
| 2024 | 6,095 | 1,290 | 33.5% | 22.6% | 303 | 32.0% | 20.7% |
| 2025 | 6,083 | 1,330 | 30.5% | 23.3% | 264 | 33.0% | 21.1% |

| Gap above the median | 2023 | 2024 | 2025 |
|---|---|---|---|
| 20% or more | 34.9% | 38.7% | 35.4% |
| 10–20% | 28.0% | 30.8% | 27.5% |
| 5–10% | 21.8% | 24.9% | 22.0% |
| 1–5% | 16.8% | 19.4% | 20.0% |
| within 1% | 17.7% | 19.0% | 18.7% |
| more than 1% below | 21.1% | 24.0% | 27.6% |

AUC, reduced vs not (2023 / 2024 / 2025): the gap 0.554 / 0.552 / 0.509; Cook's rank score 0.545 / 0.537 / 0.493. Full outputs: [lake-2026-12-10/](lake-2026-12-10/).

- **2023 has no extract** (the county publishes none). Its pre-Board roll is rebuilt: the 2024 extract's 2023 final values, with each docket home set back to the value the docket says the Board heard, land as final. Tested where the real roll exists: on 2024 and 2025 the rebuild matches the real total for 99.8% or more of homes and 100% of docket homes, and the docket homes' building value for 98.5% or more; tier rates move by under half a point (under a point for self-filers). Characteristics for 2023 are the 2024 extract's, as asked.
- **The six non-reporting townships** (Cuba, Ela, Grant, Libertyville, Shields, Vernon) have no characteristics in either extract, so their homes (44–45% of scored complaints) are compared on today's GIS records in every year. Elsewhere the extract's records match today's GIS for about 99% of homes; 2025 on today's records reproduces the 12-09 run exactly (30.7%, AUC 0.511 before this run's one-PIN-per-year fix).

## The tiers, and why

- **Top tier: a gap of 10% or more** above the neighborhood median, with at least 8 similar homes and 3 assessed lower. In each year it was reduced 7–11 points more often than the other complaints, self-filers too (11–12 points), on 1,290 or more complaints a year; the smallest cell (self-filed, top tier, 2025) is 264, against the floor of 50.
- **Simple and not overfitted:** the rate rises smoothly with the gap; 15% and 20% cuts give higher rates on fewer homes with no step that would justify either, so the cut stays where the spike put it. Cook's share rule (above three quarters of similar homes) moved the rate by a point or less, so it isn't used. Cook's rank score separates no better than the gap.
- **The possible tier stays the factual 1% "above the median" line**, as for Cook. It isn't a prediction: homes 1–10% above were reduced 17–25% of the time and homes at or below the median 18–27%. On Lake's pages it changes only the wording of the link to the filing steps; every compared home gets the evidence report.
- **"Provisional" is removed:** the one cut the evidence sets holds in all three years. Flag for the maintainer: if "the tiers" must include the 1% line as a predictor, the backtest doesn't support it, and the code says so.

## Reviews and what was done

Each layer had an adversarial review by an agent given the code, not my conclusions; a persona read and a fact-check ran on the final screens.

- **Layer 1 (backtest):** nothing serious. Fixed: docket homes that can't be rebuilt (lines that disagree, no land, a value at or below land) were scored on their post-Board value; they're skipped now. Each PIN counts once a year (9 homes were scored twice in 2023). Tests that didn't fail on revert were strengthened (`TestBuildResCharYear`, more cases in `TestReconstructPreBoard`). Two doc claims were tightened (the share rule moves the rate by up to a point; the rebuild moves self-filed rates by under a point). The dead `Tiers.Provisional` field is gone, and an older `lake.db` keeps its other extract years when the column list grows. Noted, not changed: the year's records match today's GIS for about 99% of homes, so they add little; said in the methodology.
- **Layer 2 (frame):** Cook proven unchanged. Fixed: every Lake page's link preview said "Cook County" (now Lake's own, pointing at `/lake`, no image); the no-report page, the error page and a no-JavaScript signup result rendered in Cook's frame; the footer's sources line covered assessed values only; the rules' year was hard-coded. `TestLakeFrame` now checks status codes, those pages, and no "Cook County" anywhere in a Lake page's HTML. Not changed: the footer's About, Terms and Privacy pages are Cook-framed and Cook-worded.
- **Layer 3 (10-digit PINs):** no remaining path from 10 digits to a Cook parcel. Fixed: the message says "isn't a full Cook County PIN" (true for a Cook owner's short form too); the design doc said the opposite; tests for the search page's own list, the townships search and an address search; a timeout on the `/check/` lookup. Not changed: with Lake on, the dropdown can show a Lake home while a Cook owner is typing a 14-digit PIN and pauses at 10 (it names the address and "in Lake County").
- **Layer 4 (emails):** nothing could send before dates are entered. Fixed: a corrected date or next year's dates would have sent a second "only email" (now one per signup and year); a date entered in UTC would have shifted a day (now calendar dates, `county.LakeDate`, `TestLakeWindows`); the job didn't know whether Lake was on (now the same switch, and the file must exist); a half-entered window; the confirmation's "closed" line; "Publication date" wording.
- **Layer 5 (deploy):** nothing takes Cook down; Cook's sync path is unchanged with no argument. Fixed: the weekly snippet rolls Lake back on a failed sync as well as a failed smoke; Lake's live figures in smoke are warnings unless strict (the checklist had claimed so); a smoke check that couldn't fail; a stale lock after a crash; a path with an apostrophe in `ATTACH`; the yearly roll-over, same-day re-fetch, the `/etc/assessgap` directory and "a `lake:` 503 means turn Lake off" are in the checklist. **For the maintainer:** a Lake problem makes `/healthz` 503 and so stops Cook's deploys and syncs until Lake is off; and step 1 builds `lake.db` in the checkout the weekly refresh uses, which on the MBP is a worktree not written by hand, so decide where Lake's inputs live (the checklist offers `ops/refresh-lake.sh -data`).
- **Persona read** (an Antioch owner who never appealed; a January 2025 buyer typing a 10-digit PIN into Cook's search): the fix works; the before shot showed the buyer on a stranger's Cook home. Fixed: beside a Lake match, the Cook line said "Type all 14", which a Lake owner can't; with Lake off the message now says the site checks Cook homes. Not changed, for the maintainer: "qualified" sale is jargon; the sale box quotes the rule for sales within 12 months of January 1, 2026 while the page says the next appeal is of 2027 values (the sale stays a plain fact, as decided, but the rule's date could follow the next appeal's year); the file page says "lower and higher alike" when all three listed are lower; the footer's ↗ wraps alone at phone width (Cook's footer component).
- **Fact-check** against the 2026 Rules: the landing's 30 days is the statute's (35 ILCS 200/16-55), not the rules' (cited now); e-filing on Smartfile is the only route the rules give (II.B, II.E); the county, not the Board, posts the schedule (II.F; the email and confirmation say so now); office names correct. **Found and fixed:** the Lake steps and evidence report said "one case per PIN"; the rules file a property with several PINs as one case (II.B, p. 3). Lake PDF goldens changed by that sentence only. Still to check: the Lake file page's grid step says you build the Lake County grid in Smartfile, which the rules say differs in the six non-reporting townships (the page adds a note for them).

## Still to do before launch (the maintainer)

- **Enter the 2027 dates** from the county's posted page into `county.LakeWindows` with `county.LakeDate` (checklist step 5). Until then the pages say "not posted" and no Lake email goes out.
- **Turn Lake on**: build `lake.db`, deploy, `sync-data.sh lake`, then the one step: `/etc/assessgap/lake.env` (checklist steps 1–3). Add Lake to the weekly refresh in the operations repo (step 4; the lines are in the checklist).
- **Spot-check sq ft in the six non-reporting townships** against the township assessors' records (also bears on the backtest above).
- **The public launch**: links to Lake, the sitemap, nav, the home page, indexing, announcement.
- **Board outcome rates** stay off the site.
- **Wording for sign-off**, new this run: the `/lake` landing line, the "not a full Cook County PIN" and "That looks like a Lake County PIN" messages, the "dates posted" email (`testdata/golden/mail/lake-dates.txt`), the Lake footer's sources and disclaimer, and the no-report page. The 12-09 report's list still stands, except that the sale stays a plain fact (decided) and the Lake signup's email is now sent by the mail job (decided).

## Measurements

- Lake GIS: two full fetches this run (the rebuild of `lake.db` and one end-to-end test of `ops/refresh-lake.sh`), 448 requests in all, half a second apart. No requests to assessgap.com; nothing contacted production.
- Lake's serving file with both extracts loaded: 135 MB, 29 MB gzipped (12-09: 111 MB with one extract).

## Traps on this run

- Launch stalls: three gates retried once on "ran too long"; each passed on the retry.
- `go test -update` must be scoped (`-run TestGoldenLakePacket`, `-run Golden` in `internal/mail`) so only the intended goldens move.
- Inline `python3 - <<EOF` with braces and quotes, `rm`, `>` redirects, `ps`, `shellcheck` and `gh stack --help` needed approval; scripts in `data-lake/ed/` didn't. `git commit --amend` and `gh stack rebase` ran without approval.
- A layer's review fixes went on that layer's branch, then one `gh stack rebase`; generated `*_templ.go` conflicts were resolved by taking a side and regenerating.
- Serving the fixture in dev mode (the default) fails smoke's robots.txt check; use `-dev=false`.
