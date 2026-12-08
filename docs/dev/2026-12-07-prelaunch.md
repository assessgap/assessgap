# Pre-launch issue bundles 1–5, 2026-12-07

An unattended run (Claude) on bundles 1–5 of the 2026-12-07 issue triage: the main path (home → guided check → details → PDF → file) right and consistent before the public launch. One `gh stack`, five PRs, each closing its issues:

| Layer | PR | Bundle | Closes |
|---|---|---|---|
| 1 | #132 | Filing steps state the Board's rules | #86, #111, #81 |
| 2 | #133 | One clear path for homes we can't compare | #108, #88, #57 |
| 3 | #134 | Quick fixes | #87, #89, #107 |
| 4 | #135 | Answers live only in the URL | #92 |
| 5 | #136 | Same result, same words, same rates | #58, #59, #83 |

The maintainer's decisions on #57, #59, #83, #88 and #92 (issue comments, 2026-12-07) were applied as written. Out of scope and untouched: bundles 6–10, #91, #82, #84, #85.

## What changed, by bundle

**1. Filing steps (#86, #111, #81).** One re-review sentence, `bor.ReReview`, on After you file, township pages and the guides; a one-clause form, `bor.ReReviewShort`, on the evidence report's filing-steps page. After you file links the Board's re-review dates PDF (`bor.ReReviewDatesURL`). Township filing step 2 follows the window (open, closed, upcoming, not posted). File it links the written-statement guide; condo owners get `bor.CondoPhoto`. `docs/bor-filing-facts.md` §7 and §10 hold the sources.

**2. Homes we can't compare (#108, #88, #57).** `packet.Available` is the one rule for who has an evidence report: every home with 3 or more similar homes. The packet step offers it beside "If you decide to appeal" to in-line and below homes, with how many of its homes are assessed lower; `report.pdf` follows the rule and answers a home without one with the reason and a link to its check. Homes we can't check get one email form on File it with both lists as checkboxes, and no packet-step form. "Nothing to fix" only for a comparable home whose questions are all answered. Methodology and How it works describe the tiers as deciding the path, not the report.

**3. Quick fixes (#87, #89, #107).** The home page says, once and in the guided check's words, that you don't need a list of other homes; guides say "pull their own". Every Assessor link uses `www.cookcountyassessoril.gov` (the `.com` 301s there, checked 2026-12-07). The /methodology commands each sit on their own line.

**4. Answers only in the URL (#92).** `/check` pages don't load htmx, which wrote the URL (answers included) to sessionStorage at load whatever its config. `flow.js` posts the email form in place instead. A Go test reads every script those pages load; a headless Chrome walk showed no step stores anything (before: every step stored its URL with the answers).

**5. Same words (#58, #59, #83).** `headlineParts` and `groupRate` give step 1 and the details page one headline and one rate (group and year named); the details page drops the neighborhood rate. `views.PastResults` is the one caveat, once per page (township pages: once per office's table, written down in `docs/writing.md`). The home page's rate names its group and years.

## Board of Review facts, verified 2026-12-07

An extract agent read the Board's official pages and an adversarial checker re-fetched each and tried to refute every claim; all 10 were upheld. Sources and quotes are in `docs/bor-filing-facts.md` §7 and §10.

| Fact | What the Board says | Source |
|---|---|---|
| Re-review deadline | "within 3 days of the date of the letter from the Board of Review informing the appellant of the Board of Review's decision" | Official Rules, Rule 26 (last updated July 27, 2026), HTML and PDF |
| Day type | **Not stated.** "3 days" only; no rule on counting time, weekends or holidays | Rules, every rule checked |
| Starting point | "the date of the letter"; no mailing, receipt or posting date | Rule 26 |
| How | "in writing and submitted online, via facsimile, or in person"; mail isn't listed; no hearing | Rule 26 |
| Contents | the assessment, township, complaint number and PINs; one of ten listed grounds, or dismissal; "legal theories and factual arguments not previously made are not allowed" | Rule 26 |
| No re-review | "Administrative No Change" decisions | Rule 27 |
| Posted windows | Group 1: decision 10/26/2026, re-review closing 10/28; Group 2: 12/2 and 12/4 | ResultsDates_26.pdf (Rev. 12/2/2026, linked from /dates/historical-dates); 2026TOWNSHIPOPEN-CLOSE.pdf |
| Condo photo | **Not stated** which front for a unit; Rule 14(A) says "the front of the subject property" | Rules, FAQ, Residential Appeals, How to Present a Case, uniformity page, site search |
| Help line | FAQ: staff "will help you with any aspect of your appeal"; (312) 603-5542 | FAQ, Residential Appeals |
| Assessor domain | `cookcountyassessor.com/*` 301 → `www.cookcountyassessoril.gov/*` (200) | direct requests |

What couldn't be confirmed, so the site says less: the re-review day type, and what a condo unit's photo should show.

## Review findings

**Adversarial review** (one reviewer per PR, against the before/after servers and the diff). Fixed on the layer each belonged to:
- #132: ground (i) paraphrased as "since the decision" (now the rule's words); two places still had the old re-review sentence (Board vs Assessor guide and its FAQ answer); the PDF clause lacked "no new arguments" and PTAB's starting point; "3 days" said twice; tests for After/File/condo note.
- #133: step 8 told in-line and below homes to upload a statement and photo they'd never been told about; the no-report page's heading was the sentence testers had read as a rejection; too-few homes still got "Nothing to fix" (also before any answer); the "choose at least one" error re-ticked both boxes and marked the address invalid; one-list fine print had gained a label it didn't need.
- #134: "optional" said three times on the home page; guides said "prepare their own".
- #135: the signup on File it now left the page for a separate /notify page with no way back (fixed with an in-place post in `flow.js`); `/check` without a slash still loaded htmx.
- #136: the caveat appears twice on township pages (kept, and written down: two offices' tables, the compliance check wants it after each); "the same spot" read as location; test gaps.
- Not changed: the CLI and the engine's own reason text keep their caveat wording (#59 was decided for the site's screens); the 429 and 400 replies for /notify are plain text, now reachable with JavaScript on as well.

**Persona read** (busy parent on a phone, condo owner, someone below the median; the three golden homes' main path at 390 and 1280 px). Fixed: the condo's only signup sat behind a small link (now "How to file, and email updates"); the condo photo answer gave no way to find out (now the Board's help line); the form's fine print said "Property type" where the box said condos; a below-median home's report homes are all assessed higher with nothing saying so (the packet and step 6 now say "0 of 3 assessed lower"); the re-review dates link read as a second deadline.

## Filed or left

Filed (out of scope, no duplicates found):
- #138: the details page's exemption rows ignore the quick-check answer; "No bill on record" has no why.
- #139: the bold "$X less" assessed-value difference reads as a saving.
- #140: the evidence report's homes and the details page's "closest homes assessed lower" are different lists.
- #141: "A change shows up on the following year's tax bill" and the unexplained evidence deadline.

Left as decided or out of scope: the home page's all-homeowner rate next to step 1's group rate (decided in #83: keep, labeled); the "Property Over-Assessed" appeal type for a below-median home (the Board's only type, already explained); the details page's size row counting 5 neighborhood homes; the step 1 chart's axis label under the home's dot.

## Notes for the next run

- Fresh Go binaries stalled for 10+ minutes often; `scripts/check.sh` was rerun after each "ran too long" kill, and every layer finished clean.
- `gh stack rebase` resolved most layers; generated files (`*_templ.go`) conflicted four times and were regenerated, never merged by hand.
