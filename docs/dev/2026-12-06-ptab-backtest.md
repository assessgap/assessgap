# Dev log: 2026-12-06, backtesting against Property Tax Appeal Board decisions

Written by an AI agent (Claude) working unattended. Aggregate numbers only: no decision text, no names, no per-case rows and no docket-to-PIN mapping are in this repository. The PDFs and everything parsed from them stay in the git-ignored `data/ptab/`.

## Summary

- **Data.** 3,524 Cook County Property Tax Appeal Board (PTAB) decisions on homes AssessGap supports, tax years 2022–2024, collected politely (4,788 GET requests in all, none refused). 2,177 are uniformity decisions; 2,174 join to our data with 3 or more similar homes.
- **Parse accuracy.** On a fresh random sample of 32 decisions checked field by field against the text, 474 of 499 applicable fields were right, 1 was wrong and 24 were missed. Every field the scoring uses (PIN, tax year, outcome, settlement, basis) was right in 190 of 191 checks. Our building AV equals the decision's in 2,051 of 2,104 decisions that state it, so the join is sound.
- **Our flag barely predicts PTAB outcomes.** On held-out 2024 (743 decisions, 13.5% reduced), the shipped score has AUC **0.556** [95% 0.487, 0.621]. The evidence-report test (≥1% above the median, 3+ lower) flags 28% of them; 18.7% of flagged homes got a reduction (recall 39%). That is a lift of about 1.4× over the base rate, against AUC 0.819 at the Board of Review.
- **PTAB decides on its own range test, as the research found.** When a decision places the subject above the range of its best comparables, 89% got a reduction; within or below, 1%. The median winning gap above the top of that range was 11% (10th–90th percentile 3% to 33%).
- **Our most similar homes are not PTAB's best comparables.** Where PTAB put the subject above its best range, the subject was above the range of our 6 most similar homes only 11% of the time. At least one end of PTAB's best range matches one of our 30 similar homes to the cent in 77% of decisions, but both ends in only 31%. PTAB picks from the two parties' grids, not from the neighborhood.
- **No candidate earned a change.** The best on the tuning years (basement, air and garage in the similarity score) did not beat the shipped rule on 2024 (AUC −0.010 [−0.024, +0.004]), and every candidate lowers the Board of Review backtest (−0.001 to −0.11 AUC). Nothing in the method, the flag or the figures changes.
- **For the evidence report:** the range of the 3 most similar homes had the highest tuning-year AUC of k = 3–6 (0.558, against 0.526–0.534), so by the plan the report shows 3. The difference didn't hold on 2024 (0.512 against 0.508–0.523); all are close to chance. The count matters for the framing the decisions reward (lower and higher alike, the range, the facts per row), not for prediction.

## Method

The plan was written before the full download and before any held-out score was used for a choice: [ptab-2026-12-06/plan.md](ptab-2026-12-06/plan.md).

**Collection** (`go run ./tools/ptab list|fetch`).

- `robots.txt` was read first. It does not disallow `/asi/` or `/web/Decisions/`.
- The Appeal Status Inquiry's advanced search is a plain GET form. One query per 500 rows listed the closed Cook County dockets for tax years 2022–2025: 109,651 docket-PIN rows in 225 requests. The tool keeps the docket, PIN, whether an attorney is named, township and close date, never the appellant's name.
- Dockets with exactly one PIN on a supported home (class and one building, by our data for that year) were fetched in a seeded random order, alternating years: 11,722 in 2022, 8,864 in 2023 and 4,846 in 2024 were eligible. 4,563 were tried: 3,524 had a decision PDF, 1,039 returned 404 (no decision posted, usually a withdrawal or dismissal).
- At most one request per 1.1 seconds, a budget of 6,000 kept across runs in a request log, and the tool stops at any 403, 429 or 503 or three failures in a row. None happened. 2025's closed dockets were listed but not fetched: few had closed, and the held-out year needed the depth.

