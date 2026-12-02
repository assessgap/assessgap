# 2026-12-01: a public methodology page

Branch `headless/2026-12-01-methodology`. Written by an AI agent (Claude) working unattended.

The new page, `/methodology`, answers two questions for a homeowner first, with the precise detail in expandable sections: how similar homes are picked, and how the method did against past Board of Review decisions. "How it works" now takes its figures from the same source and links to it.

## Where each figure comes from

No figure on the page is typed into a template. There are two sources.

**The rules come from the engine,** read at startup by `internal/web/methodology.go`:

| On the page | From |
|---|---|
| Search steps (class or class group, size and age windows), the widening threshold (8), homes kept (30) | `comps.DefaultParams()` |
| Every term of the similarity score and its weight | `comps.DefaultParams()` |
| Class groups and their classes | `comps.ClassGroups()` (new, from `classGroup`) |
| In line (±1%), the share cut points (¾, ¼), the evidence report's 3 lower homes, too few to compare (3), the land tolerance (1%), the peer checks (10 peers; building size 1.5×; baths +1.5; basement finish and central air ¾) | `comps.CurrentThresholds()` (new, returns the existing constants) |

The page refuses to build (and its test fails) when the engine turns on a term the page doesn't describe (basement, central air, garage, a distance limit, required matches), when the building-size check stops being symmetric, or when the thresholds no longer match the labels of the backtest groups. In that last case the figures would describe groups the reports no longer use, so the backtest has to be rerun first.

**The results come from the committed backtest outputs,** through `internal/web/methodology.json`. `go run ./tools/methodfigs` writes that file by parsing:

| On the page | File | Table or line |
|---|---|---|
| 368,881 and 219,816 appeals | `docs/dev/tune-2026-11-26/backtest-2023-24.txt`, `backtest-2025.txt` | `in-scope BOR appeals (PIN-years)` |
| Reduction rates and counts by group, self-filed and attorney, 2025 | `backtest-2025.txt` | "By the report's groups" |
| The same groups, self-filed, 2023–24 | `backtest-2023-24.txt` | "By the report's groups" |
| AUC 0.817 (self-filed) and 0.777 (attorney), 2025; 0.830 on 2023–24 | `backtest-2025.txt`, `backtest-2023-24.txt` | "AUC of the rank" |
| The previous method's AUC (0.789, 0.751) and the gain's 95% interval | `docs/dev/tune-2026-11-26/holdout.md` | "AUC, pro se", "AUC, attorney": rows `current` and `F1_…` |
| Evidence report offered for 38.7% (26,351 of 68,133) | `backtest-2025.txt` | "Tax year 2025": strong + possible over all self-filed |
| Lift of each please-verify check, both periods | `docs/dev/onfile-2026-11-30/tune-2023-24.md`, `holdout-2025.md` | self-filed table, rows `now: …` |

The generator cross-checks one figure across files: the holdout comparison's AUC for the chosen rule must equal the backtest's (0.8166 and 0.7773), or it writes nothing. Shares of appeals by group are computed on the page from the counts (their denominator is the 68,092 appeals with 3+ similar homes, as in `docs/methodology.md`).

**#33 and #34 merged while this was being built.** At the start they were open, so the flag tables were first copied byte for byte from #33's branch and the page covered only the five checks that were on `main` then. Once they merged (just as this PR opened), I merged `main` into this branch. The copied tables were identical, so they merged cleanly. The page now also covers the three checks they added (baths, basement finish, central air: the tables' `shipped:` rows, which run the engine's own `comps.DataFlags`), and "Check it yourself" gives the `tools/tune onfile` commands. Two merge conflicts came up. In `compliance_test.go` I kept both sets of banned phrases. `app.css` was regenerated. `main`'s new `comps.ClassGroup(class)` function clashed with my type of the same name, which is now `comps.GroupClasses`.

### Tests

