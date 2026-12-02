# Tuning plan, 2026-12-02 (stage 1 of 2, blinded)

Written and committed before the first trial. The rules here decide the finalists and the ship verdict; nothing after the holdout can change them. Stage 1 tunes on tax years 2023–2024 in a database with every 2025 Board outcome removed. Stage 2 runs `holdout.sh` once on the full database.

## Data

- **Database:** a blinded copy of the research database. It has no Board appeals or Board values for 2025 and later, no assessed values for 2026 and later, no Assessor appeals for 2025 and later, no neighborhood Board stats, and no sales dated 2025 or later. Characteristics for 2025 and 2026 are intact.
- **Appeals:** as in 2026-11-26 and `assessgap backtest`: in-scope homes, one row per PIN and tax year, decrease (win) or no change. 2023–2024: 368,881 PIN-years.
- **Fixed population:** the appeals that rule25c (the 2026-11-25c rule) supports with 3+ comps on the latest (2026) characteristic records. This is exactly the 2026-11-26 population (112,016 pro se in 2023–24; 68,092 pro se in 2025). A method that can't score one of them (fewer than 3 comps, or no usable 2025 record) gives it a neutral score: the 50th percentile, the in-line group, or the middle of its grouping.
- **Split:** tune on 2023–2024; every trial reports 2023 and 2024 separately and the change in 5 township groups (sorted township codes, round robin). Models use township-grouped 5-fold cross-validation, and train-2023 → test-2024.

## Characteristic records

- `tune prep` builds every pool twice: from the build's `res_char` (latest records, 2026) and from 2025 records. The 2025 table is the build's own `res_char` statements from `internal/ingest/build.sql` (multi-card sum, card 1 attributes, the same filters), rerun into a TEMP table with `year <= 2025`. `tune records-check` confirms that the same rewrite with no year cap reproduces the build's `res_char` row for row (it does: 1,097,501 rows, 0 differences), and counts the 2025 differences (9,532 PINs have a different building size; 2,369 have only later records).
- **First measurement:** the shipped rule (`comps.DefaultParams()`, rank score) on both record sets, 2023 and 2024, pro se and attorney.
- **From then on every trial, model and the holdout use 2025 records.** The honest baseline is the shipped rule on 2025 records. Its literal copy in the tool is `rule1126`; a test checks it equals `comps.DefaultParams()`.

## Sales

- **Window:** for tax year Y, sales dated on or after January 1 of Y−3 and before January 1 of Y (the lien date), from the build's `sale` table (its arm's-length filters). One query reads them, with the dates bounded in SQL and checked again in Go. Nothing reads `raw_sales`.
- **Level:** a home's assessed value for Y over 10% of its latest sale price in the window. Time-adjusted: the price is moved to the lien date by a price index, the median of log(price ÷ AV for Y) by triad and quarter of the window (county quarter if a cell has fewer than 30 sales), built from the window's sales only.
- **Usable sale:** a level between 0.25 and 4 (outside that, more likely not a market sale, or a home that changed after it sold). Fixed now, before any sales result.
- **Candidates, each reported with coverage (share of appeals with a usable value), AUC on the covered subset next to the shipped rank's AUC on the same subset, and AUC on everyone (an uncovered appeal takes the covered median):**
  1. own level, time-adjusted, and as sold;
  2. own level relative to the median level of the similar homes that sold (the shipped rule's selection run on the pool's sold homes; 3+ needed);
  3. the median level of those sold similar homes (no own sale needed);
  4. sold similar homes in the comparison (type (a) rules): comps only from homes that sold, if 3+ did (`sold: only`); up to 10 sold ones first, then the nearest others (`first10`); the usual comps with sold ones counted twice in the rank (`weight2`).
- The value added beyond the shipped rank is measured by the logistic models below.

## Context signals and models (at most 15, each logged)

Logistic models on pro se appeals of the fixed population, 2025 records. Base: `rank`, a spline of the shipped rule's percentile with the gap spline (the shipped groups use both). Δ is against the `rank` model, and the `rank` model is compared with the raw shipped rank.

Planned: `rank`; `rank` + each 2026-11-26 signal (prior change, Assessor cut, prior appeals, neighborhood rate, reassessment, data flags, search widened); `rank+all`; `rank` + each sales signal (own, own as sold, relative, sold level); `rank+district` (Board of Review district, from the parcel universe); `rank+all+sales+district`. That is 15.

## Rule configurations (at most 80, each logged, failures included)

All overrides on `rule1126`, 2025 records, unless stated:

1. **Measurement:** the shipped rule on 2026 and 2025 records (2).
2. **Comparison rule, type (a):** one change at a time around the shipped rule (distance weight 2/8, size weight 0.5/2, comps 20/40, age weight, bands), then combinations of what helped; the sold-home variants; a separate rule for reassessment years (a reassessment-year override of the same parameters).
3. **Groupings, type (b):** the shipped five groups (as a reference), and the shipped groups split or moved by one fact on record before the decision (for example: the assessment rose 40%+ from last year's final value; the home's own sale level; the sold similar homes' level; prior appeals). Each grouping has at most 10 groups, each describable in one factual sentence, ordered by their 2023–24 pro se reduction rates (a fixed order, written in `groups.go`). A grouping's score is its group, then the shipped rank inside it; `trials.tsv` also logs the AUC of the groups alone.

## Metrics (every rule in `trials.tsv`)

- **Primary:** pro se AUC, 2023–24 pooled; each year; Δ vs the honest baseline, pooled, by year and in each township group.
- **Secondary:** attorney AUC and Δ; all-filer AUC; top-25% pro se win rate (share taken); Spearman of score and % cut among winners; the report's five groups (share and reduction rate); the AUC of the five groups alone and of a grouping's groups alone.

## Choosing finalists (at most 3)

- **Robust** (2023–24, vs the honest baseline): Δ > 0 in 2023, in 2024 and in at least 4 of 5 township groups, and attorney Δ > −0.002.
- **F1, type (a):** the robust comparison rule with the highest pooled pro se AUC.
- **F2, type (b):** the robust grouping with the highest pooled pro se AUC, if any grouping is robust; otherwise the next robust type (a) rule.
- **F3, measurement only:** the logistic model with the highest cross-validated AUC. It is reported on 2025 and never ships or enters the choice.
- A finalist whose pooled Δ is below +0.0025 on 2023–24 can't keep half its gain and clear +0.005 unless it does far better on 2025; it is still nominated by these rules, and the gate decides.

## Ship gate (on 2025, against the honest baseline)

A type (a) or (b) finalist passes only if all hold:

1. pro se AUC Δ ≥ +0.005, and the 95% CI of Δ excludes 0 (bootstrap by neighborhood, 2,000 replicates, the same draws for every method);
2. pro se Δ ≥ half its pooled 2023–24 pro se Δ (and that 2023–24 Δ is positive);
3. the lower bound of the attorney AUC Δ CI > −0.005;
4. Δ > 0 in at least 4 of the 5 township groups.

**Choice:** of the finalists that pass, the one with the largest pro se Δ (a tie to 4 decimals goes to the earlier in `finalists.json`). If none passes, nothing ships. `tune holdout` applies the gate and the choice itself and writes them to `gate.json`.

## Holdout

`holdout.sh <db> <outdir>` builds both caches from the full database into `<outdir>`, then scores on 2025: the shipped rule on 2026 records (a sanity check: it should reproduce the 2026-11-26 holdout's 0.8166 pro se on the same 68,092 appeals), the shipped rule on 2025 records (the honest baseline), and each finalist. It writes `holdout.md`, `gate.json`, a per-appeal TSV and the holdout log, all inside `<outdir>`. It is tested end to end here with 2024 standing in for 2025.

## Sales on a report

A report never states a market value or anything that implies one. Sales may drive a type (a) or (b) finalist only; wording would need the owner's sign-off. Draft sentences for each sales-based group are added to this file before the finalists are committed.

## Addendum: finalists, written after the trials and before any holdout (2026-12-02)

Nothing above changed. Budget used: 45 rule configurations of 80 (`trials.tsv`, kinds `measure`, `phase1`–`phase4`) and 15 distinct signal models of 15 (16 rows: the `rank` reference was logged twice, once per `signals` run). No configuration failed.

**How each finalist was chosen, by the rules above** (all on 2025 records, Δ vs the shipped rule on 2025 records, 2023–24):

| Finalist | Rule that picks it | Pro se AUC | Δ | Δ 2023 / 2024 | Groups up | Attorney Δ |
|---|---|--:|--:|--:|--:|--:|
| **F1** `first10_age0.25_miles2` (type a) | robust type (a) rule with the highest pooled pro se AUC | 0.8359 | +0.0034 | +0.0043 / +0.0024 | 5/5 | +0.0026 |
| **F2** `groups_landflag_first10_age0.5_miles2` (type b) | robust grouping with the highest pooled pro se AUC | 0.8391 | +0.0065 | +0.0080 / +0.0049 | 5/5 | +0.0055 |
| **F3** `rank+all+sales+district` (measurement only) | logistic model with the highest CV AUC | CV 0.8428 | +0.0075 vs the rank model | 2023→2024 +0.0067 | 5/5 | – |

- Runner-up type (a) rules: `first5_age0.5_miles2` 0.8356, `first10_age0.5_miles2` 0.8355 (both robust). F1's pooled lead is 0.0003; that is noise-sized, and the holdout decides.
- F1 can pass the gate only if its 2025 gain reaches +0.005, above its +0.0034 tuning gain. It is nominated because the rules nominate it.
- The tuning gains were found by a search over 45 configurations on the same two years, so they are optimistic; the "keep half" condition is there for that.

**What each finalist would mean on a report.**

- **F1 (comparison rule).** The comps are chosen as now, except that up to 10 similar homes that sold in the three years before January 1 of the tax year are taken first; age counts a quarter as much, and distance half as much (2 per mile). The report still compares assessed value per square foot only. Draft sentence for the selection text: *"We start with similar homes nearby that sold in the three years before January 1, 2025, then add the nearest other similar homes."* No sale price is shown or used in any figure on the report. Whether naming "sold" at all is acceptable is for the owner to decide.
- **F2 (groups).** The report's five groups, each split by whether the report already asks the owner to check the land assessment (the land rate differs from similar homes'), on F1-style comps (age weight 0.5). Draft sentence, one per group: *"Homes [the group's existing description], where the report also asked the owner to check the land assessment, got a reduction X% of the time (homeowners who appealed on their own, 2025)."* It states no value and uses no sale price. The land check is already on every report.
- **Sales-based groups.** The only sales-based grouping measured (`soldlevel95`: similar homes that sold assessed at 95% or more of 10% of their prices) lost AUC and is not a finalist. Its draft sentence would have been *"Similar homes near yours that sold from 2022 to 2024 were assessed at an average of X% of one tenth of their sale prices"*. That implies a market value for comparable homes, so it would need the owner's sign-off even if it had worked.
- **F3** is a fitted probability. It is measured, never shown and never chosen.
