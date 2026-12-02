# Sales leakage audit (independent agent, 2026-12-02, before pre-registration)

An agent that had not written the code read every query and code path that reads `sale` or `raw_sales`, and ran read-only queries on the blinded database. It was asked to look for leaks, not to confirm their absence. Its findings, condensed (line numbers as of commit time of the audit):

**No leak found.** No sale dated on or after January 1 of Y can reach a year-Y score.

1. **Date window.** `salesWindowSQL` (`tools/tune/cache.go`) bounds `sale_date >= Y-3-01-01 AND sale_date < Y-01-01`; `saleWindow` sets the bounds; `loadSales` repeats the check in Go and fails on any date outside. `sale.sale_date` is `substr(raw, 1, 10)` in `build.sql`: all 490,076 rows are 10-character `YYYY-MM-DD` (0 malformed, 2018-01-01 to 2024-12-31 in the blinded copy), so string order is date order.
2. **Per-year keying.** `Dataset.Sales` is keyed by year; `levelsForYear` reads only `Sales[y]` and pools ending in `/y`; `scoreOne` gets `levels[a.Year]`. The levels map is unexported, so it is never written to the cache. The tuning and held-out caches are separate datasets and nothing merges them.
3. **Price index.** Built only from that year's window sales (median log(price/AV) by triad and quarter); quarter 11 is October–December of Y−1, before the lien date; thin cells fall back to the county's same quarter.
4. **Assessed value in a level.** `COALESCE(certified, mailed)` for year Y (the Assessor's values; the Board's never). The only Board value in the tool is the prior year's final value.
5. **Build filters on `raw_sales`.** The "same sale within 365 days" flag looks backward only: for 2021–2024, every flagged sale (293, 332, 204, 194) has an earlier sale of the same PIN within 365 days, and none is flagged only because of a later one; first sales of same-price pairs are never flagged. So a December Y−1 sale is not dropped because of a resale in Y, and the removed 2025+ sales cannot change any in-window sale. The multi-sale flag is a property of the deed; the under-$10k and deed-type flags depend on the sale alone.
6. **Other readers.** Nothing in Go reads `raw_sales`. The engine's report path (`internal/comps/load.go` `salesSQL`, no date bound, latest 5 sales) runs only inside `Engine.Report`, after the verdict and groups are decided, and `tools/tune` never calls `Report`. The `class` and `nbhd` columns of `sale` are never read.

**Possible leak (small, not measurable):** the sales table is a download taken after the lien date. A sale dated before January 1 of Y but recorded or corrected after the Board's decision would still be used, and flags could have been revised later. The table has no recording date.

**Re-check of code added after the audit (same agent, before pre-registration): no leak.** The sold-first sizes (`first5`, `first15`) only change how many sold comps come first; sold comps still come from that year's levels. The `soldlevel95` grouping reads `Scored.SoldLevel`, built from the same per-year levels; forcing data checks on reads no sales. In the rewritten holdout every score is paired with its own dataset (tuning or held-out), a model carries only its fitted coefficients across, and the coverage table and per-appeal file read only the held-out dataset's scores.

**Note:** which homes have sales on record as "sold similar homes" depends on pool membership, which comes from the 2025 or 2026 characteristic records, both after the 2023–2024 lien dates. That is the characteristic-records issue, not a sales-date leak.