- `tools/methodfigs`: the committed JSON equals a fresh parse of the outputs (`TestCommittedFiguresCurrent`); one hand-read figure from each table (`TestLoadReadsTheRightRows`); and a disagreeing AUC stops the generator (`TestLoadRejectsDisagreement`).
- `internal/web`: `TestMethodologyPageShowsResults` reads the JSON on its own and checks that the served `/methodology` and `/how-it-works` state each figure; `TestBuildMethodologyRejects` covers the refusals above; `TestGoldenMethodology` is the new golden of the page's data.
- `comps/rates_test.go` now compares `groupRates` (the rates the reports quote) with the JSON instead of with numbers typed in `pages.templ`, and still with `docs/methodology.md`.
- Compliance: `/methodology` is in the sitemap, so `TestComplianceWebsite` scans it, including the rule that every "got a reduction" has the "not a prediction for any one home" caveat within 600 characters. New banned phrases: "your/the odds" or "probability", "win rate" and "success rate", "N% accurate", "you will get a reduction", "predicts whether you".

## What's on the page

1. **What we compare:** the building's assessed value per square foot of building, why not the total, and the land check.
2. **How similar homes are picked:** the pool (and what's left out: more than one building, no building size, no building/land split), the search steps as a short list of cards with "Fewer than 8 homes? Widen:" between them (plain text, so it reads the same to a screen reader), the class groups, and the score, with the exact terms in a `<details>`.
3. **How it did:** the time split, the AUC in plain words ("ranked the reduced one higher 82 times out of 100; sorting at random would manage 50"), with the intervals and attorney figures in a `<details>`; the five groups' rates and counts as a table with a caption; self-filed, attorney and 2023–24 side by side; how often the evidence report is offered.
4. **The please-verify checks**, each with its rule and lift in both periods. The building-size check is 0.96 and 0.93 and the land check 0.55 and 0.69; the page says so and says why they're shown anyway. The three rare checks (bedrooms over rooms, no full bath, year built: 4 to 38 flagged appeals per period) are shown as "too rare to measure", with their counts. The page states a lift only from 100 flagged appeals in each period (`flagMinN`), where the difference's interval is still about ±10 points. The three checks from 2026-11-30 show their lifts (baths 1.16 / 1.12, basement finish 1.14 / 1.14, central air 1.16 / 1.16), with a line saying the rules for adding a check were written before the 2025 results were opened.
5. **Limits** and **Check it yourself:** the repository, the five results files with links, and the commands.

Navigation: a footer link ("Methodology and accuracy"), the sitemap, `ops/stats.py`'s page list, links from "How it works" (`#compare` and `#tested`), and the header's "How it works" link is marked as the current section on `/methodology`.

## What I left out, and why

- **The "within report group" differences** from the flag tables (whether a check adds anything beyond the comparison). They need a paragraph on Mantel-Haenszel to read correctly; the baths check's +0.2 points on 2025 is the one a reader should see, and it's in the dev log, linked from the page.
- **The table by gap size** (below −10% to 30% or more) and the average cut. It shows that a bigger gap mostly means a bigger cut, but it adds a second way of grouping homes to a page meant to be read by homeowners; `docs/methodology.md` has it, linked from the page.
- **The tuning search itself** (58 configurations, the leakage audit, the context signals). Linked as "the tuning log"; too much for this page.
- **Per-year 2023 and 2024 rates.** The page shows the tuning years together, as the committed table does.
- **The "40% rise" sentence** proposed in the tuning log: still the maintainer's call, and it was never checked on 2025.
- **A chart.** The figures are few and a table with a caption reads well on a phone and to a screen reader.

## Numbers impact

- **One new golden, for the new page only:** `testdata/golden/web/methodology.txt`, the page's formatted data. Every value in it is traceable as above.
- **No existing golden changed,** and no number in any report, PDF or CLI output: the engine change is two read-only accessors.
- **"How it works" now states exact counts** (368,881 and 219,816 appeals) instead of "about 370,000" and "about 220,000", and quotes the top and bottom group's rates (about 92% and about 25%) with a link to the full table, instead of all five. The rates are unchanged.

## Follow-ups

1. If the maintainer drops the baths check (the 2026-11-30 log's open question), remove its `flagRows` entry and its description, regenerate, and update the golden. The page's sentence "The last three checks…" would need "two".
2. A new please-verify check needs a `flagRows` entry, a description in `buildMethodology` (it refuses an undescribed key), a regenerated JSON and a golden update.
3. The next backtest (tax year 2026 outcomes) should write its outputs under a new `docs/dev/` directory and point `sources` in `tools/methodfigs` at them; `groupRates` and `docs/methodology.md` must move with it (the tests say so).
4. `docs/methodology.md` still types its tables by hand. It could be generated from the same JSON; it's tested against `groupRates` today, but not cell by cell.
