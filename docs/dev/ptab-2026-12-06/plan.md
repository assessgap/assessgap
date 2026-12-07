# PTAB backtest plan, 2026-12-06

Written before the full set of decisions was downloaded and before any held-out score was used for a choice. Committed with the tool.

## Data

- **Population.** Cook County Property Tax Appeal Board (PTAB) decisions on single-PIN appeals of homes AssessGap supports (classes 202–210, 234, 278, 295, one building), tax years 2022–2024, closed, listed by the PTAB Appeal Status Inquiry.
- **Uniformity decisions** are those whose basis is improvement inequity, not settled by agreement, with no market-value claim (sale, appraisal, purchase), decided as a reduction, no change or increase.
- **Win** = any reduction. An increase counts as no win.
- **Join.** By PIN and tax year to the county database, at the Board of Review's final value (PTAB hears appeals from it), with that year's characteristic records (2023's for 2022). The comparison is run as of that year with the same code a report runs (`comps.Params.SelectComps`, `comps.ComputeStats`).

## Split

- **Tuning years:** 2022 and 2023. Every choice below is made on them.
- **Held-out year:** 2024, the newest with enough decisions. It is scored once, by `ptab score -holdout`, after the choices are fixed.
- A preliminary run on the first 149 decisions printed held-out numbers for 30 decisions before this split was enforced in the tool. Nothing was chosen from them; the doc reports this.

## Metrics

- AUC of a score (reduction vs not), with 95% intervals from 2,000 bootstrap resamples of decisions.
- Precision and recall of each yes/no flag.
- The shipped flag: at least 1% above the median with 3 or more similar homes assessed lower (the evidence report's offer test).
- The range test: the subject's rate above the highest of its k most similar homes (k = 3–6), scored by how far above.
- Agreement with PTAB's own position (above, within or below its best range) and how often PTAB's best comparables are among ours (by rate, since decisions don't print comparables' PINs).

## Candidates

Each changes one thing in the shipped rule:

| Name | Change |
|---|---|
| sf15, sf10 | size band ±15% or ±10% at the first two search steps (widening unchanged) |
| w_bsmt, w_air, w_garage | a 0.5 similarity penalty for a different basement type, central air or garage |
| w_all3 | all three |
| same_bsmt | the same basement type required, except at the last search step |
| tukey | comps more than 1.5 interquartile ranges outside the quartiles dropped |

Each is scored with each test (rank, gap from the median, range k = 3–6).

## Choices and the gate

1. **The best candidate** is the rule and test with the highest tuning-year AUC.
2. **The evidence report's count** is the k (3–6) whose range test has the highest tuning-year AUC under the shipped selection. A k within 0.01 of the best is preferred if larger, since more homes shown is the opposite of a cherry-picked list.
3. **A production change** (selection, flag or figures) is proposed only if, on held-out 2024, the best candidate's AUC beats the shipped rule's with the 95% interval of the difference above 0, **and** its Board of Review effect on 2023–24 self-filed appeals (`tools/tune trial`, 2025 records) is not below −0.002 AUC. Otherwise nothing in the method changes.
4. The Board of Review effect of every candidate is reported, whatever its PTAB score.
