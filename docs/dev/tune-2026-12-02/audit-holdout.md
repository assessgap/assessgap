# Leakage audit, stage 2 (2026-12-02)

An independent agent read `tools/tune`, `internal/ingest/build.sql`, `internal/comps/load.go` and the new backtest path (`internal/store/open.go`, `internal/cli/eval.go`, `internal/cli/backtest.go`). It ran read-only queries on the research database and on the measurement copy. Its report is condensed below. Two of its points were acted on, and one is corrected by a later finding; each says so.

## Verdict

**One small leak, in the county's data, and nothing else.**
- For 18 in-scope 2025 appeals (neighborhoods 29032–29100), the published 2025 "certified" (Assessor) value equals the Board's final 2025 value. All 18 are Board reductions, and 6 were self-filed.
- The tool reads `COALESCE(certified, mailed)` for Y, so those 18 inputs carry the Board's decision. 2023 and 2024 have 0 such cases.
- **Measured afterwards** ([leak18 check](../2026-12-02-tune2.md#audit)): leaving the 18 out changes every method's AUC by less than 0.0001 (−0.00004 to −0.00007), for pro se and attorney. If anything, they lower the AUC. The gate's Δs are unaffected at 4 decimals.

## Findings

1. **Sales cutoff holds.** SQL `sale_date >= ? AND sale_date < ?` with `[Y−3-01-01, Y-01-01)` (`tools/tune/cache.go:131-139`), re-checked in Go with the 10-character length (`cache.go:278`). Every `sale_date` is ISO `text`, 10 characters (574,659 rows, 2018-01-01 to 2026-09-14).

   | Tax year | Sales in the window | First | Last | On or after Jan 1 of Y |
   |---|--:|---|---|--:|
   | 2023 | 226,408 | 2020-01-01 | 2022-12-31 | 0 |
   | 2024 | 213,765 | 2021-01-01 | 2023-12-31 | 0 |
   | 2025 | 190,874 | 2022-01-01 | 2024-12-31 | 0 |

   - Nothing in Go reads `raw_sales`.
   - The engine's undated sales query runs inside `Report` only after `Verdict` and `Stats` are computed. The tool never calls `Report`, and the backtest uses only `Verdict` and `Stats`.
   - The "same sale within 365 days" filter looks backward. Of 4,706 flagged sales, 4,525 have an earlier sale within 365 days. 168 of the other 181 are from 2018, whose earlier sale is before the data starts.
2. **Characteristic records.**
   - The tool's 2025 records equal `res_char_year`'s 2025 rows exactly (1,095,132 rows, EXCEPT both ways 0/0). `res_char` equals the latest rows of `res_char_year` (1,097,501, 0/0).
   - All 219,816 in-scope 2025 appeals have a 2025 record. 2,108 differ from 2026 in building size (545 self-filed). The size-change rate doesn't follow the outcome: self-filed 0.90% for no change vs 0.73% for reductions.
   - 2026 records are read only for the "2026 records" sanity row and the fixed population.
   - **Correction:** the audit's table says the 2023–24 tuning years used 2025 records because "none earlier are published". That was the premise of stage 1, and it is wrong. The county publishes residential characteristics for every year from 1999 (portal row counts, 2026-12-02). Only our download started at 2025. 2025 records still came after the 2023 and 2024 decisions. The build now keeps records from 2023, and the backtest scores each year on its own ([dev log](../2026-12-02-tune2.md)). The 2025 holdout is unaffected: 2025 records are that year's own.
3. **Signals.** See the table. Only the 18 cases above carry the decision.
4. **Labels and population.**
   - Labels are used only as labels.
   - The fixed population (rule25c, 3+ comps on 2026 records) uses no outcome, but it does use 2026 records. The support changes between the record years are tiny and balanced: 4 losses and 3 wins only on 2026; 3 losses and 4 wins only on 2025.
   - Every gated method shares the population and the neutral rule.
5. **The new backtest path.** One engine, one single-connection database and one pool cache per record year, closed after that year. No sharing across record years.
   - **Acted on:** the audit noted that if `database/sql` silently reopened that connection, the new one would read `main.res_char` (today's records) with no error.
   - The backtest now checks, before it closes each record year, that the TEMP table is still on the connection with only that year's rows (`store.CheckRecords`, tested).

## Audit table (2026-11-26's, updated)

| Input | Known before the decision? | Evidence |
|---|---|---|
| Subject's and comps' values for Y | Yes, except 18 in-scope 2025 PINs, whose published certified value is the Board's (effect < 0.0001 AUC) | `COALESCE(certified, mailed)` (`comps/load.go:21`); the Board's columns for Y are never read. |
| Prior-year change | Yes (same 18 caveat) | Y−1 `COALESCE(board, certified)` (`cache.go:95`). |
| Assessor-stage cut | Yes (same 18 caveat) | Mailed vs certified for Y (`cache.go:94`). |
| Prior appeals on the PIN | Yes | `tax_year IN (Y−2, Y−1)` (`cache.go:106-108`). |
| Neighborhood pro se rate | Yes | Y−2 and Y−1 appeals by Y's neighborhood (`cache.go:113-121`); `nbhd_bor_stats` is never read. |
| Reassessment year | Yes | The published triad schedule (`signals.go:28-31`). |
| Data-check flags, search widened | Yes | Computed on 2025 records and Y's Assessor values (`score.go:267, 296`). |
| Land flag (F2) | Yes | Land values are unaffected even for the 18; group order fixed in `groups.go` before the holdout (488d1c7). |
| Sales (own level, sold similar homes, index, sold-first comps) | Yes | Window `[Y−3-01-01, Y-01-01)` in SQL and Go; 0 sales on or after the cutoff for 2023–2025. Not measurable: a pre-lien-date deed recorded after the decision (no recording date). |
| Characteristic records | 2025: yes (its own). 2023–24 in stage 1: 2025 records, after those decisions. The backtest now uses each year's own. | `records.go`, `store.OpenRecords`. Not measurable: whether a year's record was revised after that year's decisions (no publication dates). |
| Board of Review district | As geography | The 2026 parcel universe only; today's map for every year. |
| Groupings | Yes | Each splits the five groups by an input above; order fixed from 2023–24. |
| Population | Doesn't depend on the outcome; uses 2026 records | Finding 4. |
| Labels (won, cut) | Used only as labels | Finding 4. |
| Backtest `-records appeal` | Yes | One engine and TEMP table per record year, checked before closing (finding 5). |

## Not checked

- Whether a year's characteristic file was revised after that year's Board decisions.
- Sale recording dates.
- Whether Y−1's Board finals and appeals were all decided before Y's hearings.
- District boundary changes during 2023–2025.
- That stage 1's trials ran on the blinded database. The plan says so; the auditor didn't open that database.
