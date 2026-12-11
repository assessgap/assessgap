# 2026-12-11: the eight major issues from the UI audit

A headless run on the MBP fixed the eight issues the 2026-12-10 audit rated major (#179–#186). They are in one `gh stack` (#225) of five PRs. Each PR had an adversarial reviewer, and the search, focus and PDF PRs also had an accessibility review. Every finding the reviewers marked blocker or should-fix was fixed on its layer before the PR was marked ready.

## The PRs

| PR | Layer | Fixes |
|---|---|---|
| #223 | search | #179, #180 |
| #224 | focus | #181, #182 |
| #227 | lake | #185; #186 in part (question asked) |
| #228 | buyer | #183 (one reading to confirm) |
| #229 | pdf | #184 |

### #223 search
- **#179:**
  - A ZIP, state or city typed without a comma is dropped. The city only when the home found is in exactly that city, and the state or ZIP only when a street word is left.
  - When nothing matches, `search.Near` offers the same house number on streets spelled one or two letters differently, or with another street type. They are shown as "Is it one of these?" and never opened on their own.
  - A query with no house number is told to start with one.
- **#180:** `static/site.js`, on every page, closes the suggestions when focus or a click leaves the form, and on Escape, which keeps the text. The panel is no longer a live region; a status line says its first line instead.
- **Review findings, fixed:**
  - "1932 N Illinois" (Illinois St) was read as the state and opened the only home at 1932 N.
  - Escape on a suggestion reopened the list, and a late reply reopened it after Escape.
  - The live region re-read every row.

### #224 focus
- **#181:** the phone menu closes when focus or a click leaves it, and on Escape, which focuses the Menu button.
- **#182:**
  - A rejected address comes back as typed and focused.
  - Other errors focus their message.
  - The thanks takes focus as a named group.
  - The reply is `no-store`, and each message is announced once.
- **Review findings, fixed:**
  - "no township" marked a valid address invalid;
  - `no-store` was missing;
  - messages were announced twice, and the focused thanks had no name;
  - the menu selector, and Escape when focus isn't in the menu.

### #227 lake
- **#185:** the place name wraps under the wordmark. At 320 px, scrollWidth goes from 345 (Spanish 378, Polish 362) to 320, and Cook is unchanged.
- **#186:** the grid step for the six non-reporting townships is one statement, quoting the 2026 Rules (p. 3; pp. 7 and 9), on the page and in the PDF.
- **Review findings, fixed:**
  - a phone number the Rules don't give for e-filing help;
  - an inference about what the Rules "don't say";
  - the Spanish office name.

### #228 buyer
- **#183:** when a recorded sale falls within 3 years of the January 1, 2026 lien date, Your evidence (full path) or File it (every other home, condos included) quotes Rule 18 from the Board's rules page.
- **Review findings, fixed:**
  - condos and other properties we can't compare were missed;
  - the rule was paraphrased instead of quoted;
  - the Spanish guide said "before" the lien date;
  - the intro undercounted.

### #229 pdf
- **#184:** the report is a tagged PDF with `/Lang`, a displayed title, XMP, headings, the grid as a table, the lists as lists and the footers as artifacts, in reading order. Rendering is unchanged.
- **Review findings, fixed:**
  - the not-affiliated sentence was readable only inside an artifact;
  - headers and shortened addresses read badly aloud (now `/ActualText`);
  - the list labels;
  - the PDF version.

## How it was checked
- **Gate:** `scripts/check.sh` passes on every layer, and `scripts/smoke.sh` passes, Lake included.
- **Keyboard and focus:** the repo has no browser tests. A local script drove headless Chrome over the DevTools protocol with real key and mouse events at 390 and 1280 px. Its 84 checks all pass on the stack; `main` fails 36 of them. The screenshots in #223 and #224 were captured after real key presses.
- **Goldens:** no figure changed.
  - #227 rewords one Lake PDF golden.
  - #228 adds recorded-sale rows to one property we can't compare.
  - #229 moves footer lines and list numbers in the PDF text goldens.

## Left open
- **#186:** whether the six non-reporting townships use the township assessor's grid instead of, or alongside, Smartfile's grid, and where it is. Asked on the issue.
- **#183:** whether to show Rule 18 only for a recorded sale within 3 years either side of the lien date, or as a conditional line for every home. Asked on the issue.
- **#184:** full PDF/UA-1 needs embedded fonts and more, about 400–600 lines. The options are written on the issue. Tagging grew the report from about 14 KB to 94 KB; object streams would bring it to about 25 KB.
- **#222 (i18n follow-ups) conflicts with #227 in `nav.templ`.** The resolution, measured by the reviewer, is in #227's body. Whichever merges second applies it.

**Smaller things the reviews noted and this run left:**
- The CLI's `Exact` doesn't pick the house over its unit when the city is typed without a comma.
- A focused message has no visible focus ring, because `[tabindex="-1"]:focus` removes the outline.
- The no-JavaScript `/notify` page has no `<h1>`.
- With languages on, the header's language links copy the query string, so the smoke test's open-redirect check flags them. This happens on `main` too.

## PRs

- https://github.com/assessgap/assessgap/pull/223
- https://github.com/assessgap/assessgap/pull/224
- https://github.com/assessgap/assessgap/pull/227
- https://github.com/assessgap/assessgap/pull/228
- https://github.com/assessgap/assessgap/pull/229