**Text** (`ptab text`). The decisions are word-processor PDFs with object streams. `tools/ptab/pdftext.go` is a small extractor (Flate streams, WinAnsi and Type0/ToUnicode fonts, glyph widths to place spaces) written for these files, so the tool needs no new dependency and no install.

**Parsing** (`ptab parse`). Regular expressions over the normalized text read the docket, PIN, tax year, township, class, the basis (uniformity, market value, settlement), the outcome, the subject's size, improvement AV and rate, PTAB's final values, each party's comparable count and rate range, the comparables PTAB called best, their range, where PTAB placed the subject against it, and keywords for why comparables got less weight. Decisions rarely print comparables' PINs (4 of 2,174).

**Uniformity decisions** are those whose basis is improvement inequity, not settled by agreement, with no market-value claim: 2,177 (637 in 2022, 796 in 2023, 744 in 2024).

**Join** (`ptab score`). By PIN and tax year to the deployed database, read-only, at the Board of Review's final value (PTAB hears appeals from it), with that year's characteristic records (2023's for 2022, the first year the build keeps). The comparison runs with the engine's own `comps.Params.SelectComps` and `comps.ComputeStats`.

**Scoring.** Win = any reduction. AUC with 95% intervals from 2,000 bootstrap resamples of decisions; precision and recall for each yes/no flag. Candidates were chosen on 2022–2023 and checked once on 2024 with `ptab score -holdout`.

- *Disclosure:* a preliminary run on the first 149 decisions printed held-out numbers for 30 decisions before the tool hid the held-out year. Nothing was chosen from them.

**Board of Review effect.** Each candidate was also scored on the existing BOR backtest with `tools/tune trial` (2023–24 self-filed appeals, 2025 records, the shipped rule as baseline): [bor-trials.jsonl](ptab-2026-12-06/bor-trials.jsonl), [bor-trials.tsv](ptab-2026-12-06/bor-trials.tsv). The range and outlier-trim scores were added to `tools/tune` for this.

## Parse accuracy

Two rounds, each a seeded random sample, three quarters uniformity decisions. Seven or eight agents each read five decisions in full and judged every field against the text. The first round (40 decisions) found the party comparable counts missed in 7 of 33; the pattern was widened. The final parser was then checked on a fresh sample of 32:

| Field | Right / applicable | Wrong |
|---|--:|--:|
| PIN, tax year, basis (uniformity, market value) | 128 / 128 | 0 |
| Outcome | 31 / 31 | 0 |
| Settlement | 31 / 32 | 0 |
| Subject sq ft, improvement AV, rate | 90 / 93 | 0 |
| Final improvement and total AV | 64 / 64 | 0 |
| Party comparable counts | 57 / 58 | 0 |
| Best comparables, appellant's and board's | 33 / 48 | 1 |
| Best range | 19 / 24 | 0 |
| Subject's position against it | 21 / 24 | 0 |
| **All** | **474 / 499 (95.0%)** | **1** |

Misses cluster where a decision names the best comparables only by exclusion ("the parties' remaining comparables") or states one value instead of a range. A miss leaves the field empty; those decisions drop out of the position and overlap tables but not out of the outcome scoring.

## Results

Full tables: [ptab-2026-12-06/results.md](ptab-2026-12-06/results.md).

### The shipped rule

| | Decisions | Reduced | Rank AUC [95%] | Flag: precision | Flag: recall |
|---|--:|--:|--:|--:|--:|
| Tuning, 2022–23 | 1,431 | 11.3% | 0.592 [0.544, 0.640] | 15.0% | 44.4% |
| **Held-out 2024** | 743 | 13.5% | **0.556** [0.487, 0.621] | 18.7% | 39.0% |

The range test on our k most similar homes did no better on 2024: AUC 0.508–0.523, precision 22–28%, recall 10–17%.

**Why it predicts so little here.**

- Every PTAB appellant already lost or partly lost at the Board of Review, and most file because they believe they are over-assessed. The selection removes most of the spread our score separates at the Board.
- PTAB rules on the comparables the two parties filed. Ours overlap them only partly.

### PTAB's own test

| Subject vs PTAB's best range | Decisions | Reduced |
|---|--:|--:|
| above | 193 | 89.1% |
| within | 1,510 | 1.0% |
| below | 286 | 0.7% |

- Winning gaps above the top of the best range: median 11.1%, 10th–90th percentile 2.9% to 33.4% (158 decisions).
- Where PTAB said "above", the subject was above our 6 most similar homes in 11% of decisions, within them in 78%.

### Overlap with PTAB's best comparables

By rate, to the cent, in the 1,953 decisions with a stated best range:

| | Both ends | At least one end |
|---|--:|--:|
| Among our 30 similar homes | 31.3% | 76.6% |
| Among our 6 most similar | 7.5% | 45.1% |

### Candidates

Tuning-year AUC of the rank score, and the Board of Review effect (Δ AUC, 2023–24 self-filed, shipped = 0.8326):

| Candidate | PTAB 2022–23 | BOR Δ |
|---|--:|--:|
| shipped | 0.592 | 0 |
| size band ±15% | 0.604 | −0.0102 |
| size band ±10% | 0.610 | −0.0223 |
| basement penalty | 0.603 | −0.0028 |
| central air penalty | 0.592 | −0.0011 |
| garage penalty | 0.604 | −0.0025 |
| **all three penalties** | **0.611** | −0.0051 |
| same basement required | 0.609 | −0.0195 |
| outlier trim (Tukey) | 0.596 | −0.0018 |
| range test, k = 3 / 4 / 5 / 6 (shipped selection) | 0.558 / 0.530 / 0.526 / 0.534 | −0.108 / −0.107 / −0.107 / −0.109 |

- **Held-out 2024, once:** all three penalties 0.546 against shipped 0.556, a difference of −0.010 [−0.024, +0.004].
- **The gate** ([plan](ptab-2026-12-06/plan.md)) needed a held-out gain with the interval above 0 *and* a BOR effect no worse than −0.002. No candidate meets either part.
- The PTAB gains on the tuning years were 0.01–0.02 with intervals about ±0.05 wide.

## Recommendation

1. **Keep the method.** No candidate improves on PTAB outcomes out of sample, and every one makes the Board of Review backtest worse. Most homeowners file there. The size and feature matching PTAB applies happens to the parties' grids, after the fact; tightening our own selection costs the Board-level signal without reproducing PTAB's choice.
2. **Change the evidence report's framing (the next PR in this stack).** The decisions show what the boards do with an owner's grid: they weigh it beside the county's, drop dissimilar homes and ask whether the subject sits above the range of what is left. A grid of only lower-assessed homes is what the Assessor's Rule 15 objects to. The report should:
   - list the most similar homes, lower and higher alike;
   - state their range and where the home falls in it, including when it is not above it;
   - give per row the facts the decisions weigh;
   - ask for a property record printout per comparable.
3. **Don't quote PTAB rates on the site.** Our groups' rates are Board of Review rates. At PTAB the same flag means something much weaker (18.7% reduced when flagged, 13.5% overall), and the decisive facts are in the parties' filings, which we don't see.
4. **If PTAB guidance is ever added,** the useful fact is the decisions' own: reductions went to homes above the range of the comparables the Board found most similar (89%), typically by 3–33%. Within the range, almost none were reduced.

## Reproduce

```
go run ./tools/ptab list   -years 2022,2023,2024,2025
go run ./tools/ptab fetch  -db <cook.db> -years 2022,2023,2024 -max 3500
go run ./tools/ptab text
go run ./tools/ptab parse
go run ./tools/ptab sample -n 32 -seed 77    # the final accuracy sample
go run ./tools/ptab score  -db <cook.db>     # tuning years only
go run ./tools/ptab score  -db <cook.db> -holdout -out results.md
go run ./tools/tune trial  -cache data/tune -records 2025 -log trials.tsv -kind ptab docs/dev/ptab-2026-12-06/bor-trials.jsonl
```

The decisions are public records, but they name homeowners. Keep `data/ptab/` out of any commit.
